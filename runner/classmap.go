package runner

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
)

// ClassMapName is the generated class map, relative to Options.RootFS.
const ClassMapName = "ext/autoload.json"

// ClassMap holds the generated map and the roots it searches on a miss.
type ClassMap struct {
	classes map[string]string
	roots   []string

	once  sync.Once
	index map[string]string
}

// ClassMapDoc is the shape phpscript install writes to ClassMapName.
type ClassMapDoc struct {
	Roots   []string          `json:"roots"`
	Classes map[string]string `json:"classes"`
}

// LoadClassMap reads the generated map, and answers nil for a tree holding no map.
func LoadClassMap(fsys fs.FS, name string) (*ClassMap, error) {
	if fsys == nil {
		return nil, nil
	}
	data, err := fs.ReadFile(fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var doc ClassMapDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("class map %s: %w", name, err)
	}
	return &ClassMap{classes: doc.Classes, roots: doc.Roots}, nil
}

// classAutoload includes the file declaring class, and answers nil when neither the map nor the roots hold it.
func (rt *Runtime) classAutoload(class string, scope *Scope) error {
	cm := rt.classMap
	if cm == nil {
		return nil
	}
	name := strings.ToLower(strings.TrimPrefix(class, "\\"))
	file, ok := cm.classes[name]
	if !ok {
		file, ok = cm.discover(rt, name)
	}
	if !ok || file == "" {
		return nil
	}
	_, err := rt.includeFile("/"+file, true, scope)
	return err
}

// discover answers the file declaring name under the map's roots, indexing them on the first miss.
func (cm *ClassMap) discover(rt *Runtime, name string) (string, bool) {
	cm.once.Do(func() { cm.index = buildClassIndex(rt, cm) })
	file, ok := cm.index[name]
	return file, ok
}

// reset drops the index a tree edit made stale.
func (cm *ClassMap) reset() {
	if cm == nil {
		return
	}
	cm.once = sync.Once{}
	cm.index = nil
}

// buildClassIndex reads declarations from the parsed cache and from the map's roots.
func buildClassIndex(rt *Runtime, cm *ClassMap) map[string]string {
	index := make(map[string]string)
	programs, _ := rt.includeCache.snapshot()
	for file, program := range programs {
		for _, name := range programClasses(program) {
			key := strings.ToLower(name)
			if _, ok := index[key]; !ok {
				index[key] = file
			}
		}
	}
	if rt.opts.RootFS == nil {
		return index
	}
	for _, root := range cm.roots {
		root = strings.Trim(path.Clean(root), "/")
		if root == "" || root == "." {
			continue
		}
		generated := root + "/autoload.php"
		_ = fs.WalkDir(rt.opts.RootFS, root, func(file string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || path.Ext(file) != ".php" || file == generated {
				return nil
			}
			program, ok := rt.includeCache.Get(file)
			if !ok {
				program = parseClassFile(rt, file)
				if program == nil {
					return nil
				}
				rt.includeCache.Set(file, program)
			}
			for _, name := range programClasses(program) {
				key := strings.ToLower(name)
				if _, ok := index[key]; !ok {
					index[key] = file
				}
			}
			return nil
		})
	}
	return index
}

// parseClassFile parses one root file, and answers nil when it does not parse.
func parseClassFile(rt *Runtime, file string) *model.Program {
	src, err := fs.ReadFile(rt.opts.RootFS, file)
	if err != nil {
		return nil
	}
	program, err := parser.ParseFileOptions(rootPath(file), string(src), parser.Options{GoRuntime: rt.opts.GoRuntime(), GoSyntax: rt.opts.GoSyntax()})
	if err != nil {
		return nil
	}
	return program
}

// programClasses answers the fully-qualified class and interface names a program declares.
func programClasses(program *model.Program) []string {
	var names []string
	collectClasses(program.Stmts, &names)
	return names
}

func collectClasses(stmts []model.Stmt, out *[]string) {
	for _, stmt := range stmts {
		switch node := stmt.(type) {
		case *model.ClassDecl:
			*out = append(*out, node.Name)
		case *model.InterfaceDecl:
			*out = append(*out, node.Name)
		case *model.If:
			collectClasses(node.Then, out)
			collectClasses(node.Else, out)
		case *model.For:
			collectClasses(node.Body, out)
		case *model.DoWhile:
			collectClasses(node.Body, out)
		case *model.Foreach:
			collectClasses(node.Body, out)
		case *model.Try:
			collectClasses(node.Body, out)
			for _, catcher := range node.Catches {
				collectClasses(catcher.Body, out)
			}
			collectClasses(node.Finally, out)
		case *model.Switch:
			for _, node := range node.Cases {
				collectClasses(node.Body, out)
			}
			collectClasses(node.Default, out)
		case *model.FuncDecl:
			collectClasses(node.Body, out)
		}
	}
}
