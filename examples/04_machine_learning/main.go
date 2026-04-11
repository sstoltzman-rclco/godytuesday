// Example 04: Machine Learning Pipeline
//
// This example demonstrates the ml/ package — training models, evaluating
// performance, and building preprocessing pipelines. It uses real TidyTuesday
// data to predict NHL player weight from height.
//
// KEY DESIGN DECISIONS:
//   - The ml/ package uses gonum's mat.Dense internally, NOT DataFrames.
//     This is because matrix algebra requires dense numeric arrays — mixing
//     string columns into an ML model makes no sense. The bridge functions
//     DataFrameToMat() and TrainTestSplit() handle the conversion.
//   - Model interface (Fit/Predict/Name) mirrors scikit-learn's pattern.
//     Classifier extends it with PredictProba and Classes.
//   - TrainTestSplit takes a DataFrame and column names — it does the
//     conversion to mat.Dense internally so you work with familiar types.
//   - Evaluate() works with raw []float64 slices, not DataFrames, because
//     predictions come from Model.Predict which returns []float64.
//   - CrossValidate works with the Model interface — any model that implements
//     Fit/Predict can be cross-validated without modification.
//   - NewStandardScaler/NewMinMaxScaler implement the Transformer interface
//     (Fit/Transform/FitTransform) on DataFrames — these are preprocessing
//     steps, not model steps, so they work at the DataFrame level.
//
// Run:
//
//	go run ./examples/04_machine_learning
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
	"gonum.org/v1/gonum/mat"

	"github.com/sstoltzman-rclco/godytuesday"
	"github.com/sstoltzman-rclco/godytuesday/clean"
	"github.com/sstoltzman-rclco/godytuesday/ml"
	"github.com/sstoltzman-rclco/godytuesday/table"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Load real data
	fmt.Println("Loading NHL data for ML...")
	dfs, err := godytuesday.Load(ctx, "2024-01-09")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	df := dfs["nhl_rosters"]
	if df == nil {
		fmt.Fprintln(os.Stderr, "nhl_rosters not found")
		os.Exit(1)
	}

	// Clean: drop missing values in our columns of interest
	cleaned := clean.DropNA(df, clean.WithColumns("height_in_inches", "weight_in_pounds"))
	fmt.Printf("Data after cleaning: %d rows\n\n", cleaned.Nrow())

	// ============================================================
	// 1. REGRESSION: Predict weight from height
	// ============================================================
	fmt.Println("=== Linear Regression: Height → Weight ===")

	// TrainTestSplit bridges DataFrames to mat.Dense matrices.
	// It returns SplitResult with XTrain, XTest (*mat.Dense), YTrain, YTest ([]float64).
	split, err := ml.TrainTestSplit(*cleaned,
		[]string{"height_in_inches"}, // feature columns
		"weight_in_pounds",           // target column
		ml.WithTestSize(0.2),         // 80/20 split
		ml.WithSeed(42),              // reproducible
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Split error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Train: %d samples, Test: %d samples\n",
		len(split.YTrain), len(split.YTest))

	// Train a linear regression model.
	// Model.Fit takes *mat.Dense for both X and y.
	// SplitResult gives y as []float64, so we wrap it with mat.NewDense.
	model := ml.NewLinearRegression()
	yTrainMat := mat.NewDense(len(split.YTrain), 1, split.YTrain)
	if err := model.Fit(split.XTrain, yTrainMat); err != nil {
		fmt.Fprintf(os.Stderr, "Fit error: %v\n", err)
		os.Exit(1)
	}

	// Extract coefficients — this is regression-specific
	coefs, err := ml.Coefficients(model)
	if err == nil {
		fmt.Printf("  Coefficients: %v\n", coefs.Coefficients)
		fmt.Printf("  Intercept:    %.4f\n", coefs.Intercept)
		fmt.Printf("  R²:           %.4f\n", coefs.RSquared)
		fmt.Printf("  Interpretation: each inch of height ≈ %.1f lbs\n", coefs.Coefficients[0])
	}

	// Predict on test set
	preds, err := model.Predict(split.XTest)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Predict error: %v\n", err)
	} else {
		// Show some predictions vs actuals
		fmt.Println("\n  Sample predictions:")
		fmt.Printf("  %-12s  %-12s  %-12s\n", "Height(in)", "Actual(lbs)", "Predicted")
		nShow := 10
		if len(preds) < nShow {
			nShow = len(preds)
		}
		r, _ := split.XTest.Dims()
		for i := 0; i < nShow; i++ {
			height := split.XTest.At(i, 0)
			fmt.Printf("  %-12.0f  %-12.0f  %-12.1f\n", height, split.YTest[i], preds[i])
		}
		_ = r
	}

	// ============================================================
	// 2. CROSS-VALIDATION
	// ============================================================
	// CrossValidate works with ANY Model implementation — just pass it in.
	fmt.Println("\n=== 5-Fold Cross-Validation ===")
	meanAcc, stdAcc, err := ml.CrossValidate(
		ml.NewLinearRegression(), split.XTrain, split.YTrain, 5,
	)
	if err == nil {
		fmt.Printf("  Mean accuracy: %.4f ± %.4f\n", meanAcc, stdAcc)
	}

	// ============================================================
	// 3. K-NEAREST NEIGHBORS CLASSIFICATION
	// ============================================================
	// Let's classify players into position types based on body measurements.
	fmt.Println("\n=== KNN Classification: Body → Position Type ===")

	// Create a simplified classification dataset
	classDF := createClassificationData(cleaned)
	fmt.Printf("  Classification data: %d samples\n", classDF.Nrow())

	classSplit, err := ml.TrainTestSplit(classDF,
		[]string{"height", "weight"},
		"is_forward", // 1.0 for forward, 0.0 for defenseman
		ml.WithTestSize(0.2),
		ml.WithSeed(42),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Classification split error: %v\n", err)
	} else {
		knn := ml.NewKNN(5)
		yTrainClass := mat.NewDense(len(classSplit.YTrain), 1, classSplit.YTrain)
		knn.Fit(classSplit.XTrain, yTrainClass)

		knnPreds, _ := knn.Predict(classSplit.XTest)
		metrics, _ := ml.Evaluate(classSplit.YTest, knnPreds)
		fmt.Printf("  KNN(k=5) Results:\n")
		fmt.Printf("    Accuracy:  %.4f\n", metrics.Accuracy)
		fmt.Printf("    Precision: %.4f\n", metrics.Precision)
		fmt.Printf("    Recall:    %.4f\n", metrics.Recall)
		fmt.Printf("    F1 Score:  %.4f\n", metrics.F1)

		// Confusion matrix
		cm, _ := ml.ConfusionMatrixFrom(classSplit.YTest, knnPreds)
		fmt.Printf("    Confusion Matrix:\n")
		for i, row := range cm.Matrix {
			fmt.Printf("      Class %.0f: %v\n", cm.Classes[i], row)
		}
	}

	// ============================================================
	// 4. K-MEANS CLUSTERING
	// ============================================================
	// Unsupervised — find natural groupings in player body measurements.
	fmt.Println("\n=== K-Means Clustering ===")

	// Build a feature matrix from the DataFrame
	clusterData := createNumericMatrix(cleaned, []string{"height_in_inches", "weight_in_pounds"})
	if clusterData != nil {
		kmeans := ml.NewKMeans(3,
			ml.WithKMeansSeed(42),
			ml.WithMaxIter(100),
		)

		result, err := kmeans.Fit(clusterData)
		if err == nil {
			fmt.Printf("  Found %d clusters\n", countUnique(result.Labels))
			fmt.Printf("  Inertia: %.2f\n", result.Inertia)

			// Show cluster centers
			r, c := result.Centers.Dims()
			fmt.Printf("  Cluster Centers (height, weight):\n")
			for i := 0; i < r; i++ {
				fmt.Printf("    Cluster %d: height=%.1f in, weight=%.1f lbs\n",
					i, result.Centers.At(i, 0), result.Centers.At(i, 1))
			}

			// Distribution of players per cluster
			counts := make(map[int]int)
			for _, l := range result.Labels {
				counts[l]++
			}
			fmt.Printf("  Cluster sizes: %v\n", counts)
			_ = c
		}
	}

	// ============================================================
	// 5. PCA — DIMENSIONALITY REDUCTION
	// ============================================================
	fmt.Println("\n=== PCA: Dimensionality Reduction ===")
	pcaData := createNumericMatrix(cleaned, []string{
		"height_in_inches", "weight_in_pounds",
		"height_in_centimeters", "weight_in_kilograms",
	})
	if pcaData != nil {
		pca := ml.NewPCA(2) // Reduce 4 features → 2 components
		pcaResult, err := pca.FitTransform(pcaData)
		if err == nil {
			fmt.Printf("  4 features → 2 components\n")
			fmt.Printf("  Explained variance ratios: %.4f, %.4f\n",
				pcaResult.ExplainedVarianceRatio[0], pcaResult.ExplainedVarianceRatio[1])
			totalVar := 0.0
			for _, v := range pcaResult.ExplainedVarianceRatio {
				totalVar += v
			}
			fmt.Printf("  Total variance explained: %.2f%%\n", totalVar*100)

			r, c := pcaResult.Transformed.Dims()
			fmt.Printf("  Transformed shape: %d × %d\n", r, c)
		}
	}

	// ============================================================
	// 6. PREPROCESSING WITH TRANSFORMER INTERFACE
	// ============================================================
	// StandardScaler and MinMaxScaler implement the Transformer interface
	// (Fit/Transform/FitTransform). They work at the DataFrame level.
	fmt.Println("\n=== Preprocessing: StandardScaler ===")
	numericCols := createNumericSubsetDF(cleaned)

	scaler := ml.NewStandardScaler()
	scaled, err := scaler.FitTransform(numericCols)
	if err == nil {
		fmt.Printf("  Scaled %d rows × %d cols\n", scaled.Nrow(), scaled.Ncol())
		sub := scaled.Subset([]int{0, 1, 2})
		table.Print(&sub, table.WithTitle("StandardScaler Output (first 3)"))
	}

	fmt.Println("\nDone!")
}

