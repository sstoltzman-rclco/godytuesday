package ml

import (
	"fmt"
	"math"
	"sort"

	"gonum.org/v1/gonum/mat"
)

// ---- K-Nearest Neighbors ----

// knn implements K-Nearest Neighbors classification.
type knn struct {
	k       int
	XTrain  *mat.Dense
	YTrain  []float64
	classes []float64
}

// NewKNN returns a new K-Nearest Neighbors Classifier with the given k.
func NewKNN(k int) Classifier {
	return &knn{k: k}
}

func (m *knn) Name() string { return fmt.Sprintf("KNN(k=%d)", m.k) }

func (m *knn) Fit(X, y *mat.Dense) error {
	nSamples, _ := X.Dims()
	yRows, yCols := y.Dims()
	if yRows != nSamples || yCols != 1 {
		return fmt.Errorf("ml: KNN.Fit: y must be (%d,1), got (%d,%d)", nSamples, yRows, yCols)
	}
	m.XTrain = X
	m.YTrain = MatToSlice(y)
	m.classes = uniqueSorted(m.YTrain)
	if m.k > nSamples {
		return fmt.Errorf("ml: KNN.Fit: k=%d > nSamples=%d", m.k, nSamples)
	}
	return nil
}

func (m *knn) Predict(X *mat.Dense) ([]float64, error) {
	if m.XTrain == nil {
		return nil, fmt.Errorf("ml: KNN.Predict called before Fit")
	}
	nTest, _ := X.Dims()
	preds := make([]float64, nTest)
	for i := 0; i < nTest; i++ {
		row := rowAt(X, i)
		preds[i] = m.predictOne(row)
	}
	return preds, nil
}

func (m *knn) predictOne(row []float64) float64 {
	nTrain, _ := m.XTrain.Dims()
	type distIdx struct {
		dist float64
		idx  int
	}
	dists := make([]distIdx, nTrain)
	for i := 0; i < nTrain; i++ {
		dists[i] = distIdx{euclideanDistance(row, rowAt(m.XTrain, i)), i}
	}
	sort.Slice(dists, func(a, b int) bool { return dists[a].dist < dists[b].dist })

	// Majority vote among k nearest
	counts := make(map[float64]int)
	for _, di := range dists[:m.k] {
		counts[m.YTrain[di.idx]]++
	}
	best, bestCount := 0.0, -1
	for cls, cnt := range counts {
		if cnt > bestCount {
			best, bestCount = cls, cnt
		}
	}
	return best
}

func (m *knn) PredictProba(X *mat.Dense) ([][]float64, error) {
	if m.XTrain == nil {
		return nil, fmt.Errorf("ml: KNN.PredictProba called before Fit")
	}
	nTest, _ := X.Dims()
	nTrain, _ := m.XTrain.Dims()
	nClasses := len(m.classes)

	classIdx := make(map[float64]int, nClasses)
	for i, c := range m.classes {
		classIdx[c] = i
	}

	result := make([][]float64, nTest)
	for i := 0; i < nTest; i++ {
		row := rowAt(X, i)
		type distIdx struct {
			dist float64
			idx  int
		}
		dists := make([]distIdx, nTrain)
		for j := 0; j < nTrain; j++ {
			dists[j] = distIdx{euclideanDistance(row, rowAt(m.XTrain, j)), j}
		}
		sort.Slice(dists, func(a, b int) bool { return dists[a].dist < dists[b].dist })

		proba := make([]float64, nClasses)
		for _, di := range dists[:m.k] {
			proba[classIdx[m.YTrain[di.idx]]]++
		}
		for j := range proba {
			proba[j] /= float64(m.k)
		}
		result[i] = proba
	}
	return result, nil
}

func (m *knn) Classes() []float64 { return m.classes }

// ---- Decision Tree (CART) ----

// dtNode is a node in a binary decision tree.
type dtNode struct {
	featureIdx int
	threshold  float64
	left       *dtNode
	right      *dtNode
	isLeaf     bool
	value      float64 // class label for leaves
}

// decisionTree implements a simple CART classification tree.
type decisionTree struct {
	maxDepth int
	minLeaf  int
	root     *dtNode
	classes  []float64
}

// NewDecisionTree returns a new CART decision tree Classifier.
// Uses default maxDepth=5 and minLeaf=1.
func NewDecisionTree() Classifier {
	return &decisionTree{maxDepth: 5, minLeaf: 1}
}

func (dt *decisionTree) Name() string { return "DecisionTree(CART)" }

func (dt *decisionTree) Fit(X, y *mat.Dense) error {
	nSamples, _ := X.Dims()
	yRows, yCols := y.Dims()
	if yRows != nSamples || yCols != 1 {
		return fmt.Errorf("ml: DecisionTree.Fit: y must be (%d,1), got (%d,%d)", nSamples, yRows, yCols)
	}
	labels := MatToSlice(y)
	dt.classes = uniqueSorted(labels)
	indices := make([]int, nSamples)
	for i := range indices {
		indices[i] = i
	}
	dt.root = dt.buildTree(X, labels, indices, 0)
	return nil
}

