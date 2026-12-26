#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "Error: $*" >&2
  exit 1
}

running() {
  ps -Ao pid=,args= | awk -v programs="$data/programs/" '
    { pid = $1; sub(/^[ ]*[0-9]+[ ]+/, "") }
    $1 ~ /(^|\/)agenticIntelligence$/ { print pid; next }
    index($0, programs) == 1 { print pid }'
}

stop_everything() {
  local pid attempt
  [ -n "$(running)" ] || return 0
  echo "Stopping it"
  for pid in $(running); do kill -TERM "$pid" 2> /dev/null || true; done
  for attempt in $(seq 1 60); do
    [ -n "$(running)" ] || return 0
    if [ "$attempt" = 50 ]; then
      for pid in $(running); do kill -KILL "$pid" 2> /dev/null || true; done
    fi
    sleep 0.25
  done
  fail "it could not be stopped. Nothing was deleted."
}

remove_hooks() {
  local remover=""
  if [ -x "$program" ]; then
    remover="$program"
  elif [ -x "$data/programs/hookRegistration" ]; then
    remover="$data/programs/hookRegistration"
  fi
  if [ -n "$remover" ]; then
    "$remover" remove || fail "its hooks could not be taken out of your AI agent, see the message above. Nothing was deleted."
  elif grep -qs agenticintelligence-hook "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/settings.json"; then
    fail "its hooks are still in Claude Code, but the program that removes them is gone. Install it again, then uninstall it. Nothing was deleted."
  fi
}

main() {
  local answer="" name
  [ -n "${HOME:-}" ] && [ "$HOME" != "/" ] || fail "your home folder is not known, HOME is not set."
  data="$HOME/agenticIntelligence"
  program="$HOME/.local/bin/agenticIntelligence"
  case "$(uname -s)" in
    Darwin) cache="$HOME/Library/Caches/agenticIntelligence" ;;
    *) cache="${XDG_CACHE_HOME:-$HOME/.cache}/agenticIntelligence" ;;
  esac

  if [ "${1:-}" != "--yes" ]; then
    echo "This removes agenticIntelligence and everything it recorded and learned. It cannot be undone."
    if ! { printf 'Type yes to continue: ' > /dev/tty && read -r answer < /dev/tty; } 2> /dev/null; then
      fail "nobody can answer here. Add --yes to uninstall without asking. Nothing was deleted."
    fi
    [ "$answer" = "yes" ] || fail "nothing was deleted."
  fi

  stop_everything
  remove_hooks
  stop_everything

  for name in analysis backups bin intelligence logs programs repository scores ui usage ignore.json session-project-mapping.json; do
    rm -rf "${data:?}/$name"
  done
  if [ -d "$data" ] && ! rmdir "$data" 2> /dev/null; then
    echo "$data was kept, because it has files that are not from agenticIntelligence."
  fi
  rm -rf "${cache:?}"
  rm -f "$program"
  echo "agenticIntelligence and all its data are gone."
}

data=""
program=""
cache=""
main "$@"
