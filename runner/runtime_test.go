package runner_test

import (
	"io"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/flatstack"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
	rt "github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/runner/coverage"
	"github.com/titpetric/phpscript/stdlib"
)

func TestResetSessionKeepsIncludeCache(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{"main.php": {Data: []byte(`<?php echo "one";`)}}
	var out strings.Builder
	r := mustNew(t, &out, rt.Options{RootFS: fsys, Precompile: true})

	first, err := r.LoadFile("main.php")
	if err != nil {
		t.Fatal(err)
	}
	r.ResetSession(io.Discard, nil)
	second, err := r.LoadFile("main.php")
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("ResetSession re-parsed an entrypoint the include cache held")
	}
}

func TestRuntime_RebindRoot(t *testing.T) {
	t.Parallel()
	first := fstest.MapFS{"main.php": {Data: []byte(`<?php echo "one";`)}}
	second := fstest.MapFS{"main.php": {Data: []byte(`<?php echo "two";`)}}
	var out strings.Builder
	r := mustNew(t, &out, rt.Options{RootFS: first, Precompile: true})

	firstProg, err := r.LoadFile("main.php")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.RebindRoot(second, rt.NewIncludeCache()); err != nil {
		t.Fatal(err)
	}
	secondProg, err := r.LoadFile("main.php")
	if err != nil {
		t.Fatal(err)
	}
	if firstProg == secondProg {
		t.Fatal("RebindRoot served the old root's program")
	}

	var run strings.Builder
	r.ResetSession(&run, nil)
	if err := r.Run(secondProg); err != nil {
		t.Fatal(err)
	}
	if run.String() != "two" {
		t.Fatalf("output = %q, want the new root's program", run.String())
	}
}

func coverageBlock(t *testing.T, blocks []coverage.Block, file string, line int) coverage.Block {
	t.Helper()
	for _, b := range blocks {
		if b.File == file && b.StartLine == line {
			return b
		}
	}
	t.Fatalf("no block for %s:%d in %+v", file, line, blocks)
	return coverage.Block{}
}

func TestCoverageCounts(t *testing.T) {
	t.Parallel()
	src := `<?php
$total = 0;
for ($i = 0; $i < 3; $i++) {
	$total = $total + $i;
}
if ($total > 100) {
	echo "big";
}
echo $total;
`
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatal(err)
	}

	var out strings.Builder
	r := mustNew(t, &out, rt.Options{})
	r.UpdateFilename("main.php")
	cov := coverage.New()
	r.SetCoverage(cov)
	if err := r.Run(prog); err != nil {
		t.Fatal(err)
	}
	if out.String() != "3" {
		t.Fatalf("output = %q", out.String())
	}

	blocks := cov.Blocks()
	if got := coverageBlock(t, blocks, "main.php", 2).Count; got != 1 {
		t.Errorf("assignment count = %d, want 1", got)
	}
	if got := coverageBlock(t, blocks, "main.php", 3); got.Count != 1 || got.EndLine != 3 {
		t.Errorf("for header = %+v, want count 1 clamped to its own line", got)
	}
	if got := coverageBlock(t, blocks, "main.php", 4).Count; got != 3 {
		t.Errorf("loop body count = %d, want 3", got)
	}
	if got := coverageBlock(t, blocks, "main.php", 7).Count; got != 0 {
		t.Errorf("untaken branch count = %d, want 0", got)
	}
}

