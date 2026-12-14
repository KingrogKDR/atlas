// Command atlas shows what a change to a Go module touches.
//
//	atlas diff [base]
//
// lists the functions changed between base (default: the merge-base with
// main) and the working tree, and every function in the module that calls
// them, up to entry points.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const usage = "usage: atlas diff [base]"

func main() {
	if len(os.Args) < 2 || os.Args[1] != "diff" || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := diff(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "atlas:", err)
		os.Exit(1)
	}
}

func diff(args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	base := ""
	if len(args) == 1 {
		base = args[0]
	} else if base, err = git(root, "merge-base", "main", "HEAD"); err != nil {
		return err
	}
	changed, err := changedLines(root, base)
	if err != nil {
		return err
	}
	g, err := buildGraph(dir)
	if err != nil {
		return err
	}

	var touched []*node
	for _, n := range g.nodes {
		if n.file != "" && overlaps(changed[n.file], n.start, n.end) {
			touched = append(touched, n)
		}
	}
	report(os.Stdout, dir, base, g, g.blastRadius(touched))
	return nil
}

func overlaps(ranges []lineRange, start, end int) bool {
	for _, r := range ranges {
		if r.start <= end && start <= r.end {
			return true
		}
	}
	return false
}

func report(w io.Writer, dir, base string, g *graph, r blast) {
	rel := func(file string) string {
		if p, err := filepath.Rel(dir, file); err == nil {
			return p
		}
		return file
	}
	label := func(n *node) string {
		s := n.name
		if n.generated {
			s += " (generated)"
		}
		if n.test {
			s += " (test)"
		}
		return s
	}

	fmt.Fprintf(w, "atlas diff %s\n%s\n\n", base, g.stats)
	fmt.Fprintf(w, "Touched (%d)\n", len(r.touched))
	for _, n := range r.touched {
		fmt.Fprintf(w, "  %s  %s:%d\n", label(n), rel(n.file), n.start)
		production, tests := g.callersOf(n)
		callers := production
		if n.test {
			callers = tests
		}
		if len(callers) == 0 {
			fmt.Fprintln(w, "    no callers found")
		}
		for _, c := range callers {
			via := ""
			switch g.callers[n][c] {
			case dynamic:
				via = "  (via interface or func value)"
			case candidate:
				via = "  (candidate: type fits, no value traced)"
			}
			fmt.Fprintf(w, "    ← %s%s\n", label(c), via)
		}
		if !n.test && len(tests) > 0 {
			fmt.Fprintf(w, "    ← %d tests\n", len(tests))
		}
	}

	fmt.Fprintf(w, "\nBlast radius: %d callers up to %d entry points\n", len(r.reached), len(r.entries))
	fmt.Fprintf(w, "  entry points: %s\n", strings.Join(names(r.entries), ", "))
	fmt.Fprintf(w, "  called back from dependencies: %s\n", strings.Join(names(r.boundaries), ", "))
	fmt.Fprintf(w, "\nTests reaching the change (%d)\n", len(r.tests))
	for _, t := range r.tests {
		fmt.Fprintf(w, "  %s\n", t.name)
	}

	fmt.Fprintf(w, "\nUnresolved in this module (%d): calls whose targets static analysis cannot know\n", len(g.unresolved))
	for _, u := range g.unresolved {
		fmt.Fprintf(w, "  %s\n", strings.TrimPrefix(u, dir+string(filepath.Separator)))
	}
}

func names(nodes []*node) []string {
	s := make([]string, len(nodes))
	for i, n := range nodes {
		s[i] = n.name
	}
	return s
}
