"""Verify previous PR decisions against both frozen patch serializations."""
import hashlib
import json
import subprocess
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
OUT = HERE.parent


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)


def digest(*args):
    return hashlib.sha256(git("diff", *args)).hexdigest()


def main():
    source = json.loads((OUT / "UPSTREAM_N.json").read_bytes())
    previous = ROOT / "diagnostics/upstream-sync-20261203/UPSTREAM_PRS.json"
    records = json.loads(previous.read_bytes())["items"]
    merges = {m["source_sha"]: m for m in source["pr_merges"]}
    rows = []
    for old in records:
        sha = old["sha"]
        if sha not in merges:
            continue
        m = merges[sha]
        parent = git("rev-parse", sha + "^1").decode().strip()
        if parent != m["first_parent"] or old["pr"] not in m["pr"]:
            raise ValueError(sha)
        current = digest("--no-ext-diff", "--no-renames", "--binary",
                         "--abbrev=10", parent, sha, "--")
        if current != m["net_diff_sha256"]:
            raise ValueError("N patch drift " + sha)
        historical = digest("--binary", "--abbrev=9", parent, sha)
        verified = historical == old["net_diff_sha256"]
        local = old.get("local_commit")
        if old["pr"] == 9085:
            # Follow-up recorded separately in docs/PORT_PROGRESS.md.
            local = "ce9e6679e6"
        reverted_by = None
        if old["pr"] == 7672:
            revert = "9494105c7e"
            paths = git("diff", "--name-only", parent, sha).decode().splitlines()
            if not paths or git("diff", parent, revert, "--", *paths):
                raise ValueError("Reverted paths differ")
            git("merge-base", "--is-ancestor", revert, source["head"])
            reverted_by = git("rev-parse", revert).decode().strip()
        ancestor = False
        if local:
            ancestor = subprocess.run(
                ["git", "merge-base", "--is-ancestor", local, source["local_baseline"]],
                cwd=ROOT, stderr=subprocess.DEVNULL).returncode == 0
        rows.append(dict(pr=old["pr"], source_sha=sha, net_diff_sha256=current,
                         previous_hash=old["net_diff_sha256"], previous_hash_verified=verified,
                         previous_status=old["status"], local_commit=local,
                         baseline_ancestor=ancestor, reverted_by=reverted_by, capability_complete=False))
    target = HERE / "previous-pr-evidence.json"
    target.write_bytes((json.dumps(rows, ensure_ascii=False, indent=2) + "\n").encode())
    print("overlap", len(rows), "verified", sum(x["previous_hash_verified"] for x in rows),
          "ancestors", sum(x["baseline_ancestor"] for x in rows))


if __name__ == "__main__":
    main()
