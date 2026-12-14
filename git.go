package main

import (
	"bufio"
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type lineRange struct{ start, end int }

// changedLines maps each file (absolute path) that differs between base and
// the working tree, untracked files included, to its changed line ranges in
// the working-tree version.
func changedLines(root, base string) (map[string][]lineRange, error) {
	diff, err := git(root, "diff", "-U0", "--no-color", "--no-ext-diff", base)
	if err != nil {
		return nil, err
	}
	changed, err := parseDiff(root, diff)
	if err != nil {
		return nil, err
	}
	untracked, err := git(root, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	for _, file := range strings.Split(untracked, "\n") {
		if file == "" {
			continue
		}
		changed[filepath.Join(root, file)] = []lineRange{{1, math.MaxInt}}
	}
	return changed, nil
}

// parseDiff reads `git diff -U0` output. A pure deletion has no lines on the
// new side, so it marks the lines on both sides of the gap: the function the
// deletion happened in spans at least one of them.
func parseDiff(root, diff string) (map[string][]lineRange, error) {
	changed := map[string][]lineRange{}
	var file string
	scanner := bufio.NewScanner(strings.NewReader(diff))
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "+++ "):
			file = ""
			if path, ok := strings.CutPrefix(line, "+++ b/"); ok {
				file = filepath.Join(root, path)
			}
		case strings.HasPrefix(line, "@@ ") && file != "":
			// @@ -old[,count] +new[,count] @@
			fields := strings.Fields(line)
			start, count, err := parseHunkSide(strings.TrimPrefix(fields[2], "+"))
			if err != nil {
				return nil, fmt.Errorf("parse hunk %q: %w", line, err)
			}
			r := lineRange{start, start + count - 1}
			if count == 0 {
				r = lineRange{start, start + 1}
			}
			changed[file] = append(changed[file], r)
		}
	}
	return changed, scanner.Err()
}

func parseHunkSide(side string) (start, count int, err error) {
	startText, countText, hasCount := strings.Cut(side, ",")
	if start, err = strconv.Atoi(startText); err != nil {
		return 0, 0, err
	}
	if !hasCount {
		return start, 1, nil
	}
	count, err = strconv.Atoi(countText)
	return start, count, err
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}
