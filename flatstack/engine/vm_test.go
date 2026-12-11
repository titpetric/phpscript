package engine_test

import (
	"testing"

	"github.com/titpetric/phpscript/flatstack/engine"
	"github.com/titpetric/phpscript/parser"
)

type refTestHost struct {
	engine.Host
	frame  engine.FrameLocals
	locals map[string]any
	echoed []any
	calls  map[string]func(h *refTestHost, args []any)
}

func (h *refTestHost) SetGlobal(string, any) bool { return false }

func (h *refTestHost) BindFrame(frame engine.FrameLocals) { h.frame = frame }

func (h *refTestHost) TakeFrame() engine.FrameLocals { return h.frame }

func (h *refTestHost) Call(name, fallback string, args []any) (any, error) {
	h.locals = h.frame.Snapshot()
	if fn, ok := h.calls[name]; ok {
		fn(h, args)
	}
	h.frame.WriteBack(h.locals)
	return int64(0), nil
}

func (h *refTestHost) Echo(value any) error {
	h.echoed = append(h.echoed, value)
	return nil
}

func (h *refTestHost) InvokeCallable(callable any) error {
	if fn, ok := callable.(func()); ok {
		fn()
	}
	return nil
}

func setRef(value any) func(*refTestHost, []any) {
	return func(_ *refTestHost, args []any) {
		args[len(args)-1].(func(any))(value)
	}
}

func setLocal(name string, value any) func(*refTestHost, []any) {
	return func(h *refTestHost, _ []any) { h.locals[name] = value }
}

func runRefProgram(t *testing.T, source string, calls map[string]func(*refTestHost, []any)) []any {
	t.Helper()
	ast, err := parser.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	program, err := engine.Compile(ast)
	if err != nil {
		t.Fatal(err)
	}
	host := &refTestHost{calls: calls}
	if err := engine.Run(host, program); err != nil {
		t.Fatal(err)
	}
	return host.echoed
}

func TestVMRefSetterSurvivesLocalsWriteBack(t *testing.T) {
	t.Parallel()
	echoed := runRefProgram(t, `<?php
		preg_match_all("/a/", "aa", $m);
		preg_match_all("/b/", "bbb", $m);
		echo $m;
	`, map[string]func(*refTestHost, []any){
		"preg_match_all": func(h *refTestHost, args []any) {
			if _, ok := h.locals["m"]; ok {
				setRef("second")(h, args)
				return
			}
			setRef("first")(h, args)
		},
	})

	if len(echoed) != 1 || echoed[0] != "second" {
		t.Errorf("echoed = %v, want [second]", echoed)
	}
}

func TestVMRefSetterWritesFreshLocal(t *testing.T) {
	t.Parallel()
	echoed := runRefProgram(t, `<?php
		preg_match_all("/a/", "aa", $m);
		echo $m;
	`, map[string]func(*refTestHost, []any){
		"preg_match_all": setRef("matches"),
	})

	if len(echoed) != 1 || echoed[0] != "matches" {
		t.Errorf("echoed = %v, want [matches]", echoed)
	}
}

func TestVMRefMarksDoNotOutliveTheCall(t *testing.T) {
	t.Parallel()
	echoed := runRefProgram(t, `<?php
		preg_match_all("/a/", "aa", $m);
		clobber();
		echo $m;
	`, map[string]func(*refTestHost, []any){
		"preg_match_all": setRef("matches"),
		"clobber":        setLocal("m", "clobbered"),
	})

	if len(echoed) != 1 || echoed[0] != "clobbered" {
		t.Errorf("echoed = %v, want [clobbered]", echoed)
	}
}

func TestVMRefMarksArePerFrame(t *testing.T) {
	t.Parallel()
	echoed := runRefProgram(t, `<?php
		function inner() {
			preg_match_all("/a/", "aa", $m);
			return $m;
		}
		$m = "outer";
		echo inner();
		clobber();
		echo $m;
	`, map[string]func(*refTestHost, []any){
		"preg_match_all": setRef("inner matches"),
		"clobber":        setLocal("m", "clobbered"),
	})

	want := []any{"inner matches", "clobbered"}
	if len(echoed) != len(want) || echoed[0] != want[0] || echoed[1] != want[1] {
		t.Errorf("echoed = %v, want %v", echoed, want)
	}
}

type memoryTestHost struct {
	semanticHost
	interval int
	pushed   int
	popped   int
	checks   int
	walk     func(yield func(any))
	seen     []any
}

func (h *memoryTestHost) MemoryCheckInterval() int { return h.interval }

func (h *memoryTestHost) PushLiveWalker(walk func(yield func(any))) {
	h.pushed++
	h.walk = walk
}

func (h *memoryTestHost) PopLiveWalker() { h.popped++ }

func (h *memoryTestHost) CheckMemory() error {
	h.checks++
	if h.walk != nil {
		h.walk(func(value any) { h.seen = append(h.seen, value) })
	}
	return nil
}

func TestMemoryHost(t *testing.T) {
	t.Parallel()
	host := &memoryTestHost{interval: 8}

	runHost(t, host, `<?php $marker = "retained"; for ($i = 0; $i < 60; $i = $i + 1) { $marker = "retained"; }`)

	if host.pushed != 1 || host.popped != 1 {
		t.Errorf("walker pushed %d times and popped %d, want 1 and 1", host.pushed, host.popped)
	}
	if host.checks == 0 {
		t.Fatal("CheckMemory was never called, want one call per interval of instructions")
	}

	found := false
	for _, value := range host.seen {
		if value == "retained" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("the walk visited %d values and none was the script's local", len(host.seen))
	}

	quiet := &memoryTestHost{}
	runHost(t, quiet, `<?php $marker = "retained"; for ($i = 0; $i < 60; $i = $i + 1) { $marker = "retained"; }`)
	if quiet.checks != 0 {
		t.Errorf("CheckMemory was called %d times at a zero interval, want 0", quiet.checks)
	}
	if quiet.pushed != 1 || quiet.popped != 1 {
		t.Errorf("walker pushed %d times and popped %d at a zero interval, want 1 and 1", quiet.pushed, quiet.popped)
	}
}

type deadlineTestHost struct {
	semanticHost
	checks int
}

func (h *deadlineTestHost) CheckDeadline() error {
	h.checks++
	return nil
}

func TestDeadlineHost(t *testing.T) {
	t.Parallel()
	long := &deadlineTestHost{}
	runHost(t, long, `<?php $total = 0; for ($i = 0; $i < 200; $i = $i + 1) { $total = $total + $i; } echo $total;`)

	if long.checks == 0 {
		t.Error("CheckDeadline was never called over a loop of 200 iterations")
	}
	if len(long.echoed) != 1 || long.echoed[0] != int64(19900) {
		t.Errorf("echoed = %v, want the loop to have run to the end", long.echoed)
	}

	short := &deadlineTestHost{}
	runHost(t, short, `<?php echo "hi";`)
	if short.checks != 0 {
		t.Errorf("CheckDeadline was called %d times for a two-instruction program, want 0", short.checks)
	}
}
