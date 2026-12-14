package archlint

import (
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

const modulePrefix = "github.com/synuns/flint/"

func ExtractImports(src []byte) ([]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "src.go", src, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(f.Imports))
	for _, spec := range f.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func underDir(p, dir string) bool {
	return p == dir || strings.HasPrefix(p, dir+"/")
}

func cleanRel(p string) string {
	p = strings.TrimPrefix(p, "./")
	return strings.TrimSuffix(p, "/")
}

func Check(rules []Rule, path string, imports []string) []Violation {
	file := cleanRel(path)
	var matched *Rule
	matchedDir := ""
	for i := range rules {
		dir := cleanRel(rules[i].Dir)
		if underDir(file, dir) && len(dir) > len(matchedDir) {
			matched = &rules[i]
			matchedDir = dir
		}
	}
	var out []Violation
	for _, imp := range imports {
		if !strings.HasPrefix(imp, modulePrefix) {
			continue
		}
		rel := cleanRel(strings.TrimPrefix(imp, modulePrefix))
		if matched != nil {
			if underDir(rel, matchedDir) {
				continue
			}
			allowed := false
			for _, a := range matched.Allow {
				if underDir(rel, cleanRel(a)) {
					allowed = true
					break
				}
			}
			if allowed {
				continue
			}
		}
		out = append(out, Violation{Path: path, Import: imp})
	}
	return out
}
