package ps_test

import (
	"testing"
)

func TestMultibyteLength(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(mb_strlen("héllo"), strlen("héllo"), mb_strlen(""), mb_strlen("abc"));`)

	want := "int(5)\nint(6)\nint(0)\nint(3)\n"
	if got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestMultibyteSubstr(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(mb_substr("héllo", 1, 3), mb_substr("héllo", -2), mb_substr("héllo", 1), mb_substr("héllo", 10));
var_dump(mb_substr("héllo", 0, 0), mb_substr("héllo", 1, -1), mb_substr("héllo", -10));`)

	want := "string(4) \"éll\"\nstring(2) \"lo\"\nstring(5) \"éllo\"\nstring(0) \"\"\n" +
		"string(0) \"\"\nstring(4) \"éll\"\nstring(6) \"héllo\"\n"
	if got != want {
		t.Errorf("mb_substr = %q, want %q", got, want)
	}
}

func TestMultibyteStrpos(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(mb_strpos("héllo", "l"), mb_strpos("héllo", "z"), mb_strpos("héllo", "l", 3));
var_dump(mb_strpos("héllo", "h"), mb_strpos("héllo", "é"), mb_strrpos("héllo", "l"));`)

	want := "int(2)\nbool(false)\nint(3)\nint(0)\nint(1)\nint(3)\n"
	if got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestMultibyteStrSplit(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(mb_str_split("héllo", 2));
var_dump(mb_str_split("abc", 1));`)

	want := "array(3) {\n  [0]=>\n  string(3) \"hé\"\n  [1]=>\n  string(2) \"ll\"\n  [2]=>\n  string(1) \"o\"\n}\n" +
		"array(3) {\n  [0]=>\n  string(1) \"a\"\n  [1]=>\n  string(1) \"b\"\n  [2]=>\n  string(1) \"c\"\n}\n"
	if got != want {
		t.Errorf("mb_str_split =\n%s\nwant:\n%s", got, want)
	}
}

func TestMultibyteStrPad(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(mb_str_pad("hé", 5, "-"), mb_str_pad("hé", 5, "-", STR_PAD_LEFT), mb_str_pad("hé", 5, "ab", STR_PAD_BOTH));
var_dump(mb_strlen(mb_str_pad("hé", 5, "-")), mb_str_pad("héllo", 2, "-"), mb_str_pad("hé", 4, "abc"));`)

	want := "string(6) \"hé---\"\nstring(6) \"---hé\"\nstring(6) \"ahéab\"\n" +
		"int(5)\nstring(6) \"héllo\"\nstring(5) \"héab\"\n"
	if got != want {
		t.Errorf("mb_str_pad = %q, want %q", got, want)
	}
}

func TestMultibyteCaseOfTheFirstCharacter(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(mb_ucfirst("école"), mb_lcfirst("École"), mb_ucfirst(""), mb_lcfirst(""));
var_dump(mb_ucfirst("abc"), mb_lcfirst("ABC"));`)

	want := "string(6) \"École\"\nstring(6) \"école\"\nstring(0) \"\"\nstring(0) \"\"\n" +
		"string(3) \"Abc\"\nstring(3) \"aBC\"\n"
	if got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestMultibyteCase(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(mb_strtoupper("héllo"), mb_strtolower("HÉLLO"));`)

	want := "string(6) \"HÉLLO\"\nstring(6) \"héllo\"\n"
	if got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
