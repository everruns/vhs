#!/usr/bin/env bash

set -euo pipefail

ghostty_commit="6d089a544db53f3457374c2c406bccee80722cdf"
zig_version="0.15.2"
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
build_root="${VHS_GHOSTTY_BUILD_DIR:-${repo_root}/.cache/libghostty-vt}"
source_dir="${build_root}/src-${ghostty_commit}"
prefix="${1:-${build_root}/install-${ghostty_commit}}"
pkgconfig_dir="${prefix}/share/pkgconfig"

for tool in git zig; do
  if ! command -v "${tool}" >/dev/null 2>&1; then
    echo "error: ${tool} is required to build libghostty-vt" >&2
    exit 1
  fi
done

installed_zig_version="$(zig version)"
if [[ "${installed_zig_version}" != "${zig_version}" ]]; then
  echo "error: libghostty-vt requires Zig ${zig_version}; found ${installed_zig_version}" >&2
  exit 1
fi

if [[ ! -f "${pkgconfig_dir}/libghostty-vt-static.pc" ]]; then
  mkdir -p "${build_root}"
  if [[ ! -d "${source_dir}/.git" ]]; then
    echo "Fetching ghostty ${ghostty_commit}…" >&2
    mkdir -p "${source_dir}"
    git -C "${source_dir}" init --quiet
    git -C "${source_dir}" remote add origin https://github.com/ghostty-org/ghostty.git
    git -C "${source_dir}" fetch --quiet --depth 1 origin "${ghostty_commit}"
    git -C "${source_dir}" -c advice.detachedHead=false checkout --quiet --detach FETCH_HEAD
  fi

  if [[ "$(git -C "${source_dir}" rev-parse HEAD)" != "${ghostty_commit}" ]]; then
    echo "error: cached ghostty checkout does not match ${ghostty_commit}" >&2
    exit 1
  fi

  echo "Building static libghostty-vt…" >&2
  (
    cd "${source_dir}"
    zig build \
      -Demit-lib-vt \
      -Demit-xcframework=false \
      -Doptimize=ReleaseFast \
      --prefix "${prefix}"
  )
fi

echo "${pkgconfig_dir}"
