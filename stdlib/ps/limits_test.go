package ps_test

import (
	"testing"
)

func TestLimits(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "a limit is accepted and nothing is aborted",
			src:  `<?php var_export(set_time_limit(5)); echo connection_aborted() ? "yes" : "no";`,
			want: "trueno",
		},
		{
			name: "zero removes the limit",
			src:  `<?php var_export(set_time_limit(0));`,
			want: "true",
		},
		{
			name: "an overflowing limit is clamped",
			src:  `<?php var_export(set_time_limit(99999999999));`,
			want: "true",
		},
		{
			name: "ignore_user_abort takes its argument or none",
			src:  `<?php ignore_user_abort(true); ignore_user_abort(); ignore_user_abort(false); echo "ok";`,
			want: "ok",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := runPHP(t, test.src); got != test.want {
				t.Errorf("echoed %q, want %q", got, test.want)
			}
		})
	}
}
