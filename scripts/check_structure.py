import subprocess
import sys

PNG_ALLOWED_PREFIXES = ("assets/", "lib/dashboard/assets/")
PLANS_PREFIX = "docs/plans/"
PLANS_ARCHIVE_PREFIX = "docs/plans/archive/"
PLAYWRIGHT_PREFIX = ".playwright-mcp/"


def violations(paths: list[str]) -> list[str]:
    found = []
    for path in paths:
        if path.startswith(PLAYWRIGHT_PREFIX):
            found.append(f"playwright tracked: {path}")
        lower = path.lower()
        if lower.endswith(".png") and not path.startswith(PNG_ALLOWED_PREFIXES):
            found.append(f"png outside assets: {path}")
        if (
            path.startswith(PLANS_PREFIX)
            and lower.endswith(".json")
            and not path.startswith(PLANS_ARCHIVE_PREFIX)
        ):
            found.append(f"plans json: {path}")
    return found


def main() -> int:
    out = subprocess.run(
        ["git", "ls-files"], capture_output=True, text=True, check=True
    )
    found = violations(out.stdout.splitlines())
    for line in found:
        print(line)
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main())
