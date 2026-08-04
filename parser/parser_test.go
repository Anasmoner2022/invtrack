package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempCSV(t *testing.T, contents string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.csv")
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatalf("writing temp csv: %v", err)
	}
	return path
}

func TestParseFile_Basic(t *testing.T) {
	csv := "sku,name,category,quantity,unit_price\n" +
		"SKU001,Widget A,Hardware,120,4.50\n" +
		"SKU002,Bolt Set,Hardware,15,2.25\n"

	path := writeTempCSV(t, csv)
	items, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].SKU != "SKU001" || items[0].Quantity != 120 || items[0].UnitPrice != 4.50 {
		t.Errorf("unexpected first item: %+v", items[0])
	}
}

func TestParseFile_SkipsBlankLines(t *testing.T) {
	csv := "sku,name,category,quantity,unit_price\n" +
		"SKU001,Widget A,Hardware,120,4.50\n" +
		"\n" +
		"SKU002,Bolt Set,Hardware,15,2.25\n"

	items, err := ParseFile(writeTempCSV(t, csv))
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items (blank line skipped), got %d", len(items))
	}
}

func TestParseFile_MalformedRowReturnsError(t *testing.T) {
	csv := "sku,name,category,quantity,unit_price\n" +
		"SKU001,Widget A,Hardware,not-a-number,4.50\n"

	_, err := ParseFile(writeTempCSV(t, csv))
	if err == nil {
		t.Fatal("expected an error for a non-numeric quantity, got nil")
	}
}

// Two rows describe the same logical category but one has a leading space
// (a common artifact of exporting CSV from a spreadsheet). They must
// normalize to the same category string.
func TestParseFile_TrimsWhitespaceInFields(t *testing.T) {
	csv := "sku,name,category,quantity,unit_price\n" +
		"SKU001,Widget A,Hardware,120,4.50\n" +
		"SKU002,Bolt Set, Hardware,15,2.25\n" // note the leading space before "Hardware"

	items, err := ParseFile(writeTempCSV(t, csv))
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Category != items[1].Category {
		t.Errorf("categories should normalize to the same value: %q vs %q",
			items[0].Category, items[1].Category)
	}
}
