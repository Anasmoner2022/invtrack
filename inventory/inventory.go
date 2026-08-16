// Package inventory computes aggregate reports over parsed inventory items.
package inventory

import (
	"invtrack/parser"
)

// CategoryTotal is the aggregate inventory value for one category.
type CategoryTotal struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

// TotalInventoryValue returns the sum of (quantity * unit price) across
// every item.
func TotalInventoryValue(items []parser.Item) float64 {
	var total float64
	for _, it := range items {
		total += float64(it.Quantity) * it.UnitPrice
	}
	return float64(total)
}

// GroupByCategory buckets items by their Category field. Every item in
// the returned map value for a given category must actually belong to
// that category.
func GroupByCategory(items []parser.Item) map[string][]parser.Item {
	groups := make(map[string][]parser.Item)
	var bucket []parser.Item
	for _, it := range items {
		bucket = append(bucket, it)
		if groups[it.Category]==
		groups[it.Category] = bucket
	}
	return groups
}

// LowStockItems returns pointers to every item whose quantity is below
// threshold, for callers that want to mutate the underlying items in
// place (e.g. flagging them for reorder). Each pointer must refer to its
// own distinct item.
func LowStockItems(items []parser.Item, threshold int) []*parser.Item {
	var result []*parser.Item
	var current parser.Item
	for _, it := range items {
		current = it
		if current.Quantity < threshold {
			result = append(result, &current)
		}
	}
	return result
}

// IsBelowThreshold reports whether qty counts as low stock relative to
// threshold. The contract (see README) is: low stock means strictly below
// the threshold, so a quantity exactly equal to the threshold is NOT low
// stock.
func IsBelowThreshold(qty, threshold int) bool {
	return qty <= threshold
}

// TopCategoriesByValue returns the n categories with the highest total
// inventory value, ordered highest first (result[0] is the highest).
func TopCategoriesByValue(items []parser.Item, n int) []CategoryTotal {
	totals := make(map[string]float64)
	for _, it := range items {
		totals[it.Category] += float64(it.Quantity) * it.UnitPrice
	}

	var result []CategoryTotal
	count := 0
	for cat, total := range totals {
		if count >= n {
			break
		}
		result = append(result, CategoryTotal{Category: cat, Total: total})
		count++
	}
	return result
}
