#!/usr/bin/env bash
# Install QEMU packages for the requested guest architecture(s) and grant access
# to /dev/kvm if present.
#
# Environment variables:
#   INPUT_ARCH   Comma-separated target architectures (amd64, arm64).
#                Defaults to RUNNER_ARCH if unset or empty.
#   RUNNER_ARCH  GitHub runner architecture (X64 or ARM64).
set -euo pipefail

arches="${INPUT_ARCH:-${RUNNER_ARCH:-}}"
# Replace commas with spaces so `read` splits and trims whitespace.
read -ra arch_list <<< "$(tr ',' ' ' <<< "$arches")"

pkgs=()
for a in "${arch_list[@]}"; do
  case "$a" in
    amd64|X64) pkgs+=(qemu-system-x86) ;;
    arm64|ARM64) pkgs+=(qemu-system-arm) ;;
    *)
      echo "::error::unsupported arch: $a" >&2
      exit 1
      ;;
  esac
done

if [ "${#pkgs[@]}" -eq 0 ]; then
  echo "::error::no valid architectures specified in '$arches'" >&2
  exit 1
fi

sudo apt-get update
sudo apt-get install -y --no-install-recommends "${pkgs[@]}"

if [ -e /dev/kvm ]; then
  sudo chmod 0666 /dev/kvm
fi
