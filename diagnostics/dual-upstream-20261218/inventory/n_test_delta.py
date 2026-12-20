"""List test-name differences for triage. A name difference is not a failed test."""
import collections
import json
from pathlib import Path
import re
import subprocess

D = Path(__file__).resolve().parents[1]
N = json.loads((D / "UPSTREAM_N.json").read_bytes())


def tests(ref):
    data = subprocess.check_output(["git", "grep", "-h", "func Test", ref, "--", "backend/**/*_test.go"], cwd=D.parents[1])
    return set(re.findall(rb"func (Test\w+)\(", data))


def main():
    missing = tests(N["head"]) - tests(N["base"]) - tests("HEAD")
    files = collections.defaultdict(list)
    data = subprocess.check_output(["git", "grep", "-n", "func Test", N["head"], "--", "backend/**/*_test.go"], cwd=D.parents[1])
    for line in data.decode("utf-8", "replace").splitlines():
        match = re.search(r"func (Test\w+)\(", line)
        if match and match[1].encode() in missing:
            files[line.split(":")[1]].append(match[1])
    (D / "n-test-delta.json").write_bytes((json.dumps(files, indent=2) + "\n").encode())
    print("Unique upstream-only test names", len(missing), "files", len(files))


if __name__ == "__main__":
    main()
