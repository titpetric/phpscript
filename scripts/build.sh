#!/usr/bin/env bash
#
# build writes one static binary per target into bin/, named by GOOS and
# GOARCH. CGO_ENABLED=0 with GOOS and GOARCH named outright leaves a static
# binary of the architecture the name claims. linux/arm takes GOARM=7, the
# 32-bit ARM a reMarkable 2 reports as armv7l.
#
# usage: scripts/build.sh [goos/goarch ...]
#
# With no target, builds linux/amd64, linux/arm64 and linux/arm.
set -u -o pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
name="$(basename "${root}")"
out="${root}/bin"

mkdir -p "${out}"

targets=("$@")
[ "${#targets[@]}" -eq 0 ] && targets=(linux/amd64 linux/arm64 linux/arm)

version="$(git -C "${root}" describe --tags --always --dirty 2>/dev/null || echo dev)"
commit="$(git -C "${root}" rev-list -n1 HEAD 2>/dev/null || echo unknown)"
stamp="$(git -C "${root}" log -1 --format=%cI 2>/dev/null || echo unknown)"
branch="$(git -C "${root}" rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)"
ldflags="-s -w -X main.Version=${version} -X main.Commit=${commit} -X main.CommitTime=${stamp} -X main.Branch=${branch}"

for target in "${targets[@]}"; do
	goos="${target%%/*}"
	goarch="${target##*/}"
	bin="${out}/${name}-${goos}-${goarch}"
	extra=()
	[ "${goos}/${goarch}" = "linux/arm" ] && extra=(GOARM=7)

	echo "build: ${goos}/${goarch} -> ${bin#"${root}/"}"
	(
		cd "${root}" || exit 1
		env "${extra[@]}" CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" GOFLAGS= \
			go build -trimpath -ldflags="${ldflags}" -o "${bin}" .
	) || exit 1
	file "${bin}"
done
