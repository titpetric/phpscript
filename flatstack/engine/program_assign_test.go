package engine_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
)

type assignHost struct {
	semanticHost
}

func (h *assignHost) Lookup(string) any { return nil }

func (h *assignHost) Array(items []model.ArrayItemValue) any {
	arr := model.NewArraySize(len(items))
	for _, item := range items {
		if item.Key == nil {
			arr.Append(item.Val)
			continue
		}
		arr.Set(item.Key, item.Val)
	}
	return arr
}

func (h *assignHost) Index(container, index any) any {
	arr, ok := container.(*model.Array)
	if !ok {
		return nil
	}
	value, _ := arr.Get(index)
	return value
}

func (h *assignHost) SetIndex(container, index, value any, appendValue bool, operator string) error {
	arr, ok := container.(*model.Array)
	if !ok {
		return fmt.Errorf("assign host: %T is not an array", container)
	}
	if appendValue {
		arr.Append(value)
		return nil
	}
	current, _ := arr.Get(index)
	updated, err := h.applyAssignment(operator, current, value)
	if err != nil {
		return err
	}
	arr.Set(index, updated)
	return nil
}

func (h *assignHost) Binary(operator string, left, right any) (any, error) {
	return h.applyAssignment(operator+"=", left, right)
}

func (h *assignHost) applyAssignment(operator string, left, right any) (any, error) {
	if operator == "" || operator == "=" {
		return right, nil
	}
	l, lok := left.(int64)
	r, rok := right.(int64)
	if lok && rok {
		switch strings.TrimSuffix(operator, "=") {
		case "+":
			return l + r, nil
		case "-":
			return l - r, nil
		case "*":
			return l * r, nil
		}
	}
	return h.semanticHost.Binary(operator, left, right)
}

func checkEchoed(t *testing.T, got, want []any) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("echoed = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("echoed[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestAssignmentAnswersTheStoredValue(t *testing.T) {
	t.Parallel()
	host := &assignHost{}
	runHost(t, host, `<?php $a = 1; $a += 2; echo $a; echo $a = 10;`)

	checkEchoed(t, host.echoed, []any{int64(3), int64(10)})
}

func TestAssignmentChainsThroughANestedStore(t *testing.T) {
	t.Parallel()
	host := &assignHost{}
	runHost(t, host, `<?php $a = $b = 5; echo $a; echo $b;`)

	checkEchoed(t, host.echoed, []any{int64(5), int64(5)})
}

func TestAssignmentDestructuresAValue(t *testing.T) {
	t.Parallel()
	host := &assignHost{}
	runHost(t, host, `<?php list($a, $b) = [1, 2]; echo $a; echo $b; list($c, $d) = [3, 4]; echo $c; echo $d;`)

	checkEchoed(t, host.echoed, []any{int64(1), int64(2), int64(3), int64(4)})
}

func TestCoalesceAssignmentStoresOnlyWhenTheTargetIsNil(t *testing.T) {
	t.Parallel()
	host := &assignHost{}
	runHost(t, host, `<?php $a ??= 7; echo $a; $b = 1; $b ??= 9; echo $b; $m = []; $m[5] ??= "x"; echo $m[5];`)

	checkEchoed(t, host.echoed, []any{int64(7), int64(1), "x"})
}

func TestAssignmentResolvesTheTargetBeforeTheValue(t *testing.T) {
	t.Parallel()
	host := &assignHost{}
	runHost(t, host, `<?php $m = [0]; $i = 0; $m[$i++] = $i; echo $m[0]; echo $i;`)

	checkEchoed(t, host.echoed, []any{int64(1), int64(1)})
}

func TestAssignmentAppendsToAnArray(t *testing.T) {
	t.Parallel()
	host := &assignHost{}
	runHost(t, host, `<?php $a = []; $a[] = 5; echo $a[0];`)

	checkEchoed(t, host.echoed, []any{int64(5)})
}

func TestAssignmentVivifiesANestedContainer(t *testing.T) {
	t.Parallel()
	host := &assignHost{}
	runHost(t, host, `<?php $a = []; $a["x"][0] = 7; echo $a["x"][0];`)

	checkEchoed(t, host.echoed, []any{int64(7)})
}
