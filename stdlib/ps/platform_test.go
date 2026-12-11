package ps_test

import (
	"runtime"
	"testing"
)

func TestStrtr(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
echo strtr("hello", "el", "ip"), "\n";
echo strtr("hi all", ["hi" => "hello", "all" => "world"]), "\n";
echo strtr("abc", ["a" => "b", "b" => "c"]), "\n";
echo strtr("xyz", ["x" => "1", "xy" => "2", "xyz" => "3"]), "\n";
echo strtr("hello", "abc", "x"), "\n";`)

	want := "hippo\nhello world\nbcc\n3\nhello\n"
	if got != want {
		t.Errorf("strtr = %q, want %q", got, want)
	}
}

func TestStrrpos(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(strrpos("hello world", "o"), strrpos("hello world", "o", 5), strrpos("hello world", "o", -5), strrpos("hello", "z"));`)

	want := "int(7)\nint(7)\nint(4)\nbool(false)\n"
	if got != want {
		t.Errorf("strrpos = %q, want %q", got, want)
	}
}

func TestFilterVar(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(filter_var("42", FILTER_VALIDATE_INT));
var_dump(filter_var("4.2", FILTER_VALIDATE_INT));
var_dump(filter_var(" 42 ", FILTER_VALIDATE_INT));
var_dump(filter_var("4.5", FILTER_VALIDATE_FLOAT));
var_dump(filter_var("abc", FILTER_VALIDATE_FLOAT));
var_dump(filter_var("yes", FILTER_VALIDATE_BOOLEAN));
var_dump(filter_var("off", FILTER_VALIDATE_BOOLEAN));
var_dump(filter_var("maybe", FILTER_VALIDATE_BOOLEAN));
var_dump(filter_var("passed through"));`)

	want := "int(42)\nbool(false)\nint(42)\nfloat(4.5)\nbool(false)\n" +
		"bool(true)\nbool(false)\nbool(false)\nstring(14) \"passed through\"\n"
	if got != want {
		t.Errorf("filter_var = %q, want %q", got, want)
	}
}

func TestDefineDefinedConstant(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(define("GREETING", "hello"));
var_dump(defined("GREETING"), defined("NOPE"));
var_dump(constant("GREETING"));`)

	want := "bool(true)\nbool(true)\nbool(false)\nstring(5) \"hello\"\n"
	if got != want {
		t.Errorf("define, defined and constant = %q, want %q", got, want)
	}
}

func TestPlatformIntegerConstants(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(PHP_INT_MAX, PHP_INT_MIN, PHP_INT_SIZE, PHP_FLOAT_DIG, PHP_EOL);
var_dump(E_ALL, E_ERROR, E_WARNING, E_NOTICE, E_DEPRECATED);`)

	want := "int(9223372036854775807)\nint(-9223372036854775808)\nint(8)\nint(15)\nstring(1) \"\n\"\n" +
		"int(30719)\nint(1)\nint(2)\nint(8)\nint(8192)\n"
	if got != want {
		t.Errorf("platform constants = %q, want %q", got, want)
	}
}

func TestPlatformVersion(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(PHP_VERSION, PHP_MAJOR_VERSION, PHP_MINOR_VERSION, PHP_RELEASE_VERSION, PHP_EXTRA_VERSION, PHP_VERSION_ID);
var_dump(phpversion(), zend_version());`)

	want := "string(5) \"8.4.0\"\nint(8)\nint(4)\nint(0)\nstring(0) \"\"\nint(80400)\n" +
		"string(5) \"8.4.0\"\nstring(5) \"8.4.0\"\n"
	if got != want {
		t.Errorf("version surface = %q, want %q", got, want)
	}
}

func TestPlatformOS(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skipf("the expected values are linux's; this is %s", runtime.GOOS)
	}
	got := runPHP(t, `<?php
var_dump(PHP_OS, PHP_OS_FAMILY, php_uname());`)

	want := "string(5) \"Linux\"\nstring(5) \"Linux\"\nstring(5) \"Linux\"\n"
	if got != want {
		t.Errorf("os surface = %q, want %q", got, want)
	}
}

func TestIniStubs(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(ini_get("precision"), ini_set("precision", "5"), error_reporting(), extension_loaded("apcu"), headers_sent());`)

	want := "bool(false)\nbool(false)\nint(0)\nbool(false)\nbool(false)\n"
	if got != want {
		t.Errorf("configuration stubs = %q, want %q", got, want)
	}
}
