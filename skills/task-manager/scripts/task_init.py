#!/usr/bin/env python3
"""Create task artifacts locally, publishing metadata before specification work."""

import argparse
import json
import re
import time
from pathlib import Path
from urllib.parse import urlsplit

def title_slug(title):
    words = re.findall(r"[a-z0-9]+", title.lower())[:3]
    if not words:
        raise ValueError("Task title needs at least one letter or digit")
    return "_".join(words)


def resolve_project(workspace, app_dir):
    if app_dir is None and not (workspace / ".git").exists():
        raise ValueError("Supply --app-dir or run from the project root")
    project = (workspace / (app_dir or ".")).resolve()
    if not project.is_dir() or (project != workspace and workspace not in project.parents):
        raise ValueError("--app-dir must name an existing directory at or below the working directory")
    if "ignore" in project.relative_to(workspace).parts:
        raise ValueError("Folders named ignore must be ignored")
    return project


def validate_name(name):
    if not re.fullmatch(r"[A-Z][A-Z0-9]*-\d+_[A-Za-z0-9][A-Za-z0-9_-]*", name):
        raise ValueError("Use a ticket prefix and descriptive suffix, e.g. ABC-123_fix_map")
    return name


def validate_ticket_url(value):
    if value is None:
        return None
    parsed = urlsplit(value)
    if (parsed.scheme not in {"http", "https"} or not parsed.hostname
            or parsed.username is not None or any(char.isspace() for char in value)):
        raise ValueError("--ticket requires a full HTTP or HTTPS ticket URL")
    return value


def project_ticker(project):
    instructions = project / "AGENTS.md"
    if not instructions.is_file():
        return None

    declarations = []
    for line in instructions.read_text(encoding="utf-8").splitlines():
        match = re.match(
            r"^\s*(?:>\s*)?(?:[-*]\s*)?Ticker:\s*(?:\*\*)?([A-Z][A-Z0-9]*)(?:\*\*)?(?:\s*\..*)?\s*$",
            line,
        )
        if match:
            declarations.append(match.group(1))
        elif re.match(r"^\s*(?:>\s*)?(?:[-*]\s*)?Ticker:", line):
            raise ValueError(f"Invalid Ticker declaration in {instructions}")

    if len(set(declarations)) > 1:
        raise ValueError(f"Conflicting Ticker declarations in {instructions}")
    return declarations[0] if declarations else None


def task_name(project, title=None):
    if not title:
        raise ValueError("Supply --name with a task name or title")
    work = project / ".work"
    if re.match(r"^(?:\d+|[A-Z][A-Z0-9]*-\d+)(?:_|$)", title):
        return validate_name(title)
    slug = title_slug(title)
    ticker = project_ticker(project)
    if not ticker:
        raise ValueError("Supply an exact task name or declare a Ticker in the project's AGENTS.md")
    task_pattern = re.compile(rf"{re.escape(ticker)}-(\d+)_(.+)")
    numbers = []
    matches = []
    # Shallow scans only: active tasks and the archive influence numbering.
    for parent in (work, work / "main"):
        if not parent.is_dir():
            continue
        for entry in parent.iterdir():
            match = task_pattern.fullmatch(entry.name)
            if entry.is_dir() and match:
                numbers.append(int(match[1]))
                if parent == work and match[2] == slug:
                    matches.append(entry.name)
    if len(matches) > 1:
        raise ValueError("Multiple tasks match this title; supply the exact task name")
    if matches:
        return matches[0]
    next_number = max(numbers, default=0) + 1
    return f"{ticker}-{next_number:03d}_{slug}"


def create_file(path, content):
    if path.is_symlink():
        raise ValueError(f"Task artifacts must not be symbolic links: {path}")
    try:
        with path.open("x", encoding="utf-8") as stream:
            stream.write(content)
    except FileExistsError:
        return "preserved"
    return "created"


