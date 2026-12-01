// Package autoload generates ext/autoload.php from the vendored classes.
package autoload

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
)

// Scan maps each lower-cased class name below root to its file, relative to root.
func Scan(root string) (map[string]string, error) {
	return ScanRoots(root, []string{root})
}

// ScanRoots maps each lower-cased class name below each root to its file,
// relative to base. Roots are searched in order; the first declaration of a
// name wins, so a local root can shadow a vendored one.
func ScanRoots(base string, roots []string) (map[string]string, error) {
	classes := map[string]string{}
	for _, root := range roots {
		generated := filepath.Join(root, "autoload.php")
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(entry.Name(), ".php") || path == generated {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(base, path)
			if err != nil {
				return err
			}
			for _, name := range declarations(string(src)) {
				key := strings.ToLower(name)
				if _, ok := classes[key]; ok {
					continue
				}
				classes[key] = filepath.ToSlash(rel)
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return classes, err
		}
	}
	return classes, nil
}

// declarations returns the fully-qualified class and interface names in src.
func declarations(src string) []string {
	program, err := parser.Parse(src)
	if err != nil {
		return tokenDeclarations(src)
	}
	names := make([]string, 0, 4)
	collect(program.Stmts, program.Namespace, &names)
	if len(names) == 0 {
		return tokenDeclarations(src)
	}
	return names
}

func collect(stmts []model.Stmt, namespace string, out *[]string) {
	for _, stmt := range stmts {
		switch node := stmt.(type) {
		case *model.ClassDecl:
			*out = append(*out, node.Name)
		case *model.InterfaceDecl:
			*out = append(*out, node.Name)
		case *model.If:
			collect(node.Then, namespace, out)
			collect(node.Else, namespace, out)
		case *model.For:
			collect(node.Body, namespace, out)
		case *model.DoWhile:
			collect(node.Body, namespace, out)
		case *model.Foreach:
			collect(node.Body, namespace, out)
		case *model.Try:
			collect(node.Body, namespace, out)
			for _, catcher := range node.Catches {
				collect(catcher.Body, namespace, out)
			}
			collect(node.Finally, namespace, out)
		case *model.Switch:
			for _, node := range node.Cases {
				collect(node.Body, namespace, out)
			}
			collect(node.Default, namespace, out)
		case *model.FuncDecl:
			collect(node.Body, namespace, out)
		}
	}
}

func qualify(namespace, name string) string {
	if namespace == "" {
		return name
	}
	return namespace + "\\" + name
}

// tokenDeclarations reads class and interface names from a file the parser refuses.
func tokenDeclarations(src string) []string {
	var names []string
	namespace := ""
	toks := tokens(src)
	for i, tok := range toks {
		switch strings.ToLower(tok.text) {
		case "namespace":
			if name, ok := qualified(toks, i+1); ok {
				namespace = name
			}
		case "class", "interface", "trait", "enum":
			next := skipSpace(toks, i+1)
			if next < len(toks) && isName(toks[next]) {
				names = append(names, qualify(namespace, toks[next].text))
			}
		}
	}
	return names
}
