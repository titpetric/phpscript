#!/usr/bin/env bash
# test-package-gate fails a _test.go file whose package name lacks the _test suffix.
set -u -o pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fail=0

while IFS= read -r file; do
	dir="${file%/*}"
	pkg="$(awk '/^package / { print $2; exit }' "${root}/${file}")"
	case "${pkg}" in
	*_test)
		;;
	*)
		if [ "${dir}" = "${file}" ]; then
			dir="."
		fi
		echo "${file}: package ${pkg}, want ${pkg}_test in ${dir}" >&2
		fail=1
		;;
	esac
done < <(git -C "${root}" ls-files --cached --others --exclude-standard -- '*_test.go')

exit "${fail}"
