package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

//go:embed web
var webAssets embed.FS

const defaultServeAddr = "127.0.0.1:7777"

type graphResponse struct {
	Base            string        `json:"base"`
	Stats           string        `json:"stats"`
	MaxDepth        int           `json:"maxDepth"`
	TransitiveCount int           `json:"transitiveCount"`
	EntryCount      int           `json:"entryCount"`
	Functions       []apiFunction `json:"functions"`
	Edges           []apiEdge     `json:"edges"`
	TestCode        []apiTestCode `json:"testCode"`
	Unresolved      []string      `json:"unresolved"`
	OtherUnresolved []string      `json:"otherUnresolved"`
}

type apiFunction struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Package     string `json:"pkg,omitempty"`
	File        string `json:"file,omitempty"`
	Line        int    `json:"line,omitempty"`
	EndLine     int    `json:"endLine,omitempty"`
	Depth       int    `json:"depth"`
	Touched     bool   `json:"touched,omitempty"`
	EntryPoint  bool   `json:"entryPoint,omitempty"`
	Unreachable bool   `json:"unreachable,omitempty"`
	Boundary    bool   `json:"boundary,omitempty"`
	Generated   bool   `json:"generated,omitempty"`
}

type apiEdge struct {
	Caller string `json:"caller"`
	Callee string `json:"callee"`
	Kind   string `json:"kind"`
}

type apiTestCode struct {
	Name string `json:"name"`
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
}

type openRequest struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

type openResponse struct {
	Opened bool   `json:"opened"`
	Target string `json:"target"`
}

type sourceResponse struct {
	File  string   `json:"file"`
	Start int      `json:"start"`
	Lines []string `json:"lines"`
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", defaultServeAddr, "address to listen on")
	nvimSocket := fs.String("nvim", os.Getenv("NVIM"), "neovim server socket path")
	editorFlag := fs.String("editor", "", "editor command (defaults to $ATLAS_EDITOR, $VISUAL, or $EDITOR)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("usage: atlas serve [--addr %s] [--editor cmd] [--nvim socket] [base]", defaultServeAddr)
	}
	baseArg := ""
	if fs.NArg() == 1 {
		baseArg = fs.Arg(0)
	}

	dir, base, g, r, err := loadDiff(baseArg)
	if err != nil {
		return err
	}

	editorDesc, opener := resolveEditor(*nvimSocket, *editorFlag)

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", *addr, err)
	}
	fmt.Printf("atlas serve listening on http://%s\n", ln.Addr())
	fmt.Printf("editor: %s\n", editorDesc)
	return http.Serve(ln, newServeHandler(dir, base, g, r, opener))
}

