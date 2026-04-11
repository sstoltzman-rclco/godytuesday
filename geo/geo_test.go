package geo

import (
	"math"
	"strings"
	"testing"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

func TestHaversine(t *testing.T) {
	// New York to London ≈ 5570 km
	nyc := Point{Lat: 40.7128, Lon: -74.0060}
	london := Point{Lat: 51.5074, Lon: -0.1278}

	dist := Haversine(nyc, london)
	if math.Abs(dist-5570) > 50 {
		t.Errorf("NYC to London = %.0f km, expected ~5570 km", dist)
	}
}

func TestHaversineSamePoint(t *testing.T) {
	p := Point{Lat: 40.7128, Lon: -74.0060}
	dist := Haversine(p, p)
	if dist != 0 {
		t.Errorf("same point distance = %f, want 0", dist)
	}
}

func TestDistanceMatrix(t *testing.T) {
	points := []Point{
		{Lat: 0, Lon: 0},
		{Lat: 0, Lon: 1},
		{Lat: 1, Lon: 0},
	}
	matrix := DistanceMatrix(points)
	if len(matrix) != 3 {
		t.Fatalf("matrix size = %d, want 3", len(matrix))
	}
	// Diagonal should be 0
	for i := range matrix {
		if matrix[i][i] != 0 {
			t.Errorf("diagonal[%d] = %f, want 0", i, matrix[i][i])
		}
	}
	// Symmetric
	if matrix[0][1] != matrix[1][0] {
		t.Error("distance matrix should be symmetric")
	}
}

func TestPointsFromDataFrame(t *testing.T) {
	df := dataframe.New(
		series.New([]float64{40.7128, 51.5074, 35.6762}, series.Float, "lat"),
		series.New([]float64{-74.006, -0.1278, 139.6503}, series.Float, "lon"),
		series.New([]string{"NYC", "London", "Tokyo"}, series.String, "city"),
	)

	points, err := PointsFromDataFrame(&df, "lat", "lon")
	if err != nil {
		t.Fatalf("PointsFromDataFrame() error = %v", err)
	}
	if len(points) != 3 {
		t.Fatalf("got %d points, want 3", len(points))
	}
	if points[0].Lat != 40.7128 {
		t.Errorf("point[0].Lat = %f, want 40.7128", points[0].Lat)
	}
	// Properties should include city
	if points[0].Properties["city"] != "NYC" {
		t.Errorf("point[0].city = %v, want NYC", points[0].Properties["city"])
	}
}

func TestLoadGeoJSONFromReader(t *testing.T) {
	geojsonData := `{
		"type": "FeatureCollection",
		"features": [
			{
				"type": "Feature",
				"properties": {"name": "Test Point"},
				"geometry": {"type": "Point", "coordinates": [-74.006, 40.7128]}
			},
			{
				"type": "Feature",
				"properties": {"name": "Test Region", "id": "R1"},
				"geometry": {"type": "Polygon", "coordinates": [[[0,0],[1,0],[1,1],[0,1],[0,0]]]}
			}
		]
	}`

	gd, err := LoadGeoJSONFromReader(strings.NewReader(geojsonData))
	if err != nil {
		t.Fatalf("LoadGeoJSONFromReader() error = %v", err)
	}
	if len(gd.Points) != 1 {
		t.Errorf("points = %d, want 1", len(gd.Points))
	}
	if len(gd.Regions) != 1 {
		t.Errorf("regions = %d, want 1", len(gd.Regions))
	}
	if gd.Regions[0].Name != "Test Region" {
		t.Errorf("region name = %q, want %q", gd.Regions[0].Name, "Test Region")
	}
}
