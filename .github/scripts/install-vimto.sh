#!/usr/bin/env bash
# Download a vimto release binary, verify its SHA-256 checksum, and add it to
# GITHUB_PATH.
#
# Environment variables:
#   INPUT_VERSION  Release tag to install (e.g. v0.5.0) or "latest".
#                  Defaults to ACTION_REF if unset or empty.
#   ACTION_REF     GitHub action ref (tag or 40-char commit SHA).
#   ACTION_REPO    Repository to download from (default: go-vimto/vimto).
#   RUNNER_OS      GitHub runner OS (must be Linux).
#   RUNNER_ARCH    GitHub runner architecture (X64 or ARM64).
#   RUNNER_TEMP    Runner temporary directory (set by GitHub Actions).
#   GITHUB_PATH    File to append PATH entries to (set by GitHub Actions).
set -euo pipefail

if [ "${RUNNER_OS:-}" != "Linux" ]; then
  echo "::error::vimto only supports Linux runners (got ${RUNNER_OS:-unknown})" >&2
  exit 1
fi

case "${RUNNER_ARCH:-}" in
  X64) host_arch=amd64 ;;
  ARM64) host_arch=arm64 ;;
  *)
    echo "::error::unsupported runner architecture: ${RUNNER_ARCH:-unknown}" >&2
    exit 1
    ;;
esac

repo="${ACTION_REPO:-go-vimto/vimto}"
version="${INPUT_VERSION:-${ACTION_REF:-}}"
if [ -z "$version" ]; then
  echo "::error::could not determine vimto version; set the 'version' input when using a local action" >&2
  exit 1
fi

# Resolve SHA-pinned action refs to their release tag.
if [[ "$version" =~ ^[0-9a-f]{40}$ ]]; then
  sha="$version"
  version=$(git ls-remote --tags "https://github.com/${repo}.git" 'v*' \
    | awk -v sha="$sha" '$1 == sha { sub("^refs/tags/", "", $2); sub("\\^\\{\\}$", "", $2); print $2; exit }')
  if [ -z "$version" ]; then
    echo "::error::no release tag found for commit $sha in $repo" >&2
    exit 1
  fi
fi

asset="vimto_linux_${host_arch}"
if [ "$version" = "latest" ]; then
  base_url="https://github.com/${repo}/releases/latest/download"
else
  base_url="https://github.com/${repo}/releases/download/${version}"
fi

dir="${RUNNER_TEMP}/vimto"
rm -rf "$dir"
mkdir -p "$dir"

curl -fsSL -o "${dir}/${asset}" "${base_url}/${asset}"
curl -fsSL -o "${dir}/checksums.txt" "${base_url}/checksums.txt"
(cd "$dir" && sha256sum --ignore-missing -c checksums.txt)

mv "${dir}/${asset}" "${dir}/vimto"
chmod +x "${dir}/vimto"
rm -f "${dir}/checksums.txt"
echo "$dir" >> "$GITHUB_PATH"
