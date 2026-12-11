package ps_test

import (
	"testing"
)

func TestJSONObjectOrder(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "keys keep their insertion order",
			src:  `<?php echo json_encode(array("b" => 1, "a" => 2));`,
			want: `{"b":1,"a":2}`,
		},
		{
			name: "a nested object keeps its order",
			src:  `<?php echo json_encode(array("second" => array("z" => 1, "y" => 2), "first" => true));`,
			want: `{"second":{"z":1,"y":2},"first":true}`,
		},
		{
			name: "keys and values are escaped",
			src:  `<?php echo json_encode(array("quote\"key" => "line\nbreak"));`,
			want: `{"quote\"key":"line\nbreak"}`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := runPHP(t, test.src); got != test.want {
				t.Errorf("encoded %q, want %q", got, test.want)
			}
		})
	}
}
