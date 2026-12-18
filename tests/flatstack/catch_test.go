package flatstack_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/flatstack"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/stdlib"
)

func TestFlatstackCatchClauseSelection(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		source  string
		want    string
		wantErr string
	}{
		{
			name:   "later clause matches",
			source: `<?php try { throw new RuntimeException("x"); } catch (LogicException $e) { echo "logic"; } catch (RuntimeException $e) { echo "runtime"; }`,
			want:   "runtime",
		},
		{
			name:   "throwable after a non-matching clause",
			source: `<?php try { throw new RuntimeException("x"); } catch (LogicException $e) { echo "logic"; } catch (Throwable $e) { echo "throwable"; }`,
			want:   "throwable",
		},
		{
			name:   "union type matches its second alternative",
			source: `<?php try { throw new RuntimeException("x"); } catch (LogicException|RuntimeException $e) { echo "union"; }`,
			want:   "union",
		},
		{
			name:   "first matching clause wins over a later one",
			source: `<?php try { throw new RuntimeException("x"); } catch (Throwable $e) { echo "first"; } catch (RuntimeException $e) { echo "second"; }`,
			want:   "first",
		},
		{
			name:   "unmatched throw propagates to the enclosing try",
			source: `<?php try { try { throw new RuntimeException("x"); } catch (LogicException $e) { echo "logic"; } finally { echo "finally:"; } echo "after"; } catch (Throwable $e) { echo "outer"; }`,
			want:   "finally:outer",
		},
		{
			name:   "try finally without catch runs finally",
			source: `<?php try { echo "try"; } finally { echo "-finally"; }`,
			want:   "try-finally",
		},
		{
			name:   "try finally without catch propagates after finally",
			source: `<?php try { try { throw new RuntimeException("boom"); } finally { echo "finally:"; } } catch (RuntimeException $e) { echo $e->getMessage(); }`,
			want:   "finally:boom",
		},
		{
			name:   "finally runs when a clause matched",
			source: `<?php try { throw new RuntimeException("x"); } catch (RuntimeException $e) { echo "caught:"; } finally { echo "finally"; }`,
			want:   "caught:finally",
		},
		{
			name:   "throw out of a clause body skips its siblings but not its finally",
			source: `<?php try { try { throw new RuntimeException("x"); } catch (RuntimeException $e) { throw new LogicException("y"); } catch (Throwable $e) { echo "sibling"; } finally { echo "finally:"; } } catch (Throwable $e) { echo "outer"; }`,
			want:   "finally:outer",
		},
		{
			name:   "exception does not catch an engine error",
			source: `<?php try { explode(",", "a,b", array()); } catch (Exception $e) { echo "exception"; } catch (Throwable $e) { echo "throwable"; }`,
			want:   "throwable",
		},
		{
			name:    "unmatched throw leaves the program after finally",
			source:  `<?php try { throw new RuntimeException("boom"); } catch (LogicException $e) { echo "logic"; } finally { echo "finally"; }`,
			want:    "finally",
			wantErr: "boom",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program, err := parser.Parse(test.source)
			if err != nil {
				t.Fatal(err)
			}
			if err := flatstack.Supports(program); err != nil {
				t.Fatalf("expected native bytecode support: %v", err)
			}
			var output strings.Builder
			runtime := testutil.FlatRuntime(t, &output, flatstack.Options{})
			stdlib.Register(runtime)
			err = runtime.Run(program)
			switch {
			case test.wantErr == "" && err != nil:
				t.Fatalf("run: %v", err)
			case test.wantErr != "" && err == nil:
				t.Fatalf("run returned no error, want one containing %q", test.wantErr)
			case test.wantErr != "" && !strings.Contains(err.Error(), test.wantErr):
				t.Fatalf("error = %v, want one containing %q", err, test.wantErr)
			}
			if got := output.String(); got != test.want {
				t.Fatalf("output = %q, want %q", got, test.want)
			}
		})
	}
}

func TestFlatstackCatchSurvivesCalleeJumps(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "branch in the callee",
			source: `<?php function work() { if (true) { echo "body"; } throw new RuntimeException("x"); } try { work(); } catch (RuntimeException $e) { echo "-caught"; }`,
			want:   "body-caught",
		},
		{
			name:   "loop in the callee",
			source: `<?php function work() { for ($i = 0; $i < 2; $i++) { echo "."; } throw new RuntimeException("x"); } try { work(); } catch (RuntimeException $e) { echo "-caught"; }`,
			want:   "..-caught",
		},
		{
			name:   "callee catches its own throw first",
			source: `<?php function work() { try { throw new LogicException("inner"); } catch (LogicException $e) { echo "inner"; } throw new RuntimeException("x"); } try { work(); } catch (RuntimeException $e) { echo "-outer"; }`,
			want:   "inner-outer",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program, err := parser.Parse(test.source)
			if err != nil {
				t.Fatal(err)
			}
			if err := flatstack.Supports(program); err != nil {
				t.Fatalf("expected native bytecode support: %v", err)
			}
			var output strings.Builder
			runtime := testutil.FlatRuntime(t, &output, flatstack.Options{})
			stdlib.Register(runtime)
			if err := runtime.Run(program); err != nil {
				t.Fatalf("run: %v", err)
			}
			if got := output.String(); got != test.want {
				t.Fatalf("output = %q, want %q", got, test.want)
			}
		})
	}
}