func TestCoverageIncludedFiles(t *testing.T) {
	t.Parallel()
	root := fstest.MapFS{
		"lib.php": &fstest.MapFile{Data: []byte(`<?php
function used()
{
	return "used";
}

function unused()
{
	return "unused";
}
`)},
	}
	prog, err := parser.Parse(`<?php
include "lib.php";
echo used();
`)
	if err != nil {
		t.Fatal(err)
	}

	var out strings.Builder
	r := mustNew(t, &out, rt.Options{RootFS: root})
	r.UpdateFilename("main.php")
	cov := coverage.New()
	r.SetCoverage(cov)
	if err := r.Run(prog); err != nil {
		t.Fatal(err)
	}
	if out.String() != "used" {
		t.Fatalf("output = %q", out.String())
	}

	blocks := cov.Blocks()
	if got := coverageBlock(t, blocks, "lib.php", 4).Count; got != 1 {
		t.Errorf("used() body count = %d, want 1", got)
	}
	if got := coverageBlock(t, blocks, "lib.php", 9).Count; got != 0 {
		t.Errorf("unused() body count = %d, want 0", got)
	}
	for _, b := range blocks {
		if b.File == "lib.php" && b.StartLine == 2 {
			t.Errorf("function declaration registered as a block: %+v", b)
		}
	}
}

