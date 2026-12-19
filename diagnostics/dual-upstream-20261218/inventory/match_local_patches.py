"""Match exact binary patches without inferring current feature parity."""
from collections import defaultdict
from hashlib import sha256
import json
from pathlib import Path
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)


def patch(parent, commit):
    return git("diff", "--no-ext-diff", "--no-renames", "--binary", "--abbrev=10",
               parent, commit, "--")


def main():
    n = json.loads((HERE.parent / "UPSTREAM_N.json").read_bytes())
    start = json.loads((HERE / "n-history-mapping.json").read_bytes())["old_merged_source"]
    end = n["local_baseline"]
    git("merge-base", "--is-ancestor", start, end)
    candidates = defaultdict(list)
    for c in n["commits"]:
        if c["changed_paths"] and not c["duplicate_of"]:
            candidates[c["net_diff_sha256"]].append(c)
    matches = []
    for line in git("rev-list", "--parents", "--no-merges", start + ".." + end).splitlines():
        sha, parent = line.decode().split()
        data = patch(parent, sha)
        for c in candidates.get(sha256(data).hexdigest(), []):
            if patch(c["parent_sha"], c["source_sha"]) != data:
                raise ValueError(c["source_sha"])
            matches.append(dict(source_sha=c["source_sha"], local_commit=sha,
                                net_diff_sha256=c["net_diff_sha256"]))
    matches.sort(key=lambda x: (x["source_sha"], x["local_commit"]))
    (HERE / "n-local-patches.json").write_bytes((json.dumps(matches, indent=2) + "\n").encode())
    print("Verified local patch pairs", len(matches))


if __name__ == "__main__":
    main()
