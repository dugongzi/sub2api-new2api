"""Check frozen source references and correlate upstream regression names with local runs."""
import collections
import json
from pathlib import Path
import re
import subprocess

HERE = Path(__file__).resolve().parent
D = HERE.parent
ROOT = D.parents[1]


def read(path):
    return json.loads((D / path).read_bytes())


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)


def log(name):
    data = (D / name).read_bytes()
    return data.decode("utf-16" if data.startswith(b"\xff\xfe") else "utf-8", "replace")


def main():
    decisions = read("RESOLUTIONS.json")["resolutions"]
    sources = {key: read(f"UPSTREAM_{key}.json") for key in ("W", "N")}
    index = {(key, row["source_sha"]): row for key, src in sources.items()
             for row in src["commits"] + src["pr_merges"]}
    by_id = {}
    ancestors = set(git("rev-list", "HEAD").decode().splitlines())
    for row in decisions:
        key = row["source"], row["source_sha"]
        if key in by_id or index[key]["net_diff_sha256"] != row["net_diff_sha256"]:
            raise ValueError(f"Duplicate or hash mismatch: {key}")
        by_id[key] = row
        for ref in [row.get("local_commit"), *row.get("additional_commits", [])]:
            if ref and ref not in ancestors:
                raise ValueError(f"Missing local ancestor: {key} {ref}")
    rows = read("inventory/n-introductions.json")
    expected = {c["source_sha"] for c in sources["N"]["commits"]}
    if len(rows) != len(expected) or {r["source_sha"] for r in rows} != expected:
        raise ValueError("N coverage mismatch")
    if any(r["kind"].endswith("unreviewed") for r in rows):
        raise ValueError("Missing source assignment")
    print("source assignments", collections.Counter(r["kind"] for r in rows))
    passed = set()
    for name in ("unit-proof-163.log", "ffmpeg-160.log"):
        output = log(name)
        if re.search(r"^(?:--- FAIL:|FAIL\b)", output, re.M):
            raise ValueError(f"Failed suite: {name}")
        passed.update(re.findall(r"^--- PASS: (Test\w+)", output, re.M))
    equivalents = {
        "TestGatewayCodexModels_NonOpenAIGroupsUseMappedModels": [
            "TestBuildCodexModelsManifestForGroupUsesAnthropicClaudeImageCapabilities"],
        "TestOpenAIResponsesUsageReportsConfigurationUpdateEffort": [
            "TestCanonicalRequestedReasoningEffortPrefersLatestConfigurationUpdate",
            "TestForwardedReasoningEffortFromConfigurationUpdates",
            "TestUsageLogFromService_UsersSeeRequestedReasoningEffortOnly",
            "TestBindRequestedReasoningEffortCapturesValueBeforePolicyRewrite"],
        "TestGetOpenAICodexClientVersionPriority": [
            "TestOpenAICodexClientVersionPrecedenceAndInvalidation", "TestCodexVersionFloorPreservesManualOverride"],
        "TestGetOpenAICodexCanonicalUserAgentOutboundIdentity": [
            "TestCodexUAConfiguredDesktopPreservesBothVersions",
            "TestCodexUAClearSettingRestoresSynchronizedDefault",
            "TestCodexUAInvalidSettingPreservesSynchronizedVersion"],
    }
    evidence = []
    for c in sources["W"]["commits"]:
        sha = c["source_sha"]
        decision = by_id["W", sha]
        patch = git("diff", c["parent_sha"], sha, "--", "backend/**/*_test.go")
        added = sorted(set(re.findall(r"^\+func (Test\w+)\(", patch.decode("utf8", "replace"), re.M)))
        # The later frozen W revision deliberately reverses the cleanup expectation.
        names = ["TestSessionCloseDetachesFromCallerCancellation"
                 if name == "TestSessionClosePropagatesCancellation" else name for name in added]
        # Hunk headings may point to the function preceding an insertion.
        # Compare actual test bodies, not headings, before looking for a run.
        changed = []
        def declarations(ref, path):
            raw = subprocess.run(["git", "show", ref + ":" + path], cwd=ROOT,
                                 capture_output=True).stdout.decode("utf8", "replace")
            return dict(re.findall(r"^func (Test\w+)(\(.*?^\})", raw, re.M | re.S))
        for path in c["changed_paths"]:
            if path.endswith("_test.go"):
                prior = declarations(c["parent_sha"], path)
                for name, body in declarations(sha, path).items():
                    if name in prior and prior[name] != body:
                        changed.append(name)
        names = sorted(set(names + changed))
        local_checks = {name: equivalents[name] for name in names if name in equivalents}
        missing = sorted(set(names) - passed - local_checks.keys())
        for group in local_checks.values():
            missing.extend(sorted(set(group) - passed))
        evidence.append(dict(source_sha=sha, local_commit=decision["local_commit"],
                             added=added, changed=changed, local_checks=local_checks, matched=[n for n in names if n in passed], missing=missing))
        if missing:
            raise ValueError(f"Missing local regression: {sha} {missing}")
    (HERE / "w-regressions.json").write_bytes((json.dumps(evidence, indent=2) + "\n").encode())
    print("verified resolutions", len(by_id), "W entries", len(evidence),
          "matched test references", sum(len(r["matched"]) for r in evidence))
    print("Name matches alone do not certify semantic equivalence.")


if __name__ == "__main__":
    main()
