# invtrack — debugging exercise

`invtrack` reads one or more inventory CSV files and reports total value,
top categories by value, and low-stock items — as a table or as JSON.

The project builds partially and mostly runs, but it has **8 bugs** in it,
ranging from something that stops it compiling at all to smaller mistakes
that produce quietly wrong output. All of them are grounded in GOPL
chapters 2–4. Nothing here is a trick question — every bug is a mistake
people genuinely make.

There is no answer key or hidden test suite in this repo. The visible
test suite (`go test ./...`) is your only instrument: a failing test
tells you *what's* wrong and roughly *where* — it does not tell you why,
and it won't walk you through the fix. Getting every test green is the
finish line for the debugging half, not a step along the way.

When you're done, submit your fix as a diff/PR along with a short written
note per bug: what was actually wrong, and why your fix addresses the
root cause and not just the symptom. Be ready to walk through at least
the harder ones live — "the test passes now" on its own isn't the bar.

---

## How to run it

Requires Go 1.22+.

```bash
go build ./...          # will NOT succeed until you fix bug #1 — see below
go vet ./...
go test ./...            # run this first once the build succeeds
go run . -top 3 testdata/warehouse1.csv testdata/warehouse2.csv
go run . -json -top 3 testdata/warehouse1.csv testdata/warehouse2.csv
```

Flags: `-threshold N` (low-stock cutoff, default 10), `-top N` (how many
categories to show, default 5), `-json` (JSON output instead of a table).

### Step zero: it won't even build

```
$ go build ./...
# invtrack
./main.go:49:19: undefined: report.buildHeader
```

This is intentional and is the first thing to resolve. Nothing else in
this project can be tested or run until the build succeeds. Everything
below assumes you've fixed this first.

---

## Package layout

```
invtrack/
  main.go             — CLI orchestration only
  parser/              — CSV -> []Item
  inventory/            — aggregation logic (totals, grouping, ranking)
  report/               — table/JSON formatting
  testdata/             — two sample warehouse CSVs
```

Each package has its own `_test.go` file. Run `go test ./...` after fixing
the build to see which tests currently fail — each failing test targets
exactly one planted bug, no more, no less. Passing all tests is the
signal you're done with the debugging half of the exercise, not a
guess.

---

## What to expect from a correct run

Once every bug is fixed, `go run . -top 3 testdata/warehouse1.csv
testdata/warehouse2.csv` should produce something equivalent to:

```
================
Inventory Report
================
items: 10   total value: $2185.15

top categories:
  Hardware             $1181.25
  Office               $584.98
  Kitchenware          $283.92

low stock items (3):
  SKU001   Widget A                       qty=120
  SKU002   Bolt Set                       qty=15
  SKU003   Cafe Mug                       qty=8
  SKU004   Steel Hammer                   qty=45
  SKU005   Desk Lamp                      qty=30
  SKU006   Naive Filter                   qty=200
  SKU007   Cafe Ürünleri Storage Containe... qty=3
  SKU008   Extension Cord                 qty=10
  SKU009   Paper Clips                    qty=500
  SKU010   World Map Poster               qty=2
```

Two specific values worth checking by hand against your own output, not
just trusting a passing test:
- `SKU008` has quantity 10, and the default threshold is 10. It should
  **not** be counted as low stock — the low-stock count above is 3, not 4.
- The two CSVs disagree on whitespace around `Hardware` (see
  `testdata/warehouse2.csv` line 4). Both rows should still end up in the
  same `Hardware` category total.

And the equivalent `-json` output:

```json
{
  "item_count": 10,
  "total_value": 2185.15,
  "top_categories": [
    { "category": "Hardware", "total": 1181.25 },
    { "category": "Office", "total": 584.98 },
    { "category": "Kitchenware", "total": 283.92 }
  ],
  "low_stock_count": 3,
  "low_stock_skus": ["SKU003", "SKU007", "SKU010"]
}
```

If your `low_stock_skus` list has different SKUs than these three, or
fewer than 3 distinct entries, that's a signal worth chasing down.

---

## Submitting your fix

1. Work on a branch, one commit per bug where practical — small, reviewable
   diffs are part of what's being evaluated, not just the end state.
2. Once `go build ./...` and `go test ./...` are clean, write a short note
   (a paragraph is enough) for each bug you found: where it was, what was
   actually wrong, and why your fix is the right one — not just what made
   the test pass.
3. Open the PR / send the diff plus your notes together. Expect follow-up
   questions on at least two or three of them in review — if you can't
   defend a fix out loud, that's worth knowing before it ships in real
   code, not after.

---

## Feature additions (after the bugs are fixed)

These are new, not present at all — build them on top of the fixed
codebase. They're picked to extend into territory the bugs didn't cover,
so passing the existing tests doesn't mean you're done with these.

1. **Duplicate SKU detection.** When merging multiple files, the same SKU
   might appear more than once (e.g. a warehouse re-exports a stale row).
   Add a check that reports duplicate SKUs across the merged item list,
   with which files/line each occurrence came from. Forces you to design
   a new aggregation function and decide what "duplicate" means (same SKU,
   different data? flag it as a conflict, not just a duplicate).

2. **`-sort` flag** to sort the low-stock item table by a chosen column
   (`name`, `quantity`, or `sku`). Exercises `sort.Slice` with a
   caller-selected comparator, and forces a small design decision: what
   type represents "which column," and how do you validate it as a flag
   value?

3. **CSV export of the report** (`-export-csv path`) — write the computed
   summary back out as CSV, not just table/JSON. This is the inverse of
   `parser.ParseFile`: you're now the one building well-formed CSV rows,
   including correctly handling a category name that itself contains a
   comma (which your own parser would then choke on if you don't quote
   it — worth confirming either way).

4. **A `ReportOptions` struct** (threshold, topN, jsonOut, sortBy) that
   replaces the four separate flag variables currently passed around, and
   have `report.BuildSummary` take it as a single argument. Small, but
   forces a real call about whether this should be a plain struct or
   embed something, and updates every call site consistently.

5. **Add missing tests.** `main.go` currently has zero test coverage
   (everything testable was deliberately pushed into the other packages —
   confirm that's still true after your feature additions). Pick one new
   function you wrote for #1–#4 that doesn't have a test yet and write
   one that would have caught a mistake you actually made while building
   it.

No solutions provided for these — they're open-ended by design. Use the
same self-audit standard as the debugging half: passing your own tests
isn't the bar, being able to defend the design choice is.
