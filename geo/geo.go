// Package geo provides geospatial analysis tools for DataFrames.
package geo

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/go-gota/gota/dataframe"
	geojson "github.com/paulmach/go.geojson"
)

// Point represents a geographic coordinate.
type Point struct {
	Lat, Lon   float64
	Properties map[string]interface{}
}

// Region represents a named geographic region.
type Region struct {
	Name       string
	ID         string
	Geometry   *geojson.Geometry
	Properties map[string]interface{}
}

// GeoData holds loaded GeoJSON data.
type GeoData struct {
	Regions []Region
	Points  []Point
}

// LoadGeoJSON loads a GeoJSON file.
func LoadGeoJSON(path string) (*GeoData, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening geojson: %w", err)
	}
	defer f.Close()
	return LoadGeoJSONFromReader(f)
}

// LoadGeoJSONFromReader reads GeoJSON from an io.Reader.
func LoadGeoJSONFromReader(r io.Reader) (*GeoData, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("reading geojson: %w", err)
	}

	fc, err := geojson.UnmarshalFeatureCollection(data)
	if err != nil {
		// Try single feature
		f, err2 := geojson.UnmarshalFeature(data)
		if err2 != nil {
			return nil, fmt.Errorf("parsing geojson: %w", err)
		}
		fc = geojson.NewFeatureCollection()
		fc.AddFeature(f)
	}

	gd := &GeoData{}
	for _, feature := range fc.Features {
		if feature.Geometry == nil {
			continue
		}

		name, _ := feature.Properties["name"].(string)
		id, _ := feature.Properties["id"].(string)
		if id == "" {
			id, _ = feature.Properties["ID"].(string)
		}

		switch feature.Geometry.Type {
		case geojson.GeometryPoint:
			coords := feature.Geometry.Point
			gd.Points = append(gd.Points, Point{
				Lat:        coords[1],
				Lon:        coords[0],
				Properties: propsToMap(feature.Properties),
			})
		case geojson.GeometryPolygon, geojson.GeometryMultiPolygon:
			gd.Regions = append(gd.Regions, Region{
				Name:       name,
				ID:         id,
				Geometry:   feature.Geometry,
				Properties: propsToMap(feature.Properties),
			})
		}
	}
	return gd, nil
}

// PointsFromDataFrame extracts points from a DataFrame with lat/lon columns.
func PointsFromDataFrame(df *dataframe.DataFrame, latCol, lonCol string) ([]Point, error) {
	latS := df.Col(latCol)
	lonS := df.Col(lonCol)
	if latS.Err != nil {
		return nil, fmt.Errorf("latitude column %q: %w", latCol, latS.Err)
	}
	if lonS.Err != nil {
		return nil, fmt.Errorf("longitude column %q: %w", lonCol, lonS.Err)
	}

	points := make([]Point, 0, df.Nrow())
	for i := 0; i < df.Nrow(); i++ {
		lat, lok := toFloat(latS.Val(i))
		lon, lok2 := toFloat(lonS.Val(i))
		if !lok || !lok2 || math.IsNaN(lat) || math.IsNaN(lon) {
			continue
		}
		props := make(map[string]interface{})
		for _, name := range df.Names() {
			if name != latCol && name != lonCol {
				props[name] = df.Col(name).Val(i)
			}
		}
		points = append(points, Point{Lat: lat, Lon: lon, Properties: props})
	}
	return points, nil
}

// Haversine computes the great-circle distance in kilometers between two points.
func Haversine(p1, p2 Point) float64 {
	const R = 6371.0 // Earth radius in km
	lat1 := p1.Lat * math.Pi / 180
	lat2 := p2.Lat * math.Pi / 180
	dLat := (p2.Lat - p1.Lat) * math.Pi / 180
	dLon := (p2.Lon - p1.Lon) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

// DistanceMatrix computes pairwise distances between all points in kilometers.
func DistanceMatrix(points []Point) [][]float64 {
	n := len(points)
	matrix := make([][]float64, n)
	for i := range matrix {
		matrix[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			d := Haversine(points[i], points[j])
			matrix[i][j] = d
			matrix[j][i] = d
		}
	}
	return matrix
}

func propsToMap(p map[string]interface{}) map[string]interface{} {
	// Deep copy via json round-trip to avoid shared references
	data, _ := json.Marshal(p)
	var result map[string]interface{}
	json.Unmarshal(data, &result)
	if result == nil {
		return make(map[string]interface{})
	}
	return result
}

func toFloat(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	default:
		return 0, false
	}
}
