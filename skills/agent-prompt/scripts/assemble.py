"""Print the agent-prompt skill's guardrails, and for a review its review block, with every placeholder filled.

usage: python3 .claude/skills/agent-prompt/scripts/assemble.py --set NAME=VALUE [--set NAME=VALUE ...] [--review]

Run it from the repository root by the path where the skill is installed, and paste what it prints into the prompt
unchanged. It reads guardrails.md and, with --review, review-block.md from the skill's folder, replaces each {NAME}
with its value, and prints the result.
It exits 2 without printing anything when a placeholder in the printed text has no value or an empty one, when
--set names a placeholder neither file uses or names one twice, or when a value itself holds a {NAME}. It writes no
file and needs no network.
"""
import argparse
import re
import sys
from pathlib import Path

SKILL = Path(__file__).resolve().parent.parent
PLACEHOLDER = re.compile(r"\{([A-Z][A-Z0-9_]*)\}")


def read(name):
    text = (SKILL / name).read_text(encoding="utf-8")
    return text.replace("\r\n", "\n").rstrip("\n") + "\n"


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--set", action="append", default=[], metavar="NAME=VALUE",
                        help="a placeholder's name, without braces, and its value")
    parser.add_argument("--review", action="store_true", help="add the review block, for a review or an audit")
    args = parser.parse_args(argv)

    values = {}
    for item in args.set:
        name, sep, value = item.partition("=")
        if not sep or not name:
            print(f"error: --set needs NAME=VALUE, got {item!r}", file=sys.stderr)
            return 2
        if name in values:
            print(f"error: --set {name} given twice; give each name once", file=sys.stderr)
            return 2
        values[name] = value

    guard, review = read("guardrails.md"), read("review-block.md")
    parts = [guard, review] if args.review else [guard]
    used = sorted({m for part in parts for m in PLACEHOLDER.findall(part)})
    known = set(PLACEHOLDER.findall(guard + review))

    problems = []
    for name in used:
        if values.get(name, "") == "":
            problems.append(f"{{{name}}} has no value: pass --set {name}=...")
    for name in sorted(values):
        if name not in known:
            problems.append(f"{{{name}}} is not a placeholder in guardrails.md or review-block.md")
        elif PLACEHOLDER.search(values[name]):
            problems.append(f"the value of {name} holds a placeholder: {PLACEHOLDER.search(values[name]).group(0)}")
    if problems:
        print("error: nothing printed.\n" + "\n".join(problems), file=sys.stderr)
        return 2

    def fill(match):
        return values[match.group(1)]

    text = "\n".join(PLACEHOLDER.sub(fill, part) for part in parts)
    sys.stdout.buffer.write(text.encode("utf-8"))
    return 0


if __name__ == "__main__":
    sys.exit(main())