func newServeHandler(dir, base string, g *graph, r blast, open func(file string, line int) error) http.Handler {
	diffPayload, err := json.Marshal(buildGraphResponse(dir, base, g, r, false))
	if err != nil {
		panic(fmt.Sprintf("marshal diff graph response: %v", err))
	}
	allPayload, err := json.Marshal(buildGraphResponse(dir, base, g, r, true))
	if err != nil {
		panic(fmt.Sprintf("marshal full graph response: %v", err))
	}
	sub, err := fs.Sub(webAssets, "web")
	if err != nil {
		panic(fmt.Sprintf("embedded web assets: %v", err))
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/graph", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		payload := diffPayload
		if req.URL.Query().Get("scope") == "all" {
			payload = allPayload
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(payload); err != nil {
			fmt.Fprintf(os.Stderr, "atlas serve: write /api/graph: %v\n", err)
		}
	})
	mux.HandleFunc("/api/source", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		q := req.URL.Query()
		file := q.Get("file")
		start, err := strconv.Atoi(q.Get("start"))
		if err != nil || start < 1 {
			http.Error(w, "start must be >= 1", http.StatusBadRequest)
			return
		}
		end := start + 40
		if endParam := q.Get("end"); endParam != "" {
			parsedEnd, err := strconv.Atoi(endParam)
			if err != nil || parsedEnd < start {
				http.Error(w, "end must be >= start", http.StatusBadRequest)
				return
			}
			end = parsedEnd
		}
		abs, rel, status, msg := resolveModuleFile(dir, file)
		if status != 0 {
			http.Error(w, msg, status)
			return
		}
		raw, err := os.ReadFile(abs)
		if err != nil {
			http.Error(w, fmt.Sprintf("read %s: %v", rel, err), http.StatusInternalServerError)
			return
		}
		allLines := strings.Split(string(raw), "\n")
		if start > len(allLines) {
			http.Error(w, "start past end of file", http.StatusBadRequest)
			return
		}
		if end > len(allLines) {
			end = len(allLines)
		}
		data, err := json.Marshal(sourceResponse{
			File:  rel,
			Start: start,
			Lines: allLines[start-1 : end],
		})
		if err != nil {
			http.Error(w, fmt.Sprintf("encode source response: %v", err), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(data); err != nil {
			fmt.Fprintf(os.Stderr, "atlas serve: write /api/source: %v\n", err)
		}
	})
	mux.HandleFunc("/api/open", func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body openRequest
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if body.Line < 1 {
			http.Error(w, "line must be >= 1", http.StatusBadRequest)
			return
		}
		abs, rel, status, msg := resolveModuleFile(dir, body.File)
		if status != 0 {
			http.Error(w, msg, status)
			return
		}

		target := fmt.Sprintf("%s:%d", rel, body.Line)
		resp := openResponse{Target: target}
		if open != nil {
			if err := open(abs, body.Line); err != nil {
				http.Error(w, fmt.Sprintf("open in editor: %v", err), http.StatusBadGateway)
				return
			}
			resp.Opened = true
		}
		data, err := json.Marshal(resp)
		if err != nil {
			http.Error(w, fmt.Sprintf("encode open response: %v", err), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(data); err != nil {
			fmt.Fprintf(os.Stderr, "atlas serve: write /api/open: %v\n", err)
		}
	})
	return mux
}

func resolveModuleFile(dir, file string) (abs, rel string, errStatus int, errMsg string) {
	if file == "" || filepath.IsAbs(file) {
		return "", "", http.StatusBadRequest, "file must be a relative path"
	}
	abs = filepath.Clean(filepath.Join(dir, file))
	rel, err := filepath.Rel(dir, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", http.StatusBadRequest, "file outside module directory"
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", "", http.StatusInternalServerError, fmt.Sprintf("resolve module dir: %v", err)
	}
	realAbs, err := filepath.EvalSymlinks(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", http.StatusNotFound, "file not found"
		}
		return "", "", http.StatusInternalServerError, fmt.Sprintf("stat %s: %v", rel, err)
	}
	realRel, err := filepath.Rel(realDir, realAbs)
	if err != nil || realRel == ".." || strings.HasPrefix(realRel, ".."+string(filepath.Separator)) {
		return "", "", http.StatusBadRequest, "file outside module directory"
	}
	return realAbs, realRel, 0, ""
}

func buildGraphResponse(dir, base string, g *graph, r blast, includeAll bool) graphResponse {
	relPath := func(file string) string {
		if file == "" {
			return ""
		}
		if p, err := filepath.Rel(dir, file); err == nil {
			return p
		}
		return file
	}
	trimPrefix := func(s string) string {
		return strings.TrimPrefix(s, dir+string(filepath.Separator))
	}

	touchedSet := map[*function]bool{}
	for _, fn := range r.touched {
		touchedSet[fn] = true
	}
	entrySet := map[*function]bool{}
	for _, fn := range r.entries {
		entrySet[fn] = true
	}
	unreachableSet := map[*function]bool{}
	for _, fn := range r.unreachable {
		unreachableSet[fn] = true
	}

	resp := graphResponse{
		Base:            base,
		Stats:           g.stats,
		TransitiveCount: len(r.reached),
		EntryCount:      len(r.entries),
		Functions:       []apiFunction{},
		Edges:           []apiEdge{},
		TestCode:        []apiTestCode{},
		Unresolved:      make([]string, 0, len(r.unresolved)),
		OtherUnresolved: make([]string, 0, len(r.otherUnresolved)),
	}

	added := map[*function]bool{}
	addFn := func(fn *function) {
		if fn.test || added[fn] {
			return
		}
		added[fn] = true
		depth := 0
		if !includeAll {
			depth = r.depths[fn]
			if depth > resp.MaxDepth {
				resp.MaxDepth = depth
			}
		}
		label := fn.name
		if fn.pkg != "" {
			label = strings.TrimPrefix(fn.name, fn.pkg+".")
		}
		resp.Functions = append(resp.Functions, apiFunction{
			ID:          fn.name,
			Label:       label,
			Package:     fn.pkg,
			File:        relPath(fn.file),
			Line:        fn.start,
			EndLine:     fn.end,
			Depth:       depth,
			Touched:     touchedSet[fn],
			EntryPoint:  entrySet[fn],
			Unreachable: unreachableSet[fn],
			Boundary:    fn.boundary,
			Generated:   fn.generated,
		})
	}

	if includeAll {
		for _, fn := range g.functions {
			if fn.test {
				continue
			}
			prod, _ := g.callersOf(fn)
			calledInProd := false
			calledByBoundary := false
			for _, caller := range prod {
				calledInProd = calledInProd || !caller.boundary
				calledByBoundary = calledByBoundary || caller.boundary
			}
			if !calledInProd {
				if fn.entryCandidate || calledByBoundary {
					entrySet[fn] = true
				} else {
					unreachableSet[fn] = true
				}
			}
		}
		for _, fn := range g.functions {
			if fn.test {
				continue
			}
			addFn(fn)
			prod, _ := g.callersOf(fn)
			for _, caller := range prod {
				addFn(caller)
				resp.Edges = append(resp.Edges, apiEdge{
					Caller: caller.name,
					Callee: fn.name,
					Kind:   g.callers[fn][caller].String(),
				})
			}
		}
		sort.Slice(resp.Edges, func(i, j int) bool {
			if resp.Edges[i].Caller != resp.Edges[j].Caller {
				return resp.Edges[i].Caller < resp.Edges[j].Caller
			}
			return resp.Edges[i].Callee < resp.Edges[j].Callee
		})
	} else {
		for _, list := range [][]*function{r.touched, r.reached, r.boundaries} {
			for _, fn := range list {
				addFn(fn)
			}
		}
		for _, e := range r.edges {
			resp.Edges = append(resp.Edges, apiEdge{
				Caller: e.caller.name,
				Callee: e.callee.name,
				Kind:   e.kind.String(),
			})
		}
	}
	sort.Slice(resp.Functions, func(i, j int) bool { return resp.Functions[i].ID < resp.Functions[j].ID })

	testAdded := map[*function]bool{}
	addTest := func(fn *function) {
		if !fn.test || testAdded[fn] {
			return
		}
		testAdded[fn] = true
		resp.TestCode = append(resp.TestCode, apiTestCode{
			Name: fn.name,
			File: relPath(fn.file),
			Line: fn.start,
		})
	}
	if includeAll {
		for _, fn := range g.functions {
			addTest(fn)
		}
		for _, u := range g.unresolved {
			resp.Unresolved = append(resp.Unresolved, trimPrefix(u.desc))
		}
	} else {
		for _, list := range [][]*function{r.touched, r.testCode} {
			for _, fn := range list {
				addTest(fn)
			}
		}
		for _, u := range r.unresolved {
			resp.Unresolved = append(resp.Unresolved, trimPrefix(u))
		}
		for _, u := range r.otherUnresolved {
			resp.OtherUnresolved = append(resp.OtherUnresolved, trimPrefix(u))
		}
	}
	sort.Slice(resp.TestCode, func(i, j int) bool { return resp.TestCode[i].Name < resp.TestCode[j].Name })
	return resp
}

func resolveEditor(nvimSocket, editorFlag string) (string, func(file string, line int) error) {
	if nvimSocket != "" {
		return "nvim (" + nvimSocket + ")", openInNvim(nvimSocket)
	}
	editor := editorFlag
	for _, env := range []string{"ATLAS_EDITOR", "VISUAL", "EDITOR"} {
		if editor == "" {
			editor = os.Getenv(env)
		}
	}
	editor = strings.TrimSpace(editor)
	if editor == "" {
		return "none (set --editor, $EDITOR, or --nvim; clicks will copy file:line)", nil
	}
	base := filepath.Base(strings.Fields(editor)[0])
	if base == "nvim" && !strings.Contains(editor, "{file}") {
		if sock := findRunningNvimSocket(); sock != "" {
			return "nvim (" + sock + ")", openInNvim(sock)
		}
		return "nvim (no running socket found; pass --nvim or --editor template; clicks will copy file:line)", nil
	}
	if isTerminalEditor(base) && !strings.Contains(editor, "{file}") {
		return fmt.Sprintf("%s (terminal editor needs --editor template e.g. 'kitty %s +{line} {file}'; clicks will copy file:line)", base, base), nil
	}
	return editor, openInEditor(editor)
}

func isTerminalEditor(name string) bool {
	switch name {
	case "vim", "vi", "nano", "hx", "helix", "emacs", "micro":
		return true
	}
	return false
}

func findRunningNvimSocket() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		return ""
	}
	matches, err := filepath.Glob(filepath.Join(dir, "nvim.*.0"))
	if err != nil || len(matches) == 0 {
		return ""
	}
	// Pick the most recently created socket if multiple nvim instances exist.
	sort.Slice(matches, func(i, j int) bool {
		fi, errI := os.Stat(matches[i])
		fj, errJ := os.Stat(matches[j])
		if errI != nil || errJ != nil {
			return matches[i] > matches[j]
		}
		return fi.ModTime().After(fj.ModTime())
	})
	return matches[0]
}

