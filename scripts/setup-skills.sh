#!/bin/sh
set -eu

if [ "$#" -gt 1 ]; then
    printf 'Usage: %s [project-root]\n' "$0" >&2
    exit 2
fi

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd -P)
project_root=$(CDPATH= cd -- "${1:-$repo_root}" && pwd -P)
agents_dir="$project_root/.agents"
skills_dir="$agents_dir/skills"

for path in "$agents_dir" "$skills_dir"; do
    if [ -L "$path" ]; then
        printf 'Skill setup requires a project-local directory: %s\n' "$path" >&2
        exit 1
    fi
done

mkdir -p "$skills_dir"
staging=$(mktemp -d "$agents_dir/.setup-skills.XXXXXX")
pending_install=
trap 'rm -rf "$staging"; if [ -n "$pending_install" ]; then rm -rf "$pending_install"; fi' EXIT
trap 'exit 1' HUP INT TERM

for source in "$repo_root"/skills/*; do
    [ -f "$source/SKILL.md" ] || continue
    cp -RPp "$source" "$staging/"
done
find "$staging" \( -name .DS_Store -o -name __pycache__ \) -prune -exec rm -rf {} +

same_bundle() {
    [ -d "$2" ] && [ ! -L "$2" ] && diff -r "$1" "$2" >/dev/null
}

for bundle in "$staging"/*; do
    if [ ! -f "$bundle/SKILL.md" ]; then
        printf 'No skill bundles found in %s/skills\n' "$repo_root" >&2
        exit 1
    fi

    destination="$skills_dir/${bundle##*/}"
    if { [ -e "$destination" ] || [ -L "$destination" ]; } && ! same_bundle "$bundle" "$destination"; then
        printf 'Skill already exists with different contents: %s\n' "$destination" >&2
        exit 1
    fi
done

for bundle in "$staging"/*; do
    destination="$skills_dir/${bundle##*/}"
    if same_bundle "$bundle" "$destination"; then
        printf 'Already installed %s\n' "${bundle##*/}"
        continue
    fi

    mkdir "$destination"
    pending_install="$destination"
    cp -RPp "$bundle/." "$destination/"
    pending_install=
    printf 'Installed %s\n' "${bundle##*/}"
done