func (dt *decisionTree) buildTree(X *mat.Dense, labels []float64, indices []int, depth int) *dtNode {
	// Stopping criteria
	if depth >= dt.maxDepth || len(indices) <= dt.minLeaf || allSame(labels, indices) {
		return &dtNode{isLeaf: true, value: majorityClass(labels, indices)}
	}

	_, nFeatures := X.Dims()
	bestGini := math.MaxFloat64
	bestFeat := -1
	bestThresh := 0.0
	bestLeft := []int{}
	bestRight := []int{}

	for f := 0; f < nFeatures; f++ {
		// Collect unique threshold candidates
		vals := make([]float64, len(indices))
		for i, idx := range indices {
			vals[i] = X.At(idx, f)
		}
		sort.Float64s(vals)
		thresholds := uniqueFloat64(vals)

		for _, t := range thresholds {
			left := []int{}
			right := []int{}
			for _, idx := range indices {
				if X.At(idx, f) <= t {
					left = append(left, idx)
				} else {
					right = append(right, idx)
				}
			}
			if len(left) == 0 || len(right) == 0 {
				continue
			}
			g := weightedGini(labels, left, right)
			if g < bestGini {
				bestGini = g
				bestFeat = f
				bestThresh = t
				bestLeft = left
				bestRight = right
			}
		}
	}

	if bestFeat == -1 {
		return &dtNode{isLeaf: true, value: majorityClass(labels, indices)}
	}

	return &dtNode{
		featureIdx: bestFeat,
		threshold:  bestThresh,
		left:       dt.buildTree(X, labels, bestLeft, depth+1),
		right:      dt.buildTree(X, labels, bestRight, depth+1),
	}
}

func (dt *decisionTree) Predict(X *mat.Dense) ([]float64, error) {
	if dt.root == nil {
		return nil, fmt.Errorf("ml: DecisionTree.Predict called before Fit")
	}
	nSamples, _ := X.Dims()
	preds := make([]float64, nSamples)
	for i := 0; i < nSamples; i++ {
		preds[i] = dt.predictOne(dt.root, X, i)
	}
	return preds, nil
}

func (dt *decisionTree) predictOne(node *dtNode, X *mat.Dense, i int) float64 {
	if node.isLeaf {
		return node.value
	}
	if X.At(i, node.featureIdx) <= node.threshold {
		return dt.predictOne(node.left, X, i)
	}
	return dt.predictOne(node.right, X, i)
}

func (dt *decisionTree) PredictProba(X *mat.Dense) ([][]float64, error) {
	preds, err := dt.Predict(X)
	if err != nil {
		return nil, err
	}
	classIdx := make(map[float64]int)
	for i, c := range dt.classes {
		classIdx[c] = i
	}
	nClasses := len(dt.classes)
	result := make([][]float64, len(preds))
	for i, p := range preds {
		proba := make([]float64, nClasses)
		if ci, ok := classIdx[p]; ok {
			proba[ci] = 1.0
		}
		result[i] = proba
	}
	return result, nil
}

func (dt *decisionTree) Classes() []float64 { return dt.classes }

// ---- Helpers ----

func uniqueSorted(vals []float64) []float64 {
	seen := make(map[float64]struct{})
	for _, v := range vals {
		seen[v] = struct{}{}
	}
	result := make([]float64, 0, len(seen))
	for v := range seen {
		result = append(result, v)
	}
	sort.Float64s(result)
	return result
}

func uniqueFloat64(sorted []float64) []float64 {
	if len(sorted) == 0 {
		return nil
	}
	out := []float64{sorted[0]}
	for i := 1; i < len(sorted); i++ {
		if sorted[i] != sorted[i-1] {
			out = append(out, sorted[i])
		}
	}
	return out
}

func allSame(labels []float64, indices []int) bool {
	if len(indices) == 0 {
		return true
	}
	v := labels[indices[0]]
	for _, idx := range indices[1:] {
		if labels[idx] != v {
			return false
		}
	}
	return true
}

func majorityClass(labels []float64, indices []int) float64 {
	counts := make(map[float64]int)
	for _, idx := range indices {
		counts[labels[idx]]++
	}
	best, bestCount := 0.0, -1
	for cls, cnt := range counts {
		if cnt > bestCount {
			best, bestCount = cls, cnt
		}
	}
	return best
}

func giniImpurity(labels []float64, indices []int) float64 {
	if len(indices) == 0 {
		return 0.0
	}
	counts := make(map[float64]int)
	for _, idx := range indices {
		counts[labels[idx]]++
	}
	n := float64(len(indices))
	g := 1.0
	for _, cnt := range counts {
		p := float64(cnt) / n
		g -= p * p
	}
	return g
}

func weightedGini(labels []float64, left, right []int) float64 {
	n := float64(len(left) + len(right))
	return float64(len(left))/n*giniImpurity(labels, left) +
		float64(len(right))/n*giniImpurity(labels, right)
}
