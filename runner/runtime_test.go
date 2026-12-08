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

// coverageBlock finds the block starting at line in file, keyed by position alone.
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

// TestCoverageCounts covers the interpreter's charge: a loop body once per
// iteration, the loop header once, nothing for an untaken branch.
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

// TestCoverageIncludedFiles covers the zero-count baseline. An included file
// registers every statement. A function body the fixture never calls shows
// up at zero, keyed to the include's filename.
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

// TestCoverageFlatstack covers the bytecode engine's recording: a runtime
// created with NewFlatStack compiles the program with counter hooks and
// records the counts.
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

// TestCoverageFlatstackShutdown covers the counter a flat closure runs after
// the VM returns: shutdown callbacks execute after the program body and the
// runtime records their counts at the end of the run.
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

// stubDatabase and stubMail replace the providers a host configures. Each
// embeds the interface and declares no method. These tests read the value the
// runtime answers with, never call it. Implementing Open would put the
// sql driver in this package's test binary for nothing.
type stubDatabase struct{ model.DatabaseProvider }

type stubMail struct{ model.MailProvider }

// TestRuntimeAnswersForItsOptions covers the accessors a binding reads its
// configuration through. Each answers the host's values and nothing inferred.
// A runtime holding no source root answers nil for the working directory. It
// has no provider and lacks a default, since the binding settles a missing
// provider's fallback.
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

	// The working directory has two spellings: the fs.FS path a binding
	// resolves against, plus the path a script reads out of getcwd().
	if got := r.WorkDir(); got != "app" {
		t.Errorf("WorkDir() = %q, want the fs path", got)
	}
	if got := r.WorkDirPath(); got != "/app" {
		t.Errorf("WorkDirPath() = %q, want the path a script reads", got)
	}

	// WritablePaths answers a copy. A binding that sorts or filters the
	// result does not edit the host's configuration.
	paths := r.WritablePaths()
	if len(paths) != 2 {
		t.Fatalf("WritablePaths() = %v, want both", paths)
	}
	paths[0] = "edited"
	if again := r.WritablePaths(); again[0] != "var" {
		t.Errorf("WritablePaths() = %v after the caller edited its copy, want the configured list", again)
	}
}

// TestRuntime_SetWorkDir covers chdir(): per-runtime state. A script moving it
// moves nothing another request sees, and os.Chdir is never called. A relative
// path resolves against the current directory, an absolute one against the
// source root; neither climbs out. A path naming no directory is the false
// php documents.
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
	// A relative path resolves through the current directory. A script's
	// include and file_get_contents name the same file.
	if got := r.ResolvePath("index.php"); got != "app/index.php" {
		t.Errorf("ResolvePath(index.php) = %q, want app/index.php", got)
	}

	if !r.SetWorkDir("lib") {
		t.Fatal("SetWorkDir(lib) refused a directory below the current one")
	}
	if got := r.ResolvePath("helper.php"); got != "app/lib/helper.php" {
		t.Errorf("ResolvePath(helper.php) = %q, want app/lib/helper.php", got)
	}

	// SetWorkDir reads an absolute path from the source root. A host path
	// never enters.
	if !r.SetWorkDir("/app") {
		t.Fatal("SetWorkDir(/app) refused the root-relative spelling")
	}
	if got := r.WorkDirPath(); got != "/app" {
		t.Errorf("WorkDirPath() = %q, want /app", got)
	}

	// SetWorkDir refuses a path naming no directory and leaves the current one
	// alone, which is the false php documents.
	for _, dir := range []string{"nope", "index.php", "app/index.php"} {
		if r.SetWorkDir(dir) {
			t.Errorf("SetWorkDir(%q) was accepted", dir)
		}
		if got := r.WorkDir(); got != "app" {
			t.Fatalf("SetWorkDir(%q) moved the directory to %q", dir, got)
		}
	}

	// SetWorkDir clamps a climb and refuses none. Its path resolves to the
	// source root. A script that walked up as far as it liked reaches the top
	// of the tree the host gave it, never above.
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

// TestRuntime_IncludeFile covers the include a host performs itself, the call
// composer's autoloader pulls a declaration file in with: the file evaluates
// in a fresh scope the way an `include` statement would, and the runtime
// records it among the files it included and the count a script reads and the
// count it publishes agree.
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

	// The runtime writes the record from the source filesystem's root, the
	// spelling every path a script reads uses.
	included := r.IncludedFiles()
	if !slices.Contains(included, "/lib/site.php") {
		t.Errorf("IncludedFiles = %v, want the file among them", included)
	}
	// The snapshot is a copy; a caller walking it cannot edit the record.
	included[0] = "edited"
	if again := r.IncludedFiles(); slices.Contains(again, "edited") {
		t.Errorf("IncludedFiles = %v after the caller edited its copy", again)
	}

	// UpdateIncludedFiles publishes the count to an observer; a host calls it
	// for the files it included outside the interpreter.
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

// TestRuntime_Reset covers the pool's work between two programs: ResetSession
// plus the caches keyed by AST node, which hold the previous tree alive. A
// runtime handed to the next program must not answer for the previous
// program's classes, constants or parsed files.
func TestRuntime_Reset(t *testing.T) {
	t.Parallel()
	var first strings.Builder
	r := mustNew(t, &first, rt.Options{
		Precompile: true,
		RootFS: fstest.MapFS{
			"lib.php": &fstest.MapFile{Data: []byte(`<?php class Site {}`)},
		},
	})

	// A reset returns to the constants a host froze. The bindings stay
	// defined, and the program's additions do not. No define() is available
	// here: the bindings that register one import this package.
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

	// Output goes to the writer Reset holds and the next program's text
	// does not join the previous one's.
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

// TestRuntime_Exit covers the value `exit` ends a script with. It returns an
// error that unwinds the interpreter, plus an ending that reports no failure.
// A host reads that ending through IsExit without naming the type.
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

	// A zero is the ordinary ending and still an ExitError. A host reading
	// the status does not have to tell the two apar.
	if exit, ok := rt.IsExit(r.Exit(0)); !ok || exit.Code != 0 {
		t.Error("exit(0) is not recognised as an exit")
	}
}
