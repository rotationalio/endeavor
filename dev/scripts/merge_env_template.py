#!/usr/bin/env python3
"""Merge the project environment template into a local environment file.

Existing values take precedence over template values. New template settings are
added, and active local settings absent from the template are kept at the end.
Before writing, the script saves a timestamped backup under the repository's
ignored `tmp/` directory. It never prints environment values.

Usage from any working directory::

    python3 dev/scripts/merge_env_template.py
    python3 dev/scripts/merge_env_template.py --help
    python3 dev/scripts/merge_env_template.py --env .env.local
    python3 dev/scripts/merge_env_template.py --template .env.template --env .env.local

By default, the script uses the repository's .env.template and .env files.
Explicit paths are resolved relative to the current working directory.
"""

from __future__ import annotations

import argparse
import os
import re
import shutil
import stat
import tempfile
from datetime import datetime
from pathlib import Path

ASSIGNMENT = re.compile(r"^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=")
COMMENTED_ASSIGNMENT = re.compile(r"^\s*#\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=")


def assignment_name(line: str) -> str | None:
    """Return the environment key assigned on a line, if any."""
    match = ASSIGNMENT.match(line)
    return match.group(1) if match else None


def template_assignment_name(line: str) -> str | None:
    """Return an active or commented environment key in the template."""
    match = ASSIGNMENT.match(line) or COMMENTED_ASSIGNMENT.match(line)
    return match.group(1) if match else None


def backup_path(root: Path, env_path: Path) -> Path:
    """Choose a unique, timestamped backup path in the repository's tmp directory."""
    backup_dir = root / "tmp"
    backup_dir.mkdir(parents=True, exist_ok=True)
    timestamp = datetime.now().strftime("%Y%m%d-%H%M%S")
    base = backup_dir / f"{env_path.name}.backup-{timestamp}"
    candidate = base
    index = 1
    while candidate.exists():
        candidate = backup_dir / f"{base.name}-{index}"
        index += 1
    return candidate


def merge(template_path: Path, env_path: Path) -> tuple[Path, int, int]:
    """Merge template entries, retaining existing values and unknown settings."""
    if not template_path.is_file():
        raise FileNotFoundError(f"template not found: {template_path}")
    if not env_path.is_file():
        raise FileNotFoundError(f"environment file not found: {env_path}")

    template_lines = template_path.read_text(encoding="utf-8").splitlines()
    env_lines = env_path.read_text(encoding="utf-8").splitlines()

    # Use the last existing assignment for each key, matching common dotenv
    # behavior when a key is assigned more than once.
    existing_values: dict[str, str] = {}
    for line in env_lines:
        key = assignment_name(line)
        if key is not None:
            existing_values[key] = line

    template_keys = {
        key
        for line in template_lines
        if (key := template_assignment_name(line)) is not None
    }

    merged_lines: list[str] = []
    applied_keys: set[str] = set()
    for line in template_lines:
        key = template_assignment_name(line)
        if key in existing_values and key not in applied_keys:
            merged_lines.append(existing_values[key])
            applied_keys.add(key)
        else:
            merged_lines.append(line)

    custom_lines = [
        line
        for line in env_lines
        if (key := assignment_name(line)) is not None and key not in template_keys
    ]
    if custom_lines:
        if merged_lines and merged_lines[-1] != "":
            merged_lines.append("")
        merged_lines.extend(["# Existing local settings not listed in .env.template."])
        merged_lines.extend(custom_lines)

    # Save the original before replacing it. The backup remains available even
    # if writing or replacing the merged file fails.
    root = Path(__file__).resolve().parents[2]
    backup = backup_path(root, env_path)
    shutil.copy2(env_path, backup)

    mode = stat.S_IMODE(env_path.stat().st_mode)
    temporary_path: Path | None = None
    try:
        with tempfile.NamedTemporaryFile(
            mode="w",
            encoding="utf-8",
            newline="\n",
            dir=env_path.parent,
            prefix=f".{env_path.name}.",
            suffix=".tmp",
            delete=False,
        ) as temporary:
            temporary_path = Path(temporary.name)
            temporary.write("\n".join(merged_lines) + "\n")
        os.chmod(temporary_path, mode)
        os.replace(temporary_path, env_path)
    finally:
        if temporary_path is not None and temporary_path.exists():
            temporary_path.unlink()

    return backup, len(applied_keys), len(custom_lines)


def main() -> int:
    """Parse paths, merge files, and report the backup without showing values."""
    root = Path(__file__).resolve().parents[2]
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--template", type=Path, default=root / ".env.template")
    parser.add_argument("--env", type=Path, default=root / ".env")
    args = parser.parse_args()

    try:
        backup, merged_count, custom_count = merge(args.template, args.env)
    except (OSError, UnicodeError) as err:
        parser.error(str(err))

    print(f"Merged template into {args.env}")
    print(f"Backup saved to {backup}")
    print(f"Preserved existing values for {merged_count} template keys")
    print(f"Preserved {custom_count} custom assignment(s) not in the template")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
