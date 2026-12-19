"""Associate N commits with first-parent introductions and previous PR evidence."""
import collections
import hashlib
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


def history_decisions(n, w, merges):
    # The v0.2.29 ledger was integrated by this merge's second parent.
    local = "9e6c823b0f740303b3d052c610cc1987813dce03"
    ledger = "diagnostics/upstream-sync-20261215/UPSTREAM_PRS.json"
    git("merge-base", "--is-ancestor", local, n["local_baseline"])
    data = json.loads(subprocess.check_output(["git", "show", local + "^2:" + ledger], cwd=ROOT))
    start = git("rev-parse", data["baseline"])[0]
    end = git("rev-parse", data["upstream"])[0]
    if end != w["base"]:
        raise ValueError("Unexpected v0.2.29 boundary")
    graph = {}
    for line in git("rev-list", "--parents", start + ".." + end):
        sha, *parents = line.split()
        graph[sha] = parents
    owners = introductions(graph, end, start)
    by_merge = {x["sha"]: x for x in data["pull_requests"]}
    by_direct = {git("rev-parse", x["sha"])[0]: x for x in data["first_parent_non_merges"]}
    if set(owners.values()) != set(by_merge) | set(by_direct):
        raise ValueError("Incomplete v0.2.29 first-parent ledger")
    linked = {}
    for sha, record in by_merge.items():
        if sha not in merges:
            continue
        frozen = merges[sha]
        if record["pr"] not in frozen["pr"] or graph[sha][0] != frozen["first_parent"]:
            raise ValueError("PR mismatch " + sha)
        patch = subprocess.check_output(
            ["git", "diff", "--no-ext-diff", "--no-renames", "--binary", "--abbrev=10",
             graph[sha][0], sha, "--"], cwd=ROOT)
        if hashlib.sha256(patch).hexdigest() != frozen["net_diff_sha256"]:
            raise ValueError("PR patch mismatch " + sha)
        linked[sha] = dict(previous_merge=sha, previous_status=record["status"],
                           previous_ledger=ledger, integration_commit=local)
    return {k: linked[v] for k, v in owners.items() if v in linked}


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
    december = history_decisions(n, w, merges)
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
        elif sha in december:
            entry.update(kind="previous-pr-20261215", **december[sha])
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
