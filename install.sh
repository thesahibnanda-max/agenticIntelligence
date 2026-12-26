#!/usr/bin/env bash
set -euo pipefail

repository="https://github.com/thesahibnanda-max/agenticIntelligence"
work=""

fail() {
  echo "Error: $*" >&2
  exit 1
}

clean() {
  if [ -n "$work" ]; then rm -rf "$work"; fi
}

get() {
  curl --proto '=https' --tlsv1.2 -fsSL --retry 3 "$@"
}

find_platform() {
  local system machine library version
  system="$(uname -s)"
  machine="$(uname -m)"
  case "$system" in
    Darwin)
      version="$(sw_vers -productVersion)"
      if is_older "$version" 13.3; then
        fail "macOS 13.3 or newer is needed, this is $version."
      fi
      if [ "$machine" = "arm64" ] || [ "$(sysctl -n hw.optional.arm64 2> /dev/null || echo 0)" = "1" ]; then
        echo "mac-arm64"
      else
        echo "mac-x64"
      fi
      ;;
    Linux)
      library="$(getconf GNU_LIBC_VERSION 2> /dev/null || true)"
      version="${library##* }"
      if [ -z "$library" ] || is_older "$version" 2.35; then
        fail "this Linux is not supported. It needs glibc 2.35 or newer, for example Ubuntu 22.04, Debian 12 or Fedora 36."
      fi
      case "$machine" in
        x86_64 | amd64) echo "linux-x64" ;;
        aarch64 | arm64) echo "linux-arm64" ;;
        *) fail "this processor ($machine) is not supported." ;;
      esac
      ;;
    *) fail "this script is for macOS and Linux. On Windows, use install.ps1." ;;
  esac
}

is_older() {
  [ "$(printf '%s\n%s\n' "$1" "$2" | sort -t. -k1,1n -k2,2n | head -n1)" != "$2" ]
}

hash_of() {
  if command -v sha256sum > /dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

main() {
  local platform version name directory program wanted latest
  [ -n "${HOME:-}" ] || fail "your home folder is not known, HOME is not set."
  command -v curl > /dev/null 2>&1 || fail "curl is missing. Install it and try again."
  platform="$(find_platform)"
  name="agenticIntelligence-$platform"
  directory="$HOME/.local/bin"
  program="$directory/agenticIntelligence"

  version="${AGENTIC_INTELLIGENCE_VERSION:-}"
  if [ -z "$version" ]; then
    latest="$(get -o /dev/null -w '%{url_effective}' "$repository/releases/latest")" || fail "GitHub could not be reached. Check your internet connection and try again."
    version="${latest##*/tag/}"
    [ "$version" != "$latest" ] || fail "there is no finished version to download yet, see $repository/releases"
  fi

  mkdir -p "$directory"
  work="$(mktemp -d "$directory/.agenticIntelligence.XXXXXX")"
  trap clean EXIT
  trap 'exit 130' INT TERM HUP

  get -o "$work/checksums.txt" "$repository/releases/download/$version/checksums.txt" || fail "version $version could not be found, see $repository/releases"
  wanted="$(awk -v name="$name" '$2 == name || $2 == "*" name { print $1 }' "$work/checksums.txt")"
  [ -n "$wanted" ] || fail "version $version has no program for $platform."

  if [ -f "$program" ] && [ "$(hash_of "$program")" = "$wanted" ]; then
    echo "You already have version $version."
  else
    echo "Downloading agenticIntelligence $version for $platform"
    curl --proto '=https' --tlsv1.2 -fL --retry 3 --progress-bar -o "$work/$name" "$repository/releases/download/$version/$name" || fail "the download failed. Nothing was changed, try again."
    [ "$(hash_of "$work/$name")" = "$wanted" ] || fail "the downloaded file is damaged. Nothing was changed, try again."
    chmod 755 "$work/$name"
    mv -f "$work/$name" "$program"
    echo "Installed in $program"
    if ps -Ao args= | awk '$1 ~ /(^|\/)agenticIntelligence$/ { found = 1 } END { exit !found }'; then
      echo "It is running right now. Stop it with Ctrl+C and start it again to use the new version."
    fi
  fi

  echo
  case ":$PATH:" in
    *":$directory:"*) echo "Start it with:  agenticIntelligence" ;;
    *)
      echo "Start it with:  $program"
      echo "To start it by its name alone, add this line to your shell settings, such as ~/.zshrc or ~/.bashrc:"
      # shellcheck disable=SC2016
      echo '  export PATH="$HOME/.local/bin:$PATH"'
      ;;
  esac
  echo "The first start adds its hooks to Claude Code. Your other settings stay as they are."
}

main "$@"
