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

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", defaultServeAddr, "address to listen on")
	nvimSocket := fs.String("nvim", os.Getenv("NVIM"), "neovim server socket path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("usage: atlas serve [--addr %s] [--nvim socket] [base]", defaultServeAddr)
	}
	baseArg := ""
	if fs.NArg() == 1 {
		baseArg = fs.Arg(0)
	}

	dir, base, g, r, err := loadDiff(baseArg)
	if err != nil {
		return err
	}

	var opener func(string, int) error
	if *nvimSocket != "" {
		opener = openInNvim(*nvimSocket)
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", *addr, err)
	}
	fmt.Printf("atlas serve listening on http://%s\n", ln.Addr())
	return http.Serve(ln, newServeHandler(dir, base, g, r, opener))
}

func newServeHandler(dir, base string, g *graph, r blast, open func(file string, line int) error) http.Handler {
	payload, err := json.Marshal(buildGraphResponse(dir, base, g, r))
	if err != nil {
		panic(fmt.Sprintf("marshal graph response: %v", err))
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
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(payload); err != nil {
			fmt.Fprintf(os.Stderr, "atlas serve: write /api/graph: %v\n", err)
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
		if body.File == "" || body.Line < 1 || filepath.IsAbs(body.File) {
			http.Error(w, "file must be a relative path and line must be >= 1", http.StatusBadRequest)
			return
		}
		abs := filepath.Clean(filepath.Join(dir, body.File))
		rel, err := filepath.Rel(dir, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			http.Error(w, "file outside module directory", http.StatusBadRequest)
			return
		}
		if _, err := os.Stat(abs); err != nil {
			if os.IsNotExist(err) {
				http.Error(w, "file not found", http.StatusNotFound)
				return
			}
			http.Error(w, fmt.Sprintf("stat %s: %v", rel, err), http.StatusInternalServerError)
			return
		}

		target := fmt.Sprintf("%s:%d", rel, body.Line)
		resp := openResponse{Target: target}
		if open != nil {
			if err := open(abs, body.Line); err != nil {
				http.Error(w, fmt.Sprintf("open in nvim: %v", err), http.StatusBadGateway)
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

func buildGraphResponse(dir, base string, g *graph, r blast) graphResponse {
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
		depth := r.depths[fn]
		if depth > resp.MaxDepth {
			resp.MaxDepth = depth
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
			Depth:       depth,
			Touched:     touchedSet[fn],
			EntryPoint:  entrySet[fn],
			Unreachable: unreachableSet[fn],
			Boundary:    fn.boundary,
			Generated:   fn.generated,
		})
	}

	for _, list := range [][]*function{r.touched, r.reached, r.boundaries} {
		for _, fn := range list {
			addFn(fn)
		}
	}
	sort.Slice(resp.Functions, func(i, j int) bool { return resp.Functions[i].ID < resp.Functions[j].ID })

	for _, e := range r.edges {
		resp.Edges = append(resp.Edges, apiEdge{
			Caller: e.caller.name,
			Callee: e.callee.name,
			Kind:   e.kind.String(),
		})
	}

	testAdded := map[*function]bool{}
	for _, list := range [][]*function{r.touched, r.testCode} {
		for _, fn := range list {
			if !fn.test || testAdded[fn] {
				continue
			}
			testAdded[fn] = true
			resp.TestCode = append(resp.TestCode, apiTestCode{
				Name: fn.name,
				File: relPath(fn.file),
				Line: fn.start,
			})
		}
	}
	sort.Slice(resp.TestCode, func(i, j int) bool { return resp.TestCode[i].Name < resp.TestCode[j].Name })

	for _, u := range r.unresolved {
		resp.Unresolved = append(resp.Unresolved, trimPrefix(u))
	}
	for _, u := range r.otherUnresolved {
		resp.OtherUnresolved = append(resp.OtherUnresolved, trimPrefix(u))
	}
	return resp
}

func openInNvim(socket string) func(file string, line int) error {
	return func(file string, line int) error {
		cmd := exec.Command("nvim", "--server", socket, "--remote", fmt.Sprintf("+%d", line), file)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("nvim --server %s: %w: %s", socket, err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}
