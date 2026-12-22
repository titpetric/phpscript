package ps_test

import (
	"testing"
)

func TestAPCuCacheCopiesValues(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
apcu_store("list", [1, 2]);
$value = apcu_fetch("list");
$value[0] = 99;
var_dump(apcu_fetch("list")[0]);
var_dump(apcu_cache_info()["num_entries"]);
var_dump(apcu_key_info("list")["key"]);
`)
	want := "int(1)\nint(1)\nstring(4) \"list\"\n"
	if got != want {
		t.Errorf("apcu cache copies = %q, want %q", got, want)
	}
}

func TestAPCuCacheKeyInfo(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
apcu_store("key", 5, 1);
var_dump(apcu_key_info("key")["ttl"]);
var_dump(apcu_fetch("key"));
var_dump(apcu_key_info("missing"));
var_dump(apcu_sma_info()["num_seg"]);
`)
	want := "int(1)\nint(5)\nNULL\nint(1)\n"
	if got != want {
		t.Errorf("apcu key info = %q, want %q", got, want)
	}
}
