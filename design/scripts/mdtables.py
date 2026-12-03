"""Aligns the pipe tables of Markdown, leaving everything else as it is.

Run: python design/scripts/mdtables.py <file.md>...
"""

import re
import sys

PIPE = re.compile(r"(?<!\\)\|")
DASHES = re.compile(r":?-+:?")
FENCE = re.compile(r"^\s*(`{3,}|~{3,})")
PREFIX = re.compile(r"^[\s>]*")


def cells(line):
    """The cells of a row, or None when the line is not one."""
    body = line[len(PREFIX.match(line).group()):].rstrip()
    if len(body) < 2 or not body.startswith("|") or not body.endswith("|") or body.endswith("\\|"):
        return None
    return [c.strip() for c in PIPE.split(body)[1:-1]]


def is_delimiter(row):
    return bool(row) and all(DASHES.fullmatch(c) for c in row)


def pad(text, width, mark):
    left, right = mark.startswith(":"), mark.endswith(":")
    if left and right:
        return text.center(width)
    return text.rjust(width) if right else text.ljust(width)


def rule(width, mark):
    left, right = mark.startswith(":"), mark.endswith(":")
    return (":" if left else "-") + "-" * width + (":" if right else "-")


def table(prefix, rows):
    marks = rows[1]
    if any(len(r) != len(marks) for r in rows):
        raise ValueError("a row's cells differ in number from the header's: " + repr(rows[0]))
    widths = [max(1, *(len(r[i]) for j, r in enumerate(rows) if j != 1)) for i in range(len(marks))]
    out = []
    for j, row in enumerate(rows):
        if j == 1:
            out.append(prefix + "|" + "|".join(map(rule, widths, marks)) + "|")
        else:
            out.append(prefix + "| " + " | ".join(map(pad, row, widths, marks)) + " |")
    return out


def align(text):
    """The text with every table outside code fences aligned."""
    lines = text.split("\n")
    out, fence, i = [], "", 0
    while i < len(lines):
        line = lines[i]
        found = FENCE.match(line)
        if found:
            mark = found.group(1)
            if not fence:
                fence = mark
            elif mark.startswith(fence):
                fence = ""
        head = None if fence else cells(line)
        if head is None or i + 1 >= len(lines) or not is_delimiter(cells(lines[i + 1])):
            out.append(line)
            i += 1
            continue
        end = i + 2
        while end < len(lines) and cells(lines[end]) is not None:
            end += 1
        out += table(PREFIX.match(line).group(), [cells(x) for x in lines[i:end]])
        i = end
    return "\n".join(out)


def main(paths):
    for path in paths:
        with open(path, encoding="utf-8", newline="") as f:
            old = f.read()
        try:
            new = align(old)
        except ValueError as e:
            print(path, e)
            continue
        if new != old:
            with open(path, "w", encoding="utf-8", newline="") as f:
                f.write(new)


if __name__ == "__main__":
    main(sys.argv[1:])