func buildEditorArgs(editor, file string, line int) (string, []string) {
	fields := strings.Fields(editor)
	if strings.Contains(editor, "{file}") || strings.Contains(editor, "{line}") {
		lineStr := strconv.Itoa(line)
		args := make([]string, len(fields)-1)
		for i, f := range fields[1:] {
			f = strings.ReplaceAll(f, "{file}", file)
			f = strings.ReplaceAll(f, "{line}", lineStr)
			args[i] = f
		}
		return fields[0], args
	}
	target := fmt.Sprintf("%s:%d", file, line)
	switch filepath.Base(fields[0]) {
	case "code", "code-insiders", "codium", "cursor", "windsurf", "antigravity", "agy":
		return fields[0], append(fields[1:], "--goto", target)
	default:
		return fields[0], append(fields[1:], target)
	}
}

func openInEditor(editor string) func(file string, line int) error {
	return func(file string, line int) error {
		bin, args := buildEditorArgs(editor, file, line)
		cmd := exec.Command(bin, args...)
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("%s: %w", bin, err)
		}
		go func() { _ = cmd.Wait() }()
		return nil
	}
}

func openInNvim(socket string) func(file string, line int) error {
	return func(file string, line int) error {
		openCmd := exec.Command("nvim", "--server", socket, "--remote", file)
		if out, err := openCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("nvim --server %s --remote: %w: %s", socket, err, strings.TrimSpace(string(out)))
		}
		jumpCmd := exec.Command("nvim", "--server", socket, "--remote-send", fmt.Sprintf("<C-\\><C-n>:%d<CR>zz", line))
		if out, err := jumpCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("nvim --server %s --remote-send: %w: %s", socket, err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}
