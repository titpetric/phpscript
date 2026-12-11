#!/usr/bin/env bash
#
# docpaths-gate fails a document that names a source file. Files move and
# packages reorganize; no linter reads prose against the tree. A document
# links the generated reference, or says no more about the file.
set -u -o pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${root}"

# An inline code span naming a directory and a .go file. A bare file name and a
# glob stay allowed: docs/testing.md teaches the naming pattern and names no one
# file.
code='`[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)+\.go(:[0-9]+)?`'

# A relative link to a .go file. An external URL is a source citation; it makes
# no claim about this tree.
link='\]\([^)]*\.go(#[^)]*)?\)'

files="$(git ls-files --cached --others --exclude-standard -- '*.md' '*.tpl')"
found="$(
	{
		printf '%s\n' "${files}" | xargs -r -d '\n' grep -nE "${code}" -- 2>/dev/null || true
		printf '%s\n' "${files}" | xargs -r -d '\n' grep -noE "${link}" -- 2>/dev/null | grep -v '://' || true
	} | grep -v '^$'
)"

if [ -n "${found}" ]; then
	printf '%s\n' "${found}" >&2
	echo "docpaths-gate: a document names a source file; link the generated reference or delete the reference" >&2
	exit 1
fi

echo "docpaths-gate: no document names a source file"