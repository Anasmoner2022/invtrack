package inventory

import (
	"sort"
	"testing"

	"invtrack/parser"
)

func TestTotalInventoryValue_MatchesExactExpectedTotal(t *testing.T) {
	// Every field here is chosen so the true total is exactly representable
	// in integer cents: 10 items * 50000 units * $999.99 = $499,995,000.00.
	var items []parser.Item
	for i := 0; i < 10; i++ {
		items = append(items, parser.Item{
			SKU:       "BULK",
			Name:      "Bulk Item",
			Category:  "Bulk",
			Quantity:  50000,
			UnitPrice: 999.99,
		})
	}

	const want = 499995000.00
	got := TotalInventoryValue(items)

	diff := got - want
	if diff < 0 {
		diff = -diff
	}
	if diff > 1.0 {
		t.Errorf("TotalInventoryValue = %.2f, want %.2f (diff %.2f, tolerance 1.00)", got, want, diff)
	}
}

func TestGroupByCategory_DoesNotMixCategories(t *testing.T) {
	items := []parser.Item{
		{SKU: "A1", Category: "Hardware", Quantity: 1},
		{SKU: "B1", Category: "Kitchenware", Quantity: 1},
		{SKU: "A2", Category: "Hardware", Quantity: 1},
		{SKU: "B2", Category: "Kitchenware", Quantity: 1},
	}

	groups := GroupByCategory(items)

	hw := groups["Hardware"]
	kw := groups["Kitchenware"]

	if len(hw) != 2 {
		t.Errorf("Hardware bucket: want 2 items, got %d: %+v", len(hw), hw)
	}
	for _, it := range hw {
		if it.Category != "Hardware" {
			t.Errorf("Hardware bucket contains a non-Hardware item: %+v", it)
		}
	}

	if len(kw) != 2 {
		t.Errorf("Kitchenware bucket: want 2 items, got %d: %+v", len(kw), kw)
	}
	for _, it := range kw {
		if it.Category != "Kitchenware" {
			t.Errorf("Kitchenware bucket contains a non-Kitchenware item: %+v", it)
		}
	}
}

func TestLowStockItems_EachPointerKeepsItsOwnItem(t *testing.T) {
	items := []parser.Item{
		{SKU: "LOW1", Quantity: 2},
		{SKU: "LOW2", Quantity: 3},
		{SKU: "OK1", Quantity: 100},
		{SKU: "LOW3", Quantity: 1},
	}

	got := LowStockItems(items, 10)

	if len(got) != 3 {
		t.Fatalf("expected 3 low-stock items, got %d", len(got))
	}

	wantSKUs := map[string]bool{"LOW1": true, "LOW2": true, "LOW3": true}
	seenSKUs := map[string]bool{}
	for _, p := range got {
		seenSKUs[p.SKU] = true
	}
	for sku := range wantSKUs {
		if !seenSKUs[sku] {
			t.Errorf("expected %s to appear among low-stock items, got SKUs: %v", sku, seenSKUs)
		}
	}
	if len(seenSKUs) != 3 {
		t.Errorf("expected 3 distinct SKUs among results (one pointer per item), got %d distinct: %v", len(seenSKUs), seenSKUs)
	}
}

func TestIsBelowThreshold_BoundaryIsNotLowStock(t *testing.T) {
	if IsBelowThreshold(10, 10) {
		t.Error("a quantity exactly at the threshold should NOT count as low stock")
	}
	if !IsBelowThreshold(9, 10) {
		t.Error("a quantity below the threshold should count as low stock")
	}
	if IsBelowThreshold(11, 10) {
		t.Error("a quantity above the threshold should not count as low stock")
	}
}

func TestTopCategoriesByValue_SortedDescendingByTotal(t *testing.T) {
	items := []parser.Item{
		{Category: "Electronics", Quantity: 1, UnitPrice: 500},
		{Category: "Hardware", Quantity: 10, UnitPrice: 5},
		{Category: "Kitchenware", Quantity: 3, UnitPrice: 40},
		{Category: "Office", Quantity: 20, UnitPrice: 2},
		{Category: "Outdoor", Quantity: 2, UnitPrice: 90},
	}
	// Electronics=500, Kitchenware=120, Outdoor=180, Hardware=50, Office=40
	// Correct descending order: Electronics(500), Outdoor(180), Kitchenware(120), Hardware(50), Office(40)

	got := TopCategoriesByValue(items, 5)

	if len(got) != 5 {
		t.Fatalf("expected 5 categories, got %d: %+v", len(got), got)
	}
	if !sort.SliceIsSorted(got, func(i, j int) bool { return got[i].Total > got[j].Total }) {
		t.Errorf("result is not sorted descending by Total: %+v", got)
	}
	if got[0].Category != "Electronics" {
		t.Errorf("expected Electronics to rank first (highest total), got %+v first", got[0])
	}
}
