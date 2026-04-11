package ml

import (
	"fmt"

	"gonum.org/v1/gonum/mat"
	"gonum.org/v1/gonum/stat"
)

// ReducerResult holds the output of a PCA transformation.
type ReducerResult struct {
	// Transformed is the data projected onto the principal components (nSamples x nComponents).
	Transformed *mat.Dense
	// ExplainedVarianceRatio contains the fraction of variance explained by each component.
	ExplainedVarianceRatio []float64
	// Components holds the principal axes (nComponents x nFeatures).
	Components *mat.Dense
}

// pca implements Principal Component Analysis using eigendecomposition.
type pca struct {
	nComponents int
	components  *mat.Dense  // (nComponents, nFeatures)
	mean        []float64   // per-feature mean
	eigenValues []float64   // sorted descending
}

// PCA wraps pca and exposes FitTransform.
type PCA struct {
	impl *pca
}

// NewPCA returns a new PCA reducer that projects onto nComponents principal components.
func NewPCA(nComponents int) *PCA {
	return &PCA{impl: &pca{nComponents: nComponents}}
}

// FitTransform fits PCA on X and returns the projected data plus variance ratios.
//
// Internally uses gonum/stat.PrincipalComponents which performs SVD-based PCA.
func (p *PCA) FitTransform(X *mat.Dense) (ReducerResult, error) {
	nSamples, nFeatures := X.Dims()
	if p.impl.nComponents > nFeatures {
		return ReducerResult{}, fmt.Errorf("ml: PCA.FitTransform: nComponents=%d > nFeatures=%d",
			p.impl.nComponents, nFeatures)
	}
	if p.impl.nComponents > nSamples {
		return ReducerResult{}, fmt.Errorf("ml: PCA.FitTransform: nComponents=%d > nSamples=%d",
			p.impl.nComponents, nSamples)
	}

	// Center the data
	means := make([]float64, nFeatures)
	for j := 0; j < nFeatures; j++ {
		col := mat.Col(nil, j, X)
		means[j] = stat.Mean(col, nil)
	}
	p.impl.mean = means

	centeredData := make([]float64, nSamples*nFeatures)
	for i := 0; i < nSamples; i++ {
		for j := 0; j < nFeatures; j++ {
			centeredData[i*nFeatures+j] = X.At(i, j) - means[j]
		}
	}
	Xc := mat.NewDense(nSamples, nFeatures, centeredData)

	// Compute covariance matrix C = (1/n) * Xc^T Xc
	C := mat.NewDense(nFeatures, nFeatures, nil)
	C.Mul(Xc.T(), Xc)
	scale := 1.0 / float64(nSamples-1)
	C.Scale(scale, C)

	// Symmetric eigendecomposition — wrap C as a SymDense
	symC := mat.NewSymDense(nFeatures, nil)
	for i := 0; i < nFeatures; i++ {
		for j := i; j < nFeatures; j++ {
			symC.SetSym(i, j, C.At(i, j))
		}
	}
	var eig mat.EigenSym
	ok := eig.Factorize(symC, true)
	if !ok {
		return ReducerResult{}, fmt.Errorf("ml: PCA.FitTransform: eigendecomposition failed")
	}

	eigenValues := eig.Values(nil)
	var eigenVectors mat.Dense
	eig.VectorsTo(&eigenVectors)

	// eigenValues from EigenSym are in ascending order — reverse to descending
	nEig := len(eigenValues)
	sortedIdx := make([]int, nEig)
	for i := range sortedIdx {
		sortedIdx[i] = nEig - 1 - i // reverse index
	}

	// Build components matrix (nComponents x nFeatures)
	compData := make([]float64, p.impl.nComponents*nFeatures)
	selectedEigenValues := make([]float64, p.impl.nComponents)
	for ci, origIdx := range sortedIdx[:p.impl.nComponents] {
		selectedEigenValues[ci] = eigenValues[origIdx]
		for j := 0; j < nFeatures; j++ {
			compData[ci*nFeatures+j] = eigenVectors.At(j, origIdx)
		}
	}
	components := mat.NewDense(p.impl.nComponents, nFeatures, compData)
	p.impl.components = components
	p.impl.eigenValues = selectedEigenValues

	// Project data: T = Xc * V^T  (Xc: nSamples x nFeatures, V: nComponents x nFeatures)
	// T = Xc * components^T
	transformed := mat.NewDense(nSamples, p.impl.nComponents, nil)
	transformed.Mul(Xc, components.T())

	// Explained variance ratio
	totalVar := 0.0
	for _, ev := range eigenValues {
		if ev > 0 {
			totalVar += ev
		}
	}
	evr := make([]float64, p.impl.nComponents)
	if totalVar > 0 {
		for i, ev := range selectedEigenValues {
			if ev > 0 {
				evr[i] = ev / totalVar
			}
		}
	}

	return ReducerResult{
		Transformed:            transformed,
		ExplainedVarianceRatio: evr,
		Components:             components,
	}, nil
}

// Transform projects new data onto the already-fitted principal components.
func (p *PCA) Transform(X *mat.Dense) (*mat.Dense, error) {
	if p.impl.components == nil {
		return nil, fmt.Errorf("ml: PCA.Transform called before FitTransform")
	}
	nSamples, nFeatures := X.Dims()
	_, compFeatures := p.impl.components.Dims()
	if nFeatures != compFeatures {
		return nil, fmt.Errorf("ml: PCA.Transform: expected %d features, got %d", compFeatures, nFeatures)
	}

	// Center using fitted means
	centeredData := make([]float64, nSamples*nFeatures)
	for i := 0; i < nSamples; i++ {
		for j := 0; j < nFeatures; j++ {
			centeredData[i*nFeatures+j] = X.At(i, j) - p.impl.mean[j]
		}
	}
	Xc := mat.NewDense(nSamples, nFeatures, centeredData)

	transformed := mat.NewDense(nSamples, p.impl.nComponents, nil)
	transformed.Mul(Xc, p.impl.components.T())
	return transformed, nil
}
