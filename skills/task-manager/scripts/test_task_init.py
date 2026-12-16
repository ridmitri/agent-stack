#!/usr/bin/env python3
"""Regression checks for local task initialization."""

import importlib.util
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent / "task_init.py"


def load_task_init():
    spec = importlib.util.spec_from_file_location("task_init", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class TaskInitTests(unittest.TestCase):
    def test_metadata_template_uses_current_orchestrator_frontmatter(self):
        template = load_task_init().read_metadata_template()
        self.assertTrue(template.startswith("task:\n"))
        self.assertIn("\nworkflow:\n", template)
        self.assertNotIn("\nworkflow_templates:\n", template)
        self.assertNotIn("\nworkflow_patterns:\n", template)

    def test_cli_writes_meta_and_spec(self):
        with tempfile.TemporaryDirectory() as raw:
            workspace = Path(raw)
            project = workspace / "sample"
            project.mkdir()
            (project / "AGENTS.md").write_text(
                "# Sample\n\n> Ticker: **TST**. Use the ticker as a prefix.\n",
                encoding="utf-8",
            )
            result = subprocess.run(
                [
                    sys.executable,
                    str(SCRIPT),
                    "--app-dir",
                    "sample",
                    "--name",
                    "fix the init",
                    "--domain",
                    "developer-tooling",
                    "--description",
                    "complete setup",
                ],
                cwd=workspace,
                capture_output=True,
                text=True,
                check=False,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn("META_READY", result.stdout)
            self.assertIn("SPEC_READY", result.stdout)
            folder = project / ".work" / "TST-001_fix_the_init"
            meta = (folder / ".meta.TST-001_fix_the_init.yml").read_text(encoding="utf-8")
            spec = (folder / "spec.md").read_text(encoding="utf-8")
            self.assertIn("taskName: \"TST-001_fix_the_init\"", meta)
            self.assertIn("domain: \"developer-tooling\"", meta)
            self.assertIn("\nworkflow:\n", meta)
            self.assertNotIn("\nworkflow_templates:\n", meta)
            self.assertIn("# TST-001_fix_the_init", spec)
            self.assertIn("complete setup", spec)


if __name__ == "__main__":
    unittest.main()
