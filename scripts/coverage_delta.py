#!/usr/bin/env python3
"""Summarize coverage for changed executable Go lines from a cover profile."""

import argparse
import re
from pathlib import Path

HUNK = re.compile(r"@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@")
PROFILE = re.compile(r"^(.*):(\d+)\.\d+,(\d+)\.\d+ \d+ (\d+)$")


def changed_lines(diff_text):
    """Return added Go source line numbers grouped by repository path."""
    result = {}
    path = None
    line = None
    for entry in diff_text.splitlines():
        if entry.startswith("+++ b/"):
            path = entry[6:]
            if not path.endswith(".go"):
                path = None
        elif entry.startswith("@@") and path:
            match = HUNK.search(entry)
            if match:
                line = int(match.group(1))
        elif path and line is not None and entry.startswith("+") and not entry.startswith("+++"):
            result.setdefault(path, set()).add(line)
            line += 1
        elif path and line is not None and entry.startswith(" "):
            line += 1
    return result


def summarize(profile_text, changed):
    """Count changed executable lines covered by any overlapping profile block."""
    executable = {}
    covered = {}
    for entry in profile_text.splitlines()[1:]:
        match = PROFILE.match(entry)
        if not match:
            continue
        path, start, end, count = match.groups()
        path = path.replace("\\", "/")
        start, end = int(start), int(end)
        changed_path = next(
            (candidate for candidate in changed if path.endswith("/" + candidate) or path == candidate),
            None,
        )
        for line in changed.get(changed_path, ()):
            if start <= line <= end:
                executable.setdefault(path, set()).add(line)
                if int(count) > 0:
                    covered.setdefault(path, set()).add(line)
    total = sum(map(len, executable.values()))
    hits = sum(map(len, covered.values()))
    return hits, total, executable, covered


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--profile", required=True)
    parser.add_argument("--diff", required=True)
    parser.add_argument("--output", required=True)
    args = parser.parse_args()
    hits, total, executable, covered = summarize(
        Path(args.profile).read_text(encoding="utf-8"),
        changed_lines(Path(args.diff).read_text(encoding="utf-8")),
    )
    lines = ["# Changed executable Go line coverage", ""]
    if total:
        lines.extend([f"Covered: {hits}/{total} changed executable lines ({hits / total:.1%}).", ""])
        lines.append("| File | Covered | Executable changed lines |")
        lines.append("| --- | ---: | ---: |")
        for path in sorted(executable):
            lines.append(f"| `{path}` | {len(covered.get(path, ()))} | {len(executable[path])} |")
    else:
        lines.append("No changed executable Go lines were found in the supplied diff and profile.")
    lines.append("")
    lines.append("This is descriptive output; it has no minimum or failure threshold.")
    Path(args.output).write_text("\n".join(lines), encoding="utf-8")


if __name__ == "__main__":
    main()
