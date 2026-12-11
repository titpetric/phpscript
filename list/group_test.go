package list_test

import (
	"reflect"
	"testing"

	"github.com/titpetric/phpscript/list"
)

func TestGroupByDirKeepsDiscoveryOrder(t *testing.T) {
	t.Parallel()
	groups := list.GroupByDir([]string{
		"a/b.php",
		"a/m/x.php",
		"a/z.php",
		"top.php",
	})

	want := []list.PathGroup{
		{Dir: "a", Indexes: []int{0, 2}},
		{Dir: "a/m", Indexes: []int{1}},
		{Dir: ".", Indexes: []int{3}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Errorf("GroupByDir = %#v, want %#v", groups, want)
	}
}
