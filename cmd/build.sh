#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
binaries="$root/binaries"
finished="$root/dist"
go_services="preRequisites hookRegistration externalFacingServer analysisWing"

fail() {
  echo "Error: $*" >&2
  exit 1
}

need() {
  command -v "$1" > /dev/null 2>&1 || fail "$1 is missing. $2"
}

case "$(uname -s)" in
  Darwin | Linux) jobs="$(getconf _NPROCESSORS_ONLN)" ;;
  *) fail "this script is for macOS and Linux only." ;;
esac

need go "Install it from https://go.dev/dl"
need npm "Install Node.js from https://nodejs.org"
need cmake "Install CMake 3.28 or newer from https://cmake.org/download"
need cc "Install a C compiler, on macOS with: xcode-select --install"
need c++ "Install a C++ compiler, on macOS with: xcode-select --install"

mkdir -p "$binaries" "$finished"
work="$(mktemp -d "$finished/.building.XXXXXX")"
running=""

clean() {
  for process in $running; do
    kill "$process" 2> /dev/null || true
  done
  rm -rf "$work"
}
trap clean EXIT
trap 'exit 130' INT TERM

mkdir "$work/finished" "$work/logs"

build_go() {
  cd "$root/$1"
  CGO_ENABLED=1 go build -trimpath -ldflags "-s -w" -o "$work/finished/$1" .
}

build_ui() {
  cd "$root/uiLayer/page"
  if [ ! -f node_modules/.package-lock.json ] || [ package-lock.json -nt node_modules/.package-lock.json ]; then
    npm ci --no-fund --no-audit
  fi
  npm run build
  build_go uiLayer
}

build_intelligence() {
  cd "$root/intelligenceWing"
  local hide_paths="\"-ffile-prefix-map=$root=.\""
  set -- -S . -B build -DCMAKE_BUILD_TYPE=Release "-DCMAKE_C_FLAGS=$hide_paths" "-DCMAKE_CXX_FLAGS=$hide_paths"
  if [ ! -f build/CMakeCache.txt ] && command -v ninja > /dev/null 2>&1; then
    set -- "$@" -G Ninja
  fi
  cmake "$@"
  cmake --build build --config Release --parallel "$jobs" --target intelligenceWing
  cp build/intelligenceWing "$work/finished/intelligenceWing"
}

start() {
  local name="$1"
  shift
  (set -e; "$@") > "$work/logs/$name" 2>&1 &
  running="$running $!"
  names="$names $name"
}

finish() {
  local failed="" position=1 name process
  for name in $names; do
    process="$(echo "${running# }" | cut -d' ' -f"$position")"
    if wait "$process"; then
      echo "  built $name"
    else
      failed="$failed $name"
      echo
      echo "  $name could not be built:"
      tail -n 40 "$work/logs/$name" | sed 's/^/    /'
      echo
    fi
    position=$((position + 1))
  done
  names=""
  running=""
  [ -z "$failed" ] || fail "nothing in binaries was changed, because these failed:$failed"
}

names=""
echo "Building the Go services and the website"
for service in $go_services; do
  start "$service" build_go "$service"
done
start uiLayer build_ui
finish

echo "Building intelligenceWing. The first time takes several minutes and downloads its libraries"
start intelligenceWing build_intelligence
finish

for file in "$work"/finished/*; do
  mv -f "$file" "$binaries/"
done

echo "Building agenticIntelligence, with all of them inside"
cd "$root"
go build -trimpath -ldflags "-s -w" -o "$work/agenticIntelligence" .
mv -f "$work/agenticIntelligence" "$finished/agenticIntelligence"

echo
echo "The services are in $binaries"
for service in $go_services uiLayer intelligenceWing; do
  echo "  $(du -h "$binaries/$service" | cut -f1)  $service"
done
echo
echo "The finished program is $finished/agenticIntelligence ($(du -h "$finished/agenticIntelligence" | cut -f1 | tr -d ' '))"
