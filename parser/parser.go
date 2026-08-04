// Package parser reads inventory CSV files into Item records.
package parser

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Item represents one inventory record parsed from a CSV row.
type Item struct {
	SKU       string
	Name      string
	Category  string
	Quantity  int
	UnitPrice float64
}

// ParseFile reads a CSV file in the format:
//
//	sku,name,category,quantity,unit_price
//
// The first line is treated as a header and skipped. Blank lines are
// skipped. Returns an error naming the file and line number on any
// malformed row.
func ParseFile(path string) ([]Item, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()

	var items []Item
	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if lineNum == 1 {
			continue // header row
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		item, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, lineNum, err)
		}
		items = append(items, item)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return items, nil
}

// parseLine parses a single CSV row into an Item.
func parseLine(line string) (Item, error) {
	fields := strings.Split(line, ",")
	if len(fields) != 5 {
		return Item{}, fmt.Errorf("expected 5 fields, got %d: %q", len(fields), line)
	}

	sku := fields[0]
	name := fields[1]
	category := fields[2]

	qty, err := strconv.Atoi(fields[3])
	if err != nil {
		return Item{}, fmt.Errorf("invalid quantity %q: %w", fields[3], err)
	}

	price, err := strconv.ParseFloat(fields[4], 64)
	if err != nil {
		return Item{}, fmt.Errorf("invalid unit price %q: %w", fields[4], err)
	}

	return Item{
		SKU:       sku,
		Name:      name,
		Category:  category,
		Quantity:  qty,
		UnitPrice: price,
	}, nil
}
