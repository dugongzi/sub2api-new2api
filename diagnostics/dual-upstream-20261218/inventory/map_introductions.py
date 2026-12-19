"""Associate N commits with first-parent introductions and previous PR evidence."""
import collections
import json
import subprocess
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT).decode().splitlines()


def read(name):
    return json.loads((HERE.parent / name).read_bytes())


def introductions(graph, head, base):
    chain = []
    while head != base:
        chain.append(head)
        head = graph[head][0]
    owners = {}
    for merge in reversed(chain):
        stack = [merge]
        while stack:
            sha = stack.pop()
            if sha in owners or sha not in graph:
                continue
            owners[sha] = merge
            stack.extend(graph[sha])
    if owners.keys() != graph.keys():
        raise ValueError("Unreachable commits in source graph")
    return owners


def main():
    n = read("UPSTREAM_N.json")
    w = read("UPSTREAM_W.json")
    ledger = read("RESOLUTIONS.json")
    graph = {}
    for line in git("rev-list", "--parents", n["base"] + ".." + n["head"]):
        sha, *parents = line.split()
        graph[sha] = parents
    owners = introductions(graph, n["head"], n["base"])
    merges = {m["source_sha"]: m for m in n["pr_merges"]}
    evidence = {}
    for old in read("inventory/previous-pr-evidence.json"):
        sha = old["source_sha"]
        if not old["previous_hash_verified"] or old["net_diff_sha256"] != merges[sha]["net_diff_sha256"]:
            raise ValueError(sha)
        if not old["baseline_ancestor"] and not old["reverted_by"]:
            raise ValueError("No local evidence for " + sha)
        for member in git("rev-list", graph[sha][0] + ".." + sha):
            evidence[member] = sha
    previous = set(git("rev-list", w["base"]))
    decisions = {(r["source"], r["source_sha"], r["net_diff_sha256"]): r for r in ledger["resolutions"]}
    shared = {c["id"]: c for c in w["commits"]}
    rows = []
    for c in n["commits"]:
        sha = c["source_sha"]
        intro = owners[sha]
        entry = dict(source_sha=sha, net_diff_sha256=c["net_diff_sha256"],
                     introduced_by=intro, pr=merges.get(intro, {}).get("pr", []))
        ref = c
        if c["duplicate_of"]:
            ref = shared[c["duplicate_of"]]
            if ref["source_sha"] != sha and ref["net_diff_sha256"] != c["net_diff_sha256"]:
                raise ValueError("Unverified duplicate " + sha)
        decision = decisions.get((ref["source"], ref["source_sha"], ref["net_diff_sha256"]))
        if decision:
            entry.update(kind="shared" if ref is not c else "direct",
                         resolution=ref["id"], local_commit=decision.get("local_commit"))
        elif intro in merges and ("N", intro, merges[intro]["net_diff_sha256"]) in decisions:
            group = decisions["N", intro, merges[intro]["net_diff_sha256"]]
            entry.update(kind="merge-evidence", resolution="N:" + intro,
                         local_commit=group.get("local_commit"))
        elif sha in evidence:
            entry.update(kind="previous-pr", previous_merge=evidence[sha])
        elif sha in previous:
            entry.update(kind="previous-W-unreviewed")
        else:
            entry.update(kind="N-unreviewed")
        rows.append(entry)
    if {row["source_sha"] for row in rows} != {k for k, v in graph.items() if len(v) <= 1}:
        raise ValueError("Inventory and graph disagree")
    print(collections.Counter(r["kind"] for r in rows))
    (HERE / "n-introductions.json").write_bytes((json.dumps(rows, indent=2) + "\n").encode())


if __name__ == "__main__":
    main()
