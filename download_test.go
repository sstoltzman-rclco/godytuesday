package godytuesday

import (
	"testing"
)

func TestParseDataFrameCSV(t *testing.T) {
	data := []byte("name,age,city\nAlice,30,NYC\nBob,25,LA\n")
	df, err := parseDataFrame("test.csv", data)
	if err != nil {
		t.Fatalf("parseDataFrame(csv) error = %v", err)
	}
	if df.Nrow() != 2 {
		t.Errorf("rows = %d, want 2", df.Nrow())
	}
	if df.Ncol() != 3 {
		t.Errorf("cols = %d, want 3", df.Ncol())
	}
}

func TestParseDataFrameTSV(t *testing.T) {
	data := []byte("name\tage\tcity\nAlice\t30\tNYC\nBob\t25\tLA\n")
	df, err := parseDataFrame("test.tsv", data)
	if err != nil {
		t.Fatalf("parseDataFrame(tsv) error = %v", err)
	}
	if df.Nrow() != 2 {
		t.Errorf("rows = %d, want 2", df.Nrow())
	}
	if df.Ncol() != 3 {
		t.Errorf("cols = %d, want 3", df.Ncol())
	}
}

func TestParseDataFrameJSON(t *testing.T) {
	data := []byte(`[{"name":"Alice","age":30},{"name":"Bob","age":25}]`)
	df, err := parseDataFrame("test.json", data)
	if err != nil {
		t.Fatalf("parseDataFrame(json) error = %v", err)
	}
	if df.Nrow() != 2 {
		t.Errorf("rows = %d, want 2", df.Nrow())
	}
	if df.Ncol() != 2 {
		t.Errorf("cols = %d, want 2", df.Ncol())
	}
}

func TestParseDataFrameUnsupported(t *testing.T) {
	_, err := parseDataFrame("test.xlsx", []byte("data"))
	if err == nil {
		t.Error("parseDataFrame(xlsx) should return error for unsupported format")
	}
}

func TestFileExt(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"file.csv", ".csv"},
		{"file.tsv", ".tsv"},
		{"file.json", ".json"},
		{"file.tar.gz", ".gz"},
		{"noext", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fileExt(tt.name)
			if got != tt.want {
				t.Errorf("fileExt(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestFileBaseName(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"file.csv", "file"},
		{"data.tsv", "data"},
		{"noext", "noext"},
		{"file.tar.gz", "file.tar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fileBaseName(tt.name)
			if got != tt.want {
				t.Errorf("fileBaseName(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestFilterFiles(t *testing.T) {
	available := []string{"data.csv", "metadata.json", "readme.md"}

	tests := []struct {
		name      string
		requested []string
		want      int
	}{
		{"match by name", []string{"data.csv"}, 1},
		{"match by base name", []string{"data"}, 1},
		{"match multiple", []string{"data", "metadata"}, 2},
		{"no match", []string{"nonexistent"}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterFiles(available, tt.requested)
			if len(got) != tt.want {
				t.Errorf("filterFiles() returned %d files, want %d", len(got), tt.want)
			}
		})
	}
}
