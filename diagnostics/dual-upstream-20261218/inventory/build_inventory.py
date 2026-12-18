"""Rebuild frozen, conservative dual-source inventories without editing Git state."""
import hashlib
import json
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[3]
OUT = Path(__file__).resolve().parents[1]
L = "c0c7121fcda033db5e46a84cc825c13395de5aa7"
W = "bbdd6de93857a7c3c1a678488f9a963ba4406896"
N = "bf5be384a8fe050be86a554b4c9f37468a96f8cc"
OLD_N = "5e97bf0d0e3359df264d9df04ec0b8274b0fd965"
NEW_N = "5ebba7c028831eb5cbd3d3eedea2ad5464ac266e"

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)

def line(*args):
    return git(*args).decode("utf-8", "replace").strip()

def write(name, obj):
    (OUT / name).write_text(json.dumps(obj, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

def files_at(ref):
    return set(line("ls-tree", "-r", "--name-only", ref).splitlines())

def inventory(source, base, head):
    rows = []
    commits = line("rev-list", "--reverse", "--no-merges", base + ".." + head).splitlines()
    for sha in commits:
        parent = line("rev-parse", sha + "^")
        title = line("show", "-s", "--format=%s", sha)
        patch = git("diff", "--no-ext-diff", "--no-renames", "--binary", parent, sha, "--")
        names = line("diff", "--no-renames", "--name-only", parent, sha).splitlines()
        matches = re.findall(r"#(\d+)", title)
        rows.append(dict(id=source + ":" + sha, source=source, source_sha=sha,
                         parent_sha=parent, pr=[int(x) for x in matches], title=title,
                         net_diff_sha256=hashlib.sha256(patch).hexdigest(),
                         diff_command=f"git diff --no-ext-diff --no-renames --binary {parent} {sha} --",
                         changed_paths=names, duplicate_of=None, local_owner=[],
                         decision="pending", reason="Source inventory only. Semantic coverage and tests have not been verified.",
                         diff_review_closed=False, capability_complete=False,
                         tests=[], evidence=[], local_commit=None))
    merges = []
    for sha in line("rev-list", "--reverse", "--merges", base + ".." + head).splitlines():
        title = line("show", "-s", "--format=%s", sha)
        if "Merge pull request #" not in title:
            continue
        parent = line("rev-parse", sha + "^1")
        patch = git("diff", "--no-ext-diff", "--no-renames", "--binary", parent, sha, "--")
        merges.append(dict(source_sha=sha, first_parent=parent, title=title,
                           pr=[int(x) for x in re.findall(r"#(\d+)", title)],
                           net_diff_sha256=hashlib.sha256(patch).hexdigest(),
                           diff_command=f"git diff --no-ext-diff --no-renames --binary {parent} {sha} --"))
    return dict(source=source, local_baseline=L, base=base, head=head,
                status="inventory-pending-semantic-review", commits=rows, pr_merges=merges)

def main():
    OUT.mkdir(parents=True, exist_ok=True)
    delta = git("diff", "--no-renames", "--name-status", OLD_N, NEW_N)
    lines = delta.decode("utf-8").splitlines()
    assert lines and all(x.startswith("D\t") for x in lines), "History mapping changed beyond file removal"
    assert subprocess.run(["git", "merge-base", "--is-ancestor", OLD_N, L], cwd=ROOT).returncode == 0
    assert subprocess.run(["git", "merge-base", "--is-ancestor", NEW_N, N], cwd=ROOT).returncode == 0
    (OUT / "inventory" / "n-history-mapping-deletions.tsv").write_bytes(delta)
    write("inventory/n-history-mapping.json", dict(old_merged_source=OLD_N,
          rewritten_source=NEW_N, old_source_is_local_ancestor=True,
          rewritten_source_is_frozen_n_ancestor=True, removed_paths=len(lines),
          modified_or_added_paths=0, name_status_sha256=hashlib.sha256(delta).hexdigest(),
          conclusion="All paths retained in rewritten source have identical blobs. Removed paths remain subject to review if relevant.",
          unknown_reference="56cc05d2ff16e5d234dc708b3a85d311c90f0ee2 from historical documents is unavailable in current object database"))
    w = inventory("W", line("rev-parse", "b0d971761"), W)
    n = inventory("N", NEW_N, N)
    w_by_sha = {x["source_sha"]: x for x in w["commits"]}
    w_by_hash = {x["net_diff_sha256"]: x for x in w["commits"]}
    for item in n["commits"]:
        match = w_by_sha.get(item["source_sha"]) or w_by_hash.get(item["net_diff_sha256"])
        if match:
            item["duplicate_of"] = match["id"]
            item["reason"] = "Identical source commit or exact patch hash shared with W. Local semantic coverage remains pending."
    write("UPSTREAM_W.json", w)
    write("UPSTREAM_N.json", n)
    # Preserve human review evidence when rebuilding the same frozen inventory.
    if not (OUT / "RESOLUTIONS.json").exists():
        write("RESOLUTIONS.json", dict(local_baseline=L, w_head=W, n_head=N,
              status="pending", capability_complete=False,
              ordinary_w_commits=len(w["commits"]), ordinary_n_commits=len(n["commits"]),
              exact_shared_commits=sum(x["duplicate_of"] is not None for x in n["commits"]),
              resolutions=[],
              notes=["No inventoried item is marked implemented by this script.",
                     "Historical W/local adaptation ledgers must be compared during semantic review.",
                     "A commit title or matching path alone is insufficient evidence of local coverage."]))
    print(json.dumps(dict(w=len(w["commits"]), n=len(n["commits"]),
                         duplicates=sum(x["duplicate_of"] is not None for x in n["commits"]))))

if __name__ == "__main__":
    main()
