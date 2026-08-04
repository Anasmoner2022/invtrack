package report

import (
	"strings"
	"testing"
	"unicode/utf8"

	"invtrack/parser"
)

func TestTruncate_NoOpWhenShortEnough(t *testing.T) {
	got := Truncate("Bolt", 10)
	if got != "Bolt" {
		t.Errorf("Truncate should not modify a string shorter than maxLen, got %q", got)
	}
}

func TestTruncate_ProducesValidUTF8ForMultibyteNames(t *testing.T) {
	// "Zürich Clock" — 'ü' is a 2-byte UTF-8 sequence. Cutting at byte
	// offset 2 lands in the middle of it if truncation is byte-based
	// instead of rune-based.
	name := "Zürich Clock"
	got := Truncate(name, 2)
	trimmed := strings.TrimSuffix(got, "...")

	if !utf8.ValidString(trimmed) {
		t.Errorf("Truncate produced invalid UTF-8 for %q: got %q (bytes: %v)",
			name, trimmed, []byte(trimmed))
	}
}

func TestFormatTable_IncludesTitleAndItems(t *testing.T) {
	items := []parser.Item{
		{SKU: "SKU001", Name: "Widget A", Category: "Hardware", Quantity: 5},
	}
	s := Summary{ItemCount: 1, TotalValue: 22.5}

	out := FormatTable("Warehouse Report", items, s)

	if !strings.Contains(out, "Warehouse Report") {
		t.Error("FormatTable output should contain the title")
	}
	if !strings.Contains(out, "SKU001") {
		t.Error("FormatTable output should contain each item's SKU")
	}
}
