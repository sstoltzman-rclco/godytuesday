package ml

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

// Metrics holds classification evaluation metrics.
type Metrics struct {
	Accuracy  float64
	Precision float64
	Recall    float64
	F1        float64
}

// ConfusionMatrix is a 2D matrix of true vs. predicted class counts.
// Rows correspond to true classes, columns to predicted classes.
type ConfusionMatrix struct {
	Matrix  [][]int
	Classes []float64
}

// Evaluate computes Accuracy, Precision, Recall, and F1 for binary or
// multi-class classification. For multi-class problems, macro-averaging is used.
func Evaluate(yTrue, yPred []float64) (Metrics, error) {
	if len(yTrue) != len(yPred) {
		return Metrics{}, fmt.Errorf("ml: Evaluate: yTrue length %d != yPred length %d", len(yTrue), len(yPred))
	}
	if len(yTrue) == 0 {
		return Metrics{}, fmt.Errorf("ml: Evaluate: empty input")
	}

	cm, err := ConfusionMatrixFrom(yTrue, yPred)
	if err != nil {
		return Metrics{}, err
	}

	nClasses := len(cm.Classes)
	n := float64(len(yTrue))

	// Accuracy: sum of diagonal / total
	correct := 0
	for i := 0; i < nClasses; i++ {
		correct += cm.Matrix[i][i]
	}
	accuracy := float64(correct) / n

	// Per-class precision, recall, F1 (macro average)
	precisionSum := 0.0
	recallSum := 0.0
	f1Sum := 0.0

	for i := 0; i < nClasses; i++ {
		tp := float64(cm.Matrix[i][i])

		// Sum of predicted positives for class i (column sum)
		predPositive := 0.0
		for j := 0; j < nClasses; j++ {
			predPositive += float64(cm.Matrix[j][i])
		}

		// Sum of actual positives for class i (row sum)
		actualPositive := 0.0
		for j := 0; j < nClasses; j++ {
			actualPositive += float64(cm.Matrix[i][j])
		}

		p := 0.0
		if predPositive > 0 {
			p = tp / predPositive
		}
		r := 0.0
		if actualPositive > 0 {
			r = tp / actualPositive
		}
		f1 := 0.0
		if p+r > 0 {
			f1 = 2 * p * r / (p + r)
		}
		precisionSum += p
		recallSum += r
		f1Sum += f1
	}

	return Metrics{
		Accuracy:  accuracy,
		Precision: precisionSum / float64(nClasses),
		Recall:    recallSum / float64(nClasses),
		F1:        f1Sum / float64(nClasses),
	}, nil
}

// ConfusionMatrixFrom builds a confusion matrix from true and predicted labels.
func ConfusionMatrixFrom(yTrue, yPred []float64) (ConfusionMatrix, error) {
	if len(yTrue) != len(yPred) {
		return ConfusionMatrix{}, fmt.Errorf("ml: ConfusionMatrixFrom: length mismatch %d vs %d", len(yTrue), len(yPred))
	}

	classes := uniqueSorted(append(yTrue, yPred...))
	classIdx := make(map[float64]int, len(classes))
	for i, c := range classes {
		classIdx[c] = i
	}

	n := len(classes)
	matrix := make([][]int, n)
	for i := range matrix {
		matrix[i] = make([]int, n)
	}
	for i := range yTrue {
		ti := classIdx[yTrue[i]]
		pi := classIdx[yPred[i]]
		matrix[ti][pi]++
	}
	return ConfusionMatrix{Matrix: matrix, Classes: classes}, nil
}

// CrossValidate performs k-fold cross-validation on a Model.
// It returns the mean and standard deviation of the accuracy across folds.
func CrossValidate(m Model, X *mat.Dense, y []float64, kFolds int) (meanAcc, stdAcc float64, err error) {
	nSamples, _ := X.Dims()
	if kFolds < 2 {
		return 0, 0, fmt.Errorf("ml: CrossValidate: kFolds must be >= 2, got %d", kFolds)
	}
	if nSamples < kFolds {
		return 0, 0, fmt.Errorf("ml: CrossValidate: nSamples=%d < kFolds=%d", nSamples, kFolds)
	}

	foldSize := nSamples / kFolds
	accs := make([]float64, kFolds)

	for fold := 0; fold < kFolds; fold++ {
		start := fold * foldSize
		end := start + foldSize
		if fold == kFolds-1 {
			end = nSamples // last fold absorbs remainder
		}

		nTest := end - start
		nTrain := nSamples - nTest
		_, nFeatures := X.Dims()

		trainData := make([]float64, nTrain*nFeatures)
		testData := make([]float64, nTest*nFeatures)
		trainY := make([]float64, nTrain)
		testY := make([]float64, nTest)

		ti := 0
		for i := 0; i < nSamples; i++ {
			if i >= start && i < end {
				// test
				si := i - start
				for j := 0; j < nFeatures; j++ {
					testData[si*nFeatures+j] = X.At(i, j)
				}
				testY[si] = y[i]
			} else {
				for j := 0; j < nFeatures; j++ {
					trainData[ti*nFeatures+j] = X.At(i, j)
				}
				trainY[ti] = y[i]
				ti++
			}
		}

		XTrain := mat.NewDense(nTrain, nFeatures, trainData)
		XTest := mat.NewDense(nTest, nFeatures, testData)
		yTrainMat := mat.NewDense(nTrain, 1, trainY)

		if fitErr := m.Fit(XTrain, yTrainMat); fitErr != nil {
			return 0, 0, fmt.Errorf("ml: CrossValidate fold %d fit error: %w", fold, fitErr)
		}
		preds, predErr := m.Predict(XTest)
		if predErr != nil {
			return 0, 0, fmt.Errorf("ml: CrossValidate fold %d predict error: %w", fold, predErr)
		}

		correct := 0
		for i, p := range preds {
			if p == testY[i] {
				correct++
			}
		}
		accs[fold] = float64(correct) / float64(nTest)
	}

	// Mean and std
	sum := 0.0
	for _, a := range accs {
		sum += a
	}
	meanAcc = sum / float64(kFolds)

	varSum := 0.0
	for _, a := range accs {
		d := a - meanAcc
		varSum += d * d
	}
	stdAcc = math.Sqrt(varSum / float64(kFolds))

	return meanAcc, stdAcc, nil
}
