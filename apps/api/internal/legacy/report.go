package legacy

import (
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
)

// TableStat counts what happened to the rows of one table.
type TableStat struct{ Inserted, Updated, Skipped int }

// Report summarises a Run.
type Report struct {
	Tables       map[string]*TableStat
	Order        []string // tables in processing order
	MissingFiles []string // legacy files referenced but not found, sorted
	Notes        []string // why rows were skipped
	DryRun       bool
}

func newReport(dry bool) *Report {
	return &Report{Tables: map[string]*TableStat{}, DryRun: dry}
}

func (r *Report) stat(table string) *TableStat {
	s, ok := r.Tables[table]
	if !ok {
		s = &TableStat{}
		r.Tables[table] = s
		r.Order = append(r.Order, table)
	}
	return s
}

func (r *Report) note(format string, args ...any) {
	r.Notes = append(r.Notes, fmt.Sprintf(format, args...))
}

// Write prints the report as a table, followed by notes and missing files.
func (r Report) Write(w io.Writer) {
	if r.DryRun {
		fmt.Fprintln(w, "DRY RUN: nothing was written")
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TABLE\tINSERTED\tUPDATED\tSKIPPED")
	var ti, tu, ts int
	for _, name := range r.Order {
		s := r.Tables[name]
		fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", name, s.Inserted, s.Updated, s.Skipped)
		ti, tu, ts = ti+s.Inserted, tu+s.Updated, ts+s.Skipped
	}
	fmt.Fprintf(tw, "TOTAL\t%d\t%d\t%d\n", ti, tu, ts)
	tw.Flush()
	if len(r.Notes) > 0 {
		fmt.Fprintf(w, "\nSkipped rows (%d):\n", len(r.Notes))
		for _, n := range r.Notes {
			fmt.Fprintf(w, "  - %s\n", n)
		}
	}
	if len(r.MissingFiles) > 0 {
		files := append([]string(nil), r.MissingFiles...)
		sort.Strings(files)
		fmt.Fprintf(w, "\nMissing files (%d):\n", len(files))
		for _, f := range files {
			fmt.Fprintf(w, "  - %s\n", f)
		}
	}
}
