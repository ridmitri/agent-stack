#!/bin/sh
set -eu

usage() {
  printf 'Usage: sh install.sh [destination]\nInstalls skills and agents into destination (default: ~/.agents).\n'
}

case "${1-}" in
  -h|--help) usage; exit 0 ;;
esac
if [ "$#" -gt 1 ] || { [ "$#" -eq 1 ] && [ -z "$1" ]; }; then
  usage >&2
  exit 2
fi

source_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
destination=${1:-"${HOME:?HOME must be set}/.agents"}
for kind in skills agents; do
  if [ ! -d "$source_dir/$kind" ]; then
    printf 'Missing source directory: %s\n' "$source_dir/$kind" >&2
    exit 1
  fi
done

for kind in skills agents; do
  mkdir -p -- "$destination/$kind"
  cp -R -- "$source_dir/$kind/." "$destination/$kind/"
done
printf 'Installed skills and agents into %s\n' "$destination"
