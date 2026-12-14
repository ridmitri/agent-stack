#!/usr/bin/env python3
"""Create task artifacts locally, publishing metadata before specification work."""

import argparse
import json
import os
import re
import time
from pathlib import Path
from urllib.parse import urlsplit

def title_slug(title):
    words = re.findall(r"[a-z0-9]+", title.lower())[:3]
    if not words:
        raise ValueError("Task title needs at least one letter or digit")
    return "_".join(words)


def workspace_root():
    configured = os.environ.get("WORKSPACE_PATH")
    if not configured:
        raise ValueError("Set WORKSPACE_PATH to an existing workspace directory")
    workspace = Path(configured).expanduser().resolve()
    if not workspace.is_dir():
        raise ValueError("WORKSPACE_PATH must name an existing directory")
    return workspace


def resolve_project(app_dir=None, out_dir=None):
    workspace = workspace_root()
    if out_dir:
        target = Path(out_dir).resolve()
        if target.parent.name != ".work":
            raise ValueError("--out-dir must be <project>/.work/<task-name>")
        project = target.parent.parent
    elif app_dir:
        project = (workspace / app_dir).resolve()
    else:
        project = Path.cwd().resolve()
        # Locate a repository root with local filesystem reads only.
        while project != workspace and workspace in project.parents:
            if (project / ".git").exists():
                break
            project = project.parent
    if workspace not in project.parents or not project.is_dir():
        raise ValueError("Supply --app-dir for an existing project inside the workspace")
    if "ignore" in project.relative_to(workspace).parts:
        raise ValueError("Folders named ignore must be ignored")
    return workspace, project


def validate_name(name):
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_-]*", name) or name == "ignore":
        raise ValueError("Task names must contain only letters, digits, underscores or hyphens")
    return name


def validate_jira_url(value):
    if value is None:
        return None
    parsed = urlsplit(value)
    if (parsed.scheme.lower() != "https" or not parsed.netloc or parsed.username
            or parsed.password or not re.search(r"(?:^|/)browse/[A-Z][A-Z0-9]*-\d+/?$", parsed.path)):
        raise ValueError("--jira requires a full HTTPS Jira browse URL")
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
    if re.fullmatch(r"(?:\d+|[A-Z][A-Z0-9]*-\d+)", title) and not (work / title).is_dir():
        raise ValueError("New task names need a descriptive suffix, e.g. ABC-123_fix_map or 001_fix_map")
    if re.match(r"^(?:\d+|[A-Z][A-Z0-9]*-\d+)(?:_|$)", title):
        return validate_name(title)
    slug = title_slug(title)
    ticker = project_ticker(project)
    numbers = []
    matches = []
    # Shallow scans only: active tasks and the archive influence numbering.
    for parent in (work, work / "main"):
        if not parent.is_dir():
            continue
        for entry in parent.iterdir():
            match = re.match(r"^(\d+)_(.+)$", entry.name)
            if ticker:
                ticker_match = re.match(
                    rf"^{re.escape(ticker)}-(\d+)_(.+)$", entry.name
                )
                if ticker_match:
                    match = ticker_match
            if entry.is_dir() and match:
                numbers.append(int(match[1]))
                if parent == work and match[2] == slug:
                    matches.append(entry.name)
    if len(matches) > 1:
        raise ValueError("Multiple tasks match this title; supply the exact task name")
    if matches:
        return matches[0]
    next_number = max(numbers, default=0) + 1
    prefix = f"{ticker}-" if ticker else ""
    return f"{prefix}{next_number:03d}_{slug}"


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


def initialize_metadata(project, name, workspace, jira_url=None, domain=None, started=None):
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
        template = Path(__file__).resolve().parent.parent / "references/.meta.template.yml"
        content = template.read_text(encoding="utf-8")
        values = {
            "<projectPath>": project.relative_to(workspace).as_posix(),
            "<taskName>": name,
            "<branchName>": name,
            "<domain>": domain,
            "<absoltePathToTaskFolder/.meta.taskId.yml>": str(meta.resolve()),
            "<absoltePathToTaskFolder>": str(folder.resolve()),
            "<absoltePathToProject>": str(project.resolve()),
        }
        values["<jira>"] = jira_url
        # Longer placeholders first so overlapping tokens cannot leave a suffix.
        for placeholder, value in sorted(values.items(), key=lambda item: len(item[0]), reverse=True):
            content = content.replace(placeholder, json.dumps(value))
        status = create_file(meta, content)
    elapsed = (time.monotonic() - started) * 1000 if started is not None else 0
    print(f"META_READY {meta} status={status} elapsed_ms={elapsed:.2f}", flush=True)
    return folder


def blank_spec(workspace, project, name, description=None):
    content = (f"# {name}\n\nWORKSPACE_PATH={workspace}\n"
               f"PROJECT_PATH={project.relative_to(workspace).as_posix()}\nTASK_NAME={name}\n")
    if description:
        content += f"\n## Description\n\n{description.strip()}\n"
    return content


def main():
    started = time.monotonic()
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--app-dir", help="Project path relative to the workspace, or absolute")
    parser.add_argument("--name", required=True, help="Exact prefixed name, or a short task title")
    parser.add_argument("--description", help="Requirements supplied by the user")
    parser.add_argument("--description-file", type=Path, help="Read supplied requirements after metadata is ready")
    parser.add_argument("--jira", help="Full Jira browse URL recorded in task metadata")
    parser.add_argument("--domain", help="Optional task domain; omitted domains remain null")
    args = parser.parse_args()
    try:
        workspace, project = resolve_project(args.app_dir)
        name = task_name(project, title=args.name)
        jira_url = validate_jira_url(args.jira.strip()) if args.jira else None
        folder = initialize_metadata(
            project, name, workspace, jira_url=jira_url, domain=args.domain, started=started)
        description = (args.description_file.read_text(encoding="utf-8")
                       if args.description_file else args.description)
        spec = folder / "spec.md"
        status = create_file(spec, blank_spec(workspace, project, name, description))
        print(f"SPEC_READY {spec} status={status}", flush=True)
    except (OSError, ValueError) as error:
        parser.exit(1, f"Task initialization failed: {error}\n")


if __name__ == "__main__":
    main()
