package ps_test

import (
	"fmt"
	"os"
	"testing"
)

func TestOwnerLookup(t *testing.T) {
	t.Parallel()
	src := fmt.Sprintf(`<?php
touch("owned.txt");
var_export(chown("owned.txt", %d));
var_export(chown("owned.txt", "%d"));
var_export(chown("owned.txt", 1.5));
var_export(chgrp("owned.txt", %d));
var_export(chgrp("owned.txt", 1.5));
`, os.Geteuid(), os.Geteuid(), os.Getegid())

	if got, want := runFS(t, t.TempDir(), nil, src), "truetruefalsetruefalse"; got != want {
		t.Errorf("echoed %q, want %q", got, want)
	}
}