func TestCoverageFlatstack(t *testing.T) {
	t.Parallel()
	prog, err := parser.Parse(`<?php
echo "covered";
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := flatstack.Supports(prog); err != nil {
		t.Fatalf("program does not compile: %v", err)
	}

	var out strings.Builder
	r := mustFlatNew(t, &out, rt.Options{})
	r.UpdateFilename("main.php")
	cov := coverage.New()
	r.SetCoverage(cov)
	if err := r.Run(prog); err != nil {
		t.Fatal(err)
	}
	if out.String() != "covered" {
		t.Fatalf("output = %q", out.String())
	}
	if got := coverageBlock(t, cov.Blocks(), "main.php", 2).Count; got != 1 {
		t.Errorf("echo count = %d, want 1", got)
	}
}

func TestCoverageFlatstackShutdown(t *testing.T) {
	t.Parallel()
	prog, err := parser.Parse(`<?php
register_shutdown_function(function () {
	echo "bye";
});
echo "body";
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := flatstack.Supports(prog); err != nil {
		t.Fatalf("program does not compile: %v", err)
	}

	var out strings.Builder
	r := mustFlatNew(t, &out, rt.Options{})
	stdlib.Register(r)
	r.UpdateFilename("main.php")
	cov := coverage.New()
	r.SetCoverage(cov)
	if err := r.Run(prog); err != nil {
		t.Fatal(err)
	}
	if out.String() != "bodybye" {
		t.Fatalf("output = %q", out.String())
	}
	if got := coverageBlock(t, cov.Blocks(), "main.php", 3).Count; got != 1 {
		t.Errorf("shutdown echo count = %d, want 1", got)
	}
}

type stubDatabase struct{ model.DatabaseProvider }

type stubMail struct{ model.MailProvider }

func TestRuntimeAnswersForItsOptions(t *testing.T) {
	t.Parallel()
	bare := mustNew(t, io.Discard, rt.Options{})
	if got := bare.SAPI(); got != "" {
		t.Errorf("SAPI() = %q on a runtime that named none, want empty", got)
	}
	if got := bare.FS(); got != nil {
		t.Errorf("FS() = %v with no source root, want nil", got)
	}
	if got := bare.Database(); got != nil {
		t.Errorf("Database() = %v with none configured, want nil", got)
	}
	if got := bare.Mail(); got != nil {
		t.Errorf("Mail() = %v with none configured, want nil", got)
	}
	if got := bare.MemoryLimit(); got != 0 {
		t.Errorf("MemoryLimit() = %s with none configured, want no limit", got)
	}
	if bare.Precompiled() {
		t.Error("Precompiled() is true on a runtime that was not configured to")
	}
	if got := bare.IncludePath(); got != "." {
		t.Errorf("IncludePath() = %q, want the working directory", got)
	}

	root := fstest.MapFS{"app/index.php": &fstest.MapFile{Data: []byte(`<?php`)}}
	stdin := strings.NewReader("piped")
	database, mail := &stubDatabase{}, &stubMail{}
	r := mustNew(t, io.Discard, rt.Options{
		SAPI:          "cgi-phpscript",
		RootFS:        root,
		Stdin:         stdin,
		WorkDir:       "app",
		MemoryLimit:   8 << 20,
		Precompile:    true,
		Database:      database,
		Mail:          mail,
		WritablePaths: []string{"var", "tmp"},
	})

	if got := r.SAPI(); got != "cgi-phpscript" {
		t.Errorf("SAPI() = %q, want the configured one", got)
	}
	if got := r.FS(); got == nil {
		t.Error("FS() = nil with a source root configured")
	}
	if got := r.Stdin(); got != stdin {
		t.Errorf("Stdin() = %v, want the configured reader", got)
	}
	if got := r.Database(); got != model.DatabaseProvider(database) {
		t.Errorf("Database() = %v, want the configured provider", got)
	}
	if got := r.Mail(); got != model.MailProvider(mail) {
		t.Errorf("Mail() = %v, want the configured provider", got)
	}
	if got := r.MemoryLimit().Bytes(); got != 8<<20 {
		t.Errorf("MemoryLimit() = %d, want %d", got, 8<<20)
	}
	if !r.Precompiled() {
		t.Error("Precompiled() is false on a runtime configured to precompile")
	}

	if got := r.WorkDir(); got != "app" {
		t.Errorf("WorkDir() = %q, want the fs path", got)
	}
	if got := r.WorkDirPath(); got != "/app" {
		t.Errorf("WorkDirPath() = %q, want the path a script reads", got)
	}

	paths := r.WritablePaths()
	if len(paths) != 2 {
		t.Fatalf("WritablePaths() = %v, want both", paths)
	}
	paths[0] = "edited"
	if again := r.WritablePaths(); again[0] != "var" {
		t.Errorf("WritablePaths() = %v after the caller edited its copy, want the configured list", again)
	}
}

func TestRuntime_SetWorkDir(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{RootFS: fstest.MapFS{
		"app/lib/helper.php": &fstest.MapFile{Data: []byte(`<?php`)},
		"app/index.php":      &fstest.MapFile{Data: []byte(`<?php`)},
	}})

	if !r.SetWorkDir("app") {
		t.Fatal("SetWorkDir(app) refused a directory the root holds")
	}
	if got := r.WorkDir(); got != "app" {
		t.Errorf("WorkDir() = %q, want app", got)
	}
	if got := r.ResolvePath("index.php"); got != "app/index.php" {
		t.Errorf("ResolvePath(index.php) = %q, want app/index.php", got)
	}

	if !r.SetWorkDir("lib") {
		t.Fatal("SetWorkDir(lib) refused a directory below the current one")
	}
	if got := r.ResolvePath("helper.php"); got != "app/lib/helper.php" {
		t.Errorf("ResolvePath(helper.php) = %q, want app/lib/helper.php", got)
	}

	if !r.SetWorkDir("/app") {
		t.Fatal("SetWorkDir(/app) refused the root-relative spelling")
	}
	if got := r.WorkDirPath(); got != "/app" {
		t.Errorf("WorkDirPath() = %q, want /app", got)
	}

	for _, dir := range []string{"nope", "index.php", "app/index.php"} {
		if r.SetWorkDir(dir) {
			t.Errorf("SetWorkDir(%q) was accepted", dir)
		}
		if got := r.WorkDir(); got != "app" {
			t.Fatalf("SetWorkDir(%q) moved the directory to %q", dir, got)
		}
	}

	if !r.SetWorkDir("../../..") {
		t.Fatal("SetWorkDir refused to climb to the root")
	}
	if got := r.WorkDir(); got != "." {
		t.Errorf("WorkDir() = %q after climbing, want the source root", got)
	}
	if got := r.ResolvePath("app/index.php"); got != "app/index.php" {
		t.Errorf("ResolvePath = %q from the root, want app/index.php", got)
	}
}

