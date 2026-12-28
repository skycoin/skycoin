// Package main scripts/guard/layers.go c4-coin-tool
package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var layerDescriptor = regexp.MustCompile(`(?m)^// Package .*\bc([0-9])-[a-z]+-[a-z0-9]+\s*$`)

// layerPackage is one package of this module and what it imports from the module.
type layerPackage struct {
	layer   int
	imports map[string]bool
}

// layersCheck fails when a package imports one with a higher c<layer> label. With list it
// prints the tiers instead.
func layersCheck(list bool) error {
	pkgs, err := layersScan()
	if err != nil {
		return err
	}
	if list {
		for tier, dirs := range layersTiers(pkgs) {
			fmt.Printf("t%d: %d packages\n", tier, len(dirs))
			for _, d := range dirs {
				fmt.Println("  " + d)
			}
		}
		return nil
	}
	upward := layersUpward(pkgs)
	for _, u := range upward {
		fmt.Println(u)
	}
	fmt.Printf("layers: %d packages in %d tiers\n", len(pkgs), len(layersTiers(pkgs)))
	if len(upward) > 0 {
		return fmt.Errorf("%d imports go up, see docs/code-descriptors.md", len(upward))
	}
	return nil
}

// layersScan reads the imports for every platform. It includes generated files, which have
// no label of their own.
func layersScan() (map[string]*layerPackage, error) {
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		return nil, err
	}
	module, err := layerModule(string(gomod))
	if err != nil {
		return nil, err
	}
	out, err := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.go").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	pkgs := map[string]*layerPackage{}
	for _, file := range strings.Split(string(out), "\x00") {
		if skipFile(file) {
			continue
		}
		src, err := os.ReadFile(file) //nolint:gosec // paths come from git ls-files
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := layerFileAdd(pkgs, module, file, string(src)); err != nil {
			return nil, err
		}
	}
	return pkgs, nil
}

func layerModule(gomod string) (string, error) {
	for _, l := range strings.Split(gomod, "\n") {
		if name, ok := strings.CutPrefix(strings.TrimSpace(l), "module "); ok {
			return strings.TrimSpace(name), nil
		}
	}
	return "", fmt.Errorf("go.mod names no module")
}

func layerFileAdd(pkgs map[string]*layerPackage, module, file, src string) error {
	f, err := parser.ParseFile(token.NewFileSet(), file, src, parser.ImportsOnly)
	if err != nil {
		return err
	}
	dir := path.Dir(file)
	p := pkgs[dir]
	if p == nil {
		p = &layerPackage{layer: -1, imports: map[string]bool{}}
		pkgs[dir] = p
	}
	if m := layerDescriptor.FindStringSubmatch(src); m != nil {
		p.layer = max(p.layer, int(m[1][0]-'0'))
	}
	for _, spec := range f.Imports {
		name, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return err
		}
		if name == module {
			p.imports["."] = true
		} else if d, ok := strings.CutPrefix(name, module+"/"); ok {
			p.imports[d] = true
		}
	}
	return nil
}

// layersUpward lists each import of a package with a higher label.
func layersUpward(pkgs map[string]*layerPackage) []string {
	var out []string
	for dir, p := range pkgs {
		for i := range p.imports {
			q := pkgs[i]
			if q == nil || p.layer < 0 || q.layer <= p.layer {
				continue
			}
			out = append(out, fmt.Sprintf("%s (c%d) imports %s (c%d)", dir, p.layer, i, q.layer))
		}
	}
	sort.Strings(out)
	return out
}

// layersTiers groups the packages. t0 imports nothing of the module, and any other package
// is one tier above the highest it imports.
func layersTiers(pkgs map[string]*layerPackage) [][]string {
	tier := map[string]int{}
	var visit func(dir string) int
	visit = func(dir string) int {
		if t, ok := tier[dir]; ok {
			return t
		}
		tier[dir] = 0 // two platforms can import each other, which is no cycle in a build
		t := 0
		for i := range pkgs[dir].imports {
			if pkgs[i] != nil {
				t = max(t, visit(i)+1)
			}
		}
		tier[dir] = t
		return t
	}
	var out [][]string
	for dir := range pkgs {
		t := visit(dir)
		for len(out) <= t {
			out = append(out, nil)
		}
		out[t] = append(out[t], dir)
	}
	for _, dirs := range out {
		slices.Sort(dirs)
	}
	return out
}
