// Package report formats inventory analysis results for display.
package report

import (
	"fmt"
	"strings"

	"invtrack/inventory"
	"invtrack/parser"
)

// Summary is the top-level report structure, also used as the JSON output
// shape when -json is passed.
type Summary struct {
	ItemCount     int                       `json:"item_count"`
	TotalValue    float64                   `json:"total_value"`
	TopCategories []inventory.CategoryTotal `json:"top_categories"`
	LowStockCount int                       `json:"low_stock_count"`
	LowStockSKUs  []string                  `json:"low_stock_skus,omitempty"`
}

// Truncate shortens name to at most maxLen characters, appending "..." if
// it was shortened. maxLen counts characters, not bytes, and the result
// must always be valid UTF-8.
func Truncate(name string, maxLen int) string {
	if len(name) <= maxLen {
		return name
	}
	return name[:maxLen] + "..."
}

// buildHeader renders the report's title banner. Unexported: it's an
// internal formatting detail of this package, not part of report's public
// API. Callers outside this package should go through FormatTable, which
// calls this internally.
func BuildHeader(title string) string {
	bar := strings.Repeat("=", len(title))
	return fmt.Sprintf("%s\n%s\n%s\n", bar, title, bar)
}

// FormatTable renders a human-readable table for the given summary and
// item list.
func FormatTable(title string, items []parser.Item, s Summary) string {
	var b strings.Builder
	b.WriteString(BuildHeader(title))
	b.WriteString(fmt.Sprintf("items: %d   total value: $%.2f\n\n", s.ItemCount, s.TotalValue))

	b.WriteString("top categories:\n")
	for _, c := range s.TopCategories {
		b.WriteString(fmt.Sprintf("  %-20s $%.2f\n", c.Category, c.Total))
	}

	b.WriteString(fmt.Sprintf("\nlow stock items (%d):\n", s.LowStockCount))
	for _, it := range items {
		b.WriteString(fmt.Sprintf("  %-8s %-30s qty=%d\n", it.SKU, Truncate(it.Name, 30), it.Quantity))
	}

	return b.String()
}

// BuildSummary assembles a Summary from a full item list, given the
// low-stock threshold and how many top categories to include.
func BuildSummary(items []parser.Item, threshold, topN int) Summary {
	low := inventory.LowStockItems(items, threshold)
	skus := make([]string, 0, len(low))
	for _, it := range low {
		skus = append(skus, it.SKU)
	}

	return Summary{
		ItemCount:     len(items),
		TotalValue:    inventory.TotalInventoryValue(items),
		TopCategories: inventory.TopCategoriesByValue(items, topN),
		LowStockCount: len(low),
		LowStockSKUs:  skus,
	}
}
