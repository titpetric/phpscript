package tests_test

import (
	"testing"
)

func BenchmarkScriptExprHeavy(b *testing.B) {
	benchmarkScript(b, `<?php
$total = 0;
$tag = "";
for ($i = 0; $i < 100; $i++) {
	$total = ($total + $i * 3) % 97;
	$tag = $total > 48 ? "hi" : "lo";
	if ($tag === "hi") {
		$total = $total + strlen($tag . $i);
	}
}
echo $total, " ", $tag;
`)
}

func BenchmarkScriptInterp(b *testing.B) {
	benchmarkScript(b, `<?php
class Row {
	var $id = "r1";
}
$row = new Row();
$user = array("name" => "Ada");
$out = "";
for ($i = 0; $i < 100; $i++) {
	$out = "user=$user[name] id=$row->id n=$i";
}
echo $out;
`)
}

func BenchmarkScriptConcat(b *testing.B) {
	benchmarkScript(b, `<?php
class Row {
	var $id = "r1";
}
$row = new Row();
$user = array("name" => "Ada");
$out = "";
for ($i = 0; $i < 100; $i++) {
	$out = "user=" . $user["name"] . " id=" . $row->id . " n=" . $i;
}
echo $out;
`)
}
