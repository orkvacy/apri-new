package legacy

import (
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
)

// TableStat counts what happened to the rows of one table.
type TableStat struct{ Inserted, Updated, Skipped int }

// UnservableFile is a referenced file that was not copied because its
// extension is not served by the new site.
type UnservableFile struct{ Table, Slug, Column, Path string }

// Report summarises a Run.
type Report struct {
	Tables       map[string]*TableStat
	Order        []string         // tables in processing order
	MissingFiles []string         // legacy files referenced but not found, sorted
	Unservable   []UnservableFile // files with a disallowed extension (not copied)
	Notes        []string         // skipped rows and warnings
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
		fmt.Fprintf(w, "\nNotes (%d):\n", len(r.Notes))
		for _, n := range r.Notes {
			fmt.Fprintf(w, "  - %s\n", n)
		}
	}
	if len(r.Unservable) > 0 {
		fmt.Fprintf(w, "\nUnservable files, not copied (%d):\n", len(r.Unservable))
		for _, u := range r.Unservable {
			fmt.Fprintf(w, "  - %s %s %s: %s\n", u.Table, u.Slug, u.Column, u.Path)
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