func TestRuntime_IncludeFile(t *testing.T) {
	t.Parallel()
	recorder := newTelemetryRecorder(t)
	r := mustNew(t, io.Discard, rt.Options{RootFS: fstest.MapFS{
		"lib/site.php": &fstest.MapFile{Data: []byte(`<?php class Site {} return "loaded";`)},
	}})

	r.Observe(recorder)

	value, err := r.IncludeFile("lib/site.php")
	if err != nil {
		t.Fatalf("IncludeFile: %v", err)
	}
	if value != "loaded" {
		t.Errorf("IncludeFile answered %v, want the file's return value", value)
	}
	if declared, err := r.ClassExists("Site", false); err != nil || !declared {
		t.Error("the class the included file declares is not defined")
	}

	included := r.IncludedFiles()
	if !slices.Contains(included, "/lib/site.php") {
		t.Errorf("IncludedFiles = %v, want the file among them", included)
	}
	included[0] = "edited"
	if again := r.IncludedFiles(); slices.Contains(again, "edited") {
		t.Errorf("IncludedFiles = %v after the caller edited its copy", again)
	}

	r.UpdateIncludedFiles(len(r.IncludedFiles()))
	if len(recorder.included) == 0 {
		t.Fatal("no included-file count reached the observer")
	}
	if got := recorder.included[len(recorder.included)-1]; got != len(r.IncludedFiles()) {
		t.Errorf("the observer was told %d files, want %d", got, len(r.IncludedFiles()))
	}

	if _, err := r.IncludeFile("lib/absent.php"); err == nil {
		t.Error("IncludeFile of a file the root does not hold reported no error")
	}
}

func TestRuntime_Reset(t *testing.T) {
	t.Parallel()
	var first strings.Builder
	r := mustNew(t, &first, rt.Options{
		Precompile: true,
		RootFS: fstest.MapFS{
			"lib.php": &fstest.MapFile{Data: []byte(`<?php class Site {}`)},
		},
	})

	r.SetConst("STDLIB_CONST", int64(1))
	r.FreezeStdlib()
	r.SetConst("LOADED", int64(2))

	program, err := r.LoadFile("lib.php")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(program); err != nil {
		t.Fatal(err)
	}
	if programs, _, _ := r.CompiledTree(); programs == 0 {
		t.Fatal("nothing was cached, so the clear below proves nothing")
	}

	var second strings.Builder
	r.Reset(&second, nil)

	if programs, expressions, _ := r.CompiledTree(); programs != 0 || expressions != 0 {
		t.Errorf("CompiledTree = %d programs, %d expressions after Reset, want both cleared", programs, expressions)
	}
	if declared, err := r.ClassExists("Site", false); err != nil || declared {
		t.Error("a class the previous program declared survived Reset")
	}
	if _, defined := r.Const("LOADED"); defined {
		t.Error("a constant added past the freeze survived Reset")
	}
	if _, defined := r.Const("STDLIB_CONST"); !defined {
		t.Error("a frozen constant was cleared by Reset, so the bindings would be undefined")
	}

	echo, err := r.Load(`<?php echo "second";`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(echo); err != nil {
		t.Fatal(err)
	}
	if got := second.String(); got != "second" {
		t.Errorf("the second program wrote %q to the new writer, want %q", got, "second")
	}
	if strings.Contains(first.String(), "second") {
		t.Error("the second program wrote to the first program's writer")
	}
}

func TestRuntime_Exit(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})

	err := r.Exit(3)
	if err == nil {
		t.Fatal("Exit answered no error, so nothing would unwind")
	}
	exit, ok := rt.IsExit(err)
	if !ok {
		t.Fatalf("rt.IsExit(%v) = false, want the exit recognised", err)
	}
	if exit.Code != 3 {
		t.Errorf("exit code = %d, want 3", exit.Code)
	}
	if got, want := err.Error(), "exit(3)"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}

	if exit, ok := rt.IsExit(r.Exit(0)); !ok || exit.Code != 0 {
		t.Error("exit(0) is not recognised as an exit")
	}
}
