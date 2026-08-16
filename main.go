// Command invtrack reads one or more inventory CSV files and prints a
// report: total value, top categories by value, and low-stock items.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"invtrack/parser"
	"invtrack/report"
)

func main() {
	threshold := flag.Int("threshold", 10, "quantity below which an item counts as low stock")
	topN := flag.Int("top", 5, "number of top categories to show")
	jsonOut := flag.Bool("json", false, "emit the report as JSON instead of a table")
	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "usage: invtrack [-threshold N] [-top N] [-json] file.csv [file2.csv ...]")
		os.Exit(1)
	}

	var allItems []parser.Item
	for _, p := range paths {
		items, err := parser.ParseFile(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		allItems = append(allItems, items...)
	}

	summary := report.BuildSummary(allItems, *threshold, *topN)

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(summary); err != nil {
			fmt.Fprintf(os.Stderr, "error encoding JSON: %v\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Print(report.BuildHeader("Inventory Report"))

	fmt.Print(report.FormatTable("Inventory Report", allItems, summary))
}

// go vet ./...
// go test ./...            # run this first once the build succeeds
// go run . -top 3 testdata/warehouse1.csv testdata/warehouse2.csv
// go run . -json -top 3 testdata/warehouse1.csv testdata/warehouse2.csv

// invtrack/
//   main.go             — CLI orchestration only
//   parser/              — CSV -> []Item
//   inventory/            — aggregation logic (totals, grouping, ranking)
//   report/               — table/JSON formatting
//   testdata/             — two sample warehouse CSVs

//   go run . -top 3 testdata/warehouse1.csv testdata/warehouse2.csv
