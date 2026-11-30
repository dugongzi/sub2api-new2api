import { describe, expect, it } from "vitest";

import {
  createReasoningEffortMappingRow,
  normalizeReasoningEffortForPlatform,
  normalizeReasoningEffortOverLimit,
  normalizeReasoningEffortTargetForPlatform,
  reasoningEffortMappingDeny,
  reasoningEffortMappingGlobal,
  reasoningEffortMappingNone,
  reasoningEffortMappingSourceOptionsForPlatform,
  reasoningEffortOverLimitDeny,
  reasoningEffortOverLimitDowngrade,
  reasoningEffortTargetOptionsForPlatform,
  reasoningEffortMappingsToAPI,
  reasoningEffortMappingsToRows,
  reasoningEffortOptionsForPlatform,
  supportsReasoningEffortPolicyPlatform,
  validateReasoningEffortMappings,
} from "../presentation/groupsReasoningEffort";

describe("groupsReasoningEffort", () => {
  it("provides platform-appropriate choices for reasoning-policy groups", () => {
    const expected = [
      "minimal",
      "low",
      "medium",
      "high",
      "xhigh",
      "max",
    ];
    for (const platform of ["openai", "composite"] as const) {
      expect(
        reasoningEffortOptionsForPlatform(platform).map(
          (option) => option.value,
        ),
      ).toEqual(expected);
      expect(supportsReasoningEffortPolicyPlatform(platform)).toBe(true);
    }
    expect(reasoningEffortOptionsForPlatform("anthropic").map((option) => option.value)).toEqual([
      "low", "medium", "high", "xhigh", "max",
    ]);
    expect(supportsReasoningEffortPolicyPlatform("anthropic")).toBe(true);
    for (const platform of [
      "gemini",
      "antigravity",
      "grok",
    ] as const) {
      expect(reasoningEffortOptionsForPlatform(platform)).toEqual([]);
      expect(supportsReasoningEffortPolicyPlatform(platform)).toBe(false);
    }
  });

  it("hydrates supported rows and drops stale custom values", () => {
    const rows = reasoningEffortMappingsToRows(
      [
        { from: " max ", to: " xhigh " },
        { from: "ultra", to: "high" },
      ],
      "openai",
    );

    expect(rows).toHaveLength(1);
    expect(reasoningEffortMappingsToAPI(rows)).toEqual([
      { from: "max", to: "xhigh" },
    ]);
  });

  it("clears values unsupported by OpenAI or used on another platform", () => {
    expect(normalizeReasoningEffortForPlatform("openai", " MAX ")).toBe("max");
    expect(normalizeReasoningEffortForPlatform("composite", " MAX ")).toBe(
      "max",
    );
    expect(normalizeReasoningEffortForPlatform("grok", "max")).toBe("");
    expect(normalizeReasoningEffortForPlatform("openai", "none")).toBe("");
  });

  it("requires both sides of every mapping", () => {
    const first = createReasoningEffortMappingRow({ to: "low" });
    const second = createReasoningEffortMappingRow({ from: "max" });

    expect(validateReasoningEffortMappings([first, second])).toEqual({
      [first.id]: { from: "fromRequired" },
      [second.id]: { to: "toRequired" },
    });
  });

  it("rejects duplicate source values case insensitively", () => {
    const first = createReasoningEffortMappingRow({ from: "MAX", to: "xhigh" });
    const second = createReasoningEffortMappingRow({ from: " max ", to: "high" });

    expect(validateReasoningEffortMappings([first, second])).toEqual({
      [first.id]: { from: "duplicateFrom" },
      [second.id]: { from: "duplicateFrom" },
    });
  });

  it("rejects custom mappings", () => {
    const row = createReasoningEffortMappingRow({ from: "ultra", to: "high" });
    expect(validateReasoningEffortMappings([row], "openai")).toEqual({
      [row.id]: { from: "unsupportedFrom" },
    });
  });

  it("hydrates and validates deny only as a mapping target", () => {
    expect(
      reasoningEffortTargetOptionsForPlatform("openai").map((o) => o.value),
    ).toContain(reasoningEffortMappingDeny);
    expect(reasoningEffortTargetOptionsForPlatform("grok")).toEqual([]);
    expect(normalizeReasoningEffortTargetForPlatform("openai", " DENY ")).toBe(
      reasoningEffortMappingDeny,
    );
    expect(normalizeReasoningEffortTargetForPlatform("grok", "deny")).toBe("");
    expect(normalizeReasoningEffortForPlatform("openai", "deny")).toBe("");

    const rows = reasoningEffortMappingsToRows(
      [{ from: "xhigh", to: "DENY" }],
      "openai",
    );
    expect(reasoningEffortMappingsToAPI(rows)).toEqual([
      { from: "xhigh", to: "deny" },
    ]);
    expect(validateReasoningEffortMappings(rows, "openai")).toEqual({});

    const denySource = createReasoningEffortMappingRow({
      from: "deny",
      to: "low",
    });
    expect(validateReasoningEffortMappings([denySource], "openai")).toEqual({
      [denySource.id]: { from: "unsupportedFrom" },
    });
  });

  it("allows the no-effort mapping source without treating it as a max effort", () => {
    expect(reasoningEffortMappingSourceOptionsForPlatform("openai").map((option) => option.value)).toContain("none");
    expect(reasoningEffortMappingSourceOptionsForPlatform("anthropic").map((option) => option.value)).toContain("none");
    expect(reasoningEffortOptionsForPlatform("openai").map((option) => option.value)).not.toContain("none");

    const rows = reasoningEffortMappingsToRows([{ from: "none", to: "low" }], "openai");
    expect(rows).toHaveLength(1);
    expect(rows[0].from).toBe(reasoningEffortMappingNone);
    expect(reasoningEffortMappingsToAPI(rows)).toEqual([{ from: "none", to: "low" }]);
    expect(validateReasoningEffortMappings(rows, "openai")).toEqual({});
  });

  it("preserves scoped mappings through form rows and API payloads", () => {
    const mappings = reasoningEffortMappingsToRows([
      { from: "max", to: "low", match_type: "exact", model: "gpt-5.4" },
      { from: "high", to: "medium", match_type: "prefix", model: "gpt-5" },
      { from: "xhigh", to: "low", match_type: "suffix", model: "mini" },
    ], "anthropic");
    expect(mappings.map(({ match_type, model }) => [match_type, model])).toEqual([
      ["exact", "gpt-5.4"],
      ["prefix", "gpt-5"],
      ["suffix", "mini"],
    ]);
    expect(reasoningEffortMappingsToAPI(mappings)).toEqual([
      { from: "max", to: "low", match_type: "exact", model: "gpt-5.4" },
      { from: "high", to: "medium", match_type: "prefix", model: "gpt-5" },
      { from: "xhigh", to: "low", match_type: "suffix", model: "mini" },
    ]);
    expect(validateReasoningEffortMappings(mappings, "anthropic")).toEqual({});
  });

  it("allows repeated source values only across distinct model scopes", () => {
    const rows = reasoningEffortMappingsToRows([
      { from: "max", to: "low", match_type: "prefix", model: "gpt-5" },
      { from: "max", to: "medium", match_type: "exact", model: "gpt-5.4" },
    ]);
    expect(validateReasoningEffortMappings(rows)).toEqual({});
    const duplicate = createReasoningEffortMappingRow({
      from: "max", to: "high", match_type: "prefix", model: "GPT-5",
    });
    expect(validateReasoningEffortMappings([...rows, duplicate])).toEqual({
      [rows[0].id]: { from: "duplicateFrom" },
      [duplicate.id]: { from: "duplicateFrom" },
    });
    expect(reasoningEffortMappingGlobal).toBe("all");
  });

  it("normalizes over-limit access control to downgrade or deny", () => {
    expect(normalizeReasoningEffortOverLimit(undefined)).toBe(
      reasoningEffortOverLimitDowngrade,
    );
    expect(normalizeReasoningEffortOverLimit("")).toBe(
      reasoningEffortOverLimitDowngrade,
    );
    expect(normalizeReasoningEffortOverLimit(" downgrade ")).toBe(
      reasoningEffortOverLimitDowngrade,
    );
    expect(normalizeReasoningEffortOverLimit("DENY")).toBe(
      reasoningEffortOverLimitDeny,
    );
    expect(normalizeReasoningEffortOverLimit("block")).toBe(
      reasoningEffortOverLimitDowngrade,
    );
  });
});