// createClassificationData builds a binary classification dataset
func createClassificationData(df *dataframe.DataFrame) dataframe.DataFrame {
	heights := df.Col("height_in_inches").Float()
	weights := df.Col("weight_in_pounds").Float()
	positions := df.Col("position_type")

	var h, w, label []float64
	for i := 0; i < df.Nrow(); i++ {
		pos := fmt.Sprintf("%v", positions.Val(i))
		if pos == "F" || pos == "D" {
			h = append(h, heights[i])
			w = append(w, weights[i])
			if pos == "F" {
				label = append(label, 1.0)
			} else {
				label = append(label, 0.0)
			}
		}
	}

	return dataframe.New(
		series.New(h, series.Float, "height"),
		series.New(w, series.Float, "weight"),
		series.New(label, series.Float, "is_forward"),
	)
}

func createNumericMatrix(df *dataframe.DataFrame, cols []string) *mat.Dense {
	sub := df.Select(cols)
	m, err := ml.DataFrameToMat(sub)
	if err != nil {
		return nil
	}
	return m
}

func createNumericSubsetDF(df *dataframe.DataFrame) dataframe.DataFrame {
	return df.Select([]string{"height_in_inches", "weight_in_pounds"})
}

func countUnique(labels []int) int {
	seen := map[int]bool{}
	for _, l := range labels {
		seen[l] = true
	}
	return len(seen)
}
