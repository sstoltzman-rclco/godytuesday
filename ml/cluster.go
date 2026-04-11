package ml

import (
	"fmt"
	"math"
	"math/rand"

	"gonum.org/v1/gonum/mat"
)

// ClusterResult holds the output of a KMeans clustering run.
type ClusterResult struct {
	// Labels contains the cluster index (0..k-1) for each sample.
	Labels []int
	// Centers is a (k, nFeatures) matrix of cluster centroids.
	Centers *mat.Dense
	// Inertia is the sum of squared distances of samples to their nearest centroid.
	Inertia float64
}

// kmeans implements Lloyd's algorithm for K-Means clustering.
type kmeans struct {
	k       int
	maxIter int
	tol     float64
	seed    int64
	hasSeed bool
}

// KMeansOption is a functional option for NewKMeans.
type KMeansOption func(*kmeans)

// WithKMeansSeed sets the random seed for centroid initialization.
func WithKMeansSeed(seed int64) KMeansOption {
	return func(m *kmeans) {
		m.seed = seed
		m.hasSeed = true
	}
}

// WithMaxIter sets the maximum number of Lloyd iterations (default 300).
func WithMaxIter(n int) KMeansOption {
	return func(m *kmeans) { m.maxIter = n }
}

// NewKMeans returns a new KMeans clusterer with k clusters.
// Call Fit on the returned value to cluster data.
func NewKMeans(k int, opts ...KMeansOption) *KMeans {
	km := &kmeans{k: k, maxIter: 300, tol: 1e-4}
	for _, o := range opts {
		o(km)
	}
	return &KMeans{impl: km}
}

// KMeans wraps the internal kmeans and exposes a Fit method.
type KMeans struct {
	impl *kmeans
}

// Fit runs Lloyd's algorithm on X and returns a ClusterResult.
func (km *KMeans) Fit(X *mat.Dense) (ClusterResult, error) {
	nSamples, nFeatures := X.Dims()
	if nSamples < km.impl.k {
		return ClusterResult{}, fmt.Errorf("ml: KMeans.Fit: k=%d > nSamples=%d", km.impl.k, nSamples)
	}

	var rng *rand.Rand
	if km.impl.hasSeed {
		rng = rand.New(rand.NewSource(km.impl.seed)) //nolint:gosec
	} else {
		rng = rand.New(rand.NewSource(rand.Int63())) //nolint:gosec
	}

	// Initialize centers by sampling k distinct rows
	perm := rng.Perm(nSamples)
	centerData := make([]float64, km.impl.k*nFeatures)
	for i := 0; i < km.impl.k; i++ {
		for j := 0; j < nFeatures; j++ {
			centerData[i*nFeatures+j] = X.At(perm[i], j)
		}
	}
	centers := mat.NewDense(km.impl.k, nFeatures, centerData)

	labels := make([]int, nSamples)

	for iter := 0; iter < km.impl.maxIter; iter++ {
		// Assignment step
		changed := false
		for i := 0; i < nSamples; i++ {
			row := rowAt(X, i)
			best := 0
			bestDist := math.MaxFloat64
			for c := 0; c < km.impl.k; c++ {
				d := euclideanDistance(row, rowAt(centers, c))
				if d < bestDist {
					bestDist = d
					best = c
				}
			}
			if labels[i] != best {
				labels[i] = best
				changed = true
			}
		}

		// Update step
		newCenterData := make([]float64, km.impl.k*nFeatures)
		counts := make([]int, km.impl.k)
		for i := 0; i < nSamples; i++ {
			c := labels[i]
			counts[c]++
			for j := 0; j < nFeatures; j++ {
				newCenterData[c*nFeatures+j] += X.At(i, j)
			}
		}
		maxShift := 0.0
		for c := 0; c < km.impl.k; c++ {
			if counts[c] == 0 {
				// Re-initialize empty cluster to a random point
				ri := rng.Intn(nSamples)
				for j := 0; j < nFeatures; j++ {
					newCenterData[c*nFeatures+j] = X.At(ri, j)
				}
			} else {
				for j := 0; j < nFeatures; j++ {
					newCenterData[c*nFeatures+j] /= float64(counts[c])
				}
			}
			// Measure shift of this centroid
			shift := 0.0
			for j := 0; j < nFeatures; j++ {
				d := newCenterData[c*nFeatures+j] - centers.At(c, j)
				shift += d * d
			}
			if math.Sqrt(shift) > maxShift {
				maxShift = math.Sqrt(shift)
			}
		}
		centers = mat.NewDense(km.impl.k, nFeatures, newCenterData)

		if !changed || maxShift < km.impl.tol {
			break
		}
	}

	// Compute inertia
	inertia := 0.0
	for i := 0; i < nSamples; i++ {
		c := labels[i]
		d := euclideanDistance(rowAt(X, i), rowAt(centers, c))
		inertia += d * d
	}

	return ClusterResult{
		Labels:  labels,
		Centers: centers,
		Inertia: inertia,
	}, nil
}