def validate_domain(domain):
    if domain is not None and (not isinstance(domain, str) or not domain.strip()):
        raise ValueError("--domain must be a nonempty string when supplied")
    return domain


def read_metadata_template():
    reference = Path(__file__).resolve().parent.parent / "references/orchestrator.md"
    opening, _, remainder = reference.read_text(encoding="utf-8").partition("\n")
    frontmatter, closing, _ = remainder.partition("\n---\n")
    template = frontmatter
    for marker in ("\nworkflow_templates:\n", "\nworkflow_patterns:\n"):
        if marker in template:
            template, _, _ = template.partition(marker)
            break
    if (opening != "---" or not closing
            or not template.startswith("task:\n") or "\nworkflow:\n" not in template):
        raise ValueError(f"Expected task and workflow in orchestrator frontmatter: {reference}")
    return template.rstrip() + "\n"


def initialize_metadata(project, name, workspace, ticket_url=None, domain=None, started=None):
    domain = validate_domain(domain)
    name = validate_name(name)
    folder = project / ".work" / name
    if folder.resolve().parent != (project / ".work").resolve():
        raise ValueError("Task folder must be directly under the project's .work directory")
    if workspace not in folder.resolve().parents:
        raise ValueError("Task folder must remain inside the workspace")
    folder.mkdir(parents=True, exist_ok=True)
    meta = folder / f".meta.{name}.yml"
    if meta.is_symlink():
        raise ValueError(f"Task artifacts must not be symbolic links: {meta}")
    if meta.exists():
        status = "preserved"
    else:
        content = read_metadata_template()
        values = {
            "<projectPath>": project.relative_to(workspace).as_posix(),
            "<taskName>": name,
            "<branchName>": name,
            "<domain>": domain,
            "<ticket>": ticket_url,
            "<absoltePathToTaskFolder/.meta.taskId.yml>": str(meta.resolve()),
            "<absoltePathToTaskFolder>": str(folder.resolve()),
            "<absoltePathToProject>": str(project.resolve()),
        }
        # Longer placeholders first so overlapping tokens cannot leave a suffix.
        for placeholder, value in sorted(values.items(), key=lambda item: len(item[0]), reverse=True):
            content = content.replace(placeholder, json.dumps(value))
        status = create_file(meta, content)
    elapsed = (time.monotonic() - started) * 1000 if started is not None else 0
    print(f"META_READY {meta} status={status} elapsed_ms={elapsed:.2f}", flush=True)
    return folder


def blank_spec(workspace, project, name, description=None):
    content = (f"# {name}\n\n- Workspace: `{workspace}`\n"
               f"- Project: `{project}`\n")
    if description:
        content += f"\n## Description\n\n{description.strip()}\n"
    return content


def main():
    started = time.monotonic()
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--app-dir", help="Project path at or below the working directory")
    parser.add_argument("--name", required=True, help="Exact prefixed name, or a short task title")
    parser.add_argument("--description", help="Requirements supplied by the user")
    parser.add_argument("--description-file", type=Path, help="Read supplied requirements after metadata is ready")
    parser.add_argument("--ticket", help="Full ticket or issue URL recorded in task metadata")
    parser.add_argument("--domain", help="Optional task domain; omitted domains remain null")
    args = parser.parse_args()
    try:
        workspace = Path.cwd().resolve()
        project = resolve_project(workspace, args.app_dir)
        name = task_name(project, title=args.name)
        ticket_url = validate_ticket_url(args.ticket)
        folder = initialize_metadata(
            project, name, workspace, ticket_url=ticket_url, domain=args.domain, started=started)
        description = (args.description_file.read_text(encoding="utf-8")
                       if args.description_file else args.description)
        spec = folder / "spec.md"
        status = create_file(spec, blank_spec(workspace, project, name, description))
        print(f"SPEC_READY {spec} status={status}", flush=True)
    except (OSError, ValueError) as error:
        parser.exit(1, f"Task initialization failed: {error}\n")


if __name__ == "__main__":
    main()
