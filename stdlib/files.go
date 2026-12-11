package stdlib

import (
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/ps"
)

// RegisterFS reroots the filesystem bindings at dir, which no path climbs out of.
func RegisterFS(rt *runner.Runtime, dir string) {
	for _, fs := range fsRoots {
		if fs.exec && rt.Profile()&Exec == 0 {
			continue
		}
		if selected(rt, fs.area) {
			fs.register(rt, dir)
		}
	}
}

// fsRoots pairs each rerooted area with its register function, exec areas with Exec.
var fsRoots = []struct {
	area     string
	exec     bool
	register func(*runner.Runtime, string)
}{
	{`Runtime\PS\Files`, false, ps.RegisterFilesRoot},
	{`Runtime\PS\GD`, false, ps.RegisterGDRoot},
	{`Runtime\PS\Auth`, false, ps.RegisterAuthRoot},
	{`Runtime\PS\Session`, false, ps.RegisterSessionRoot},
	{`Runtime\PS\Exec`, true, ps.RegisterPExecRoot},
}

func selected(rt *runner.Runtime, area string) bool {
	return len(runner.SelectAreas([]runner.Area{{Name: area}}, rt.Areas())) == 1
}
