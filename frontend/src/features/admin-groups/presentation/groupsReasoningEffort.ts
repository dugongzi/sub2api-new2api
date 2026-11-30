import type { GroupPlatform, ReasoningEffortMapping } from "@/types/group";

const openAIReasoningEffortValues = [
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
  "max",
] as const;
const anthropicReasoningEffortValues = ["low", "medium", "high", "xhigh", "max"] as const;

export const reasoningEffortOverLimitDowngrade = "downgrade";
export const reasoningEffortOverLimitDeny = "deny";
export const reasoningEffortMappingDeny = "deny";
export const reasoningEffortMappingNone = "none";
export const reasoningEffortMappingGlobal = "all" as const;
export const reasoningEffortMatchTypes = ["exact", "prefix", "suffix"] as const;
export type ReasoningEffortMatchType = typeof reasoningEffortMatchTypes[number];
export type ReasoningEffortMappingRowMatchType = typeof reasoningEffortMappingGlobal | ReasoningEffortMatchType;

const reasoningEffortValuesForPlatform = (platform: GroupPlatform): readonly string[] => {
  if (platform === "anthropic") return anthropicReasoningEffortValues;
  if (platform === "openai" || platform === "composite") return openAIReasoningEffortValues;
  return [];
};

export function supportsReasoningEffortPolicyPlatform(platform: GroupPlatform): boolean {
  return platform === "openai" || platform === "composite" || platform === "anthropic";
}

export function reasoningEffortOptionsForPlatform(platform: GroupPlatform) {
  return reasoningEffortValuesForPlatform(platform).map((value) => ({ value, label: value }));
}

export function reasoningEffortMappingSourceOptionsForPlatform(platform: GroupPlatform) {
  const options = reasoningEffortOptionsForPlatform(platform);
  if (!supportsReasoningEffortPolicyPlatform(platform)) return options;
  return [...options, { value: reasoningEffortMappingNone, label: reasoningEffortMappingNone }];
}

export function reasoningEffortTargetOptionsForPlatform(platform: GroupPlatform) {
  const options = reasoningEffortOptionsForPlatform(platform);
  if (options.length === 0) return options;
  return [...options, { value: reasoningEffortMappingDeny, label: reasoningEffortMappingDeny }];
}

export function normalizeReasoningEffortMappingSourceForPlatform(
  platform: GroupPlatform,
  value: string | null | undefined,
): string {
  const normalized = value?.trim().toLowerCase() ?? "";
  if (normalized === reasoningEffortMappingNone && supportsReasoningEffortPolicyPlatform(platform)) {
    return reasoningEffortMappingNone;
  }
  return normalizeReasoningEffortForPlatform(platform, value);
}

export function reasoningEffortMatchTypeOptions(t: (key: string) => string) {
  return [
    { value: reasoningEffortMappingGlobal, label: t("admin.groups.form.reasoningEffortMatchAllModels") },
    { value: "exact", label: t("admin.groups.form.reasoningEffortMatchExact") },
    { value: "prefix", label: t("admin.groups.form.reasoningEffortMatchPrefix") },
    { value: "suffix", label: t("admin.groups.form.reasoningEffortMatchSuffix") },
  ];
}

export function normalizeReasoningEffortTargetForPlatform(
  platform: GroupPlatform,
  value: string | null | undefined,
): string {
  const normalized = value?.trim().toLowerCase() ?? "";
  return supportsReasoningEffortPolicyPlatform(platform) && normalized === reasoningEffortMappingDeny
    ? reasoningEffortMappingDeny
    : normalizeReasoningEffortForPlatform(platform, value);
}

export function normalizeReasoningEffortOverLimit(value: string | null | undefined): string {
  return value?.trim().toLowerCase() === reasoningEffortOverLimitDeny
    ? reasoningEffortOverLimitDeny
    : reasoningEffortOverLimitDowngrade;
}

export function normalizeReasoningEffortForPlatform(
  platform: GroupPlatform,
  value: string | null | undefined,
): string {
  const normalized = value?.trim().toLowerCase() ?? "";
  return reasoningEffortValuesForPlatform(platform).some((allowed) => allowed === normalized)
    ? normalized
    : "";
}

export interface ReasoningEffortMappingRow extends Omit<ReasoningEffortMapping, "match_type"> {
  id: string;
  match_type: ReasoningEffortMappingRowMatchType;
  model: string;
}

export type ReasoningEffortMappingErrorCode =
  | "fromRequired"
  | "toRequired"
  | "duplicateFrom"
  | "unsupportedFrom"
  | "unsupportedTo"
  | "modelRequired"
  | "modelTooLong"
  | "modelUnexpected"
  | "invalidMatchType";

export type ReasoningEffortMappingErrors = Record<
  string,
  Partial<Record<"from" | "to" | "match_type" | "model", ReasoningEffortMappingErrorCode>>
>;

let nextMappingRowID = 0;

export function createReasoningEffortMappingRow(
  mapping: Partial<ReasoningEffortMapping> = {},
): ReasoningEffortMappingRow {
  nextMappingRowID += 1;
  return {
    id: `reasoning-effort-mapping-${nextMappingRowID}`,
    from: mapping.from ?? "",
    to: mapping.to ?? "",
    match_type: mapping.match_type ?? reasoningEffortMappingGlobal,
    model: mapping.model ?? "",
  };
}

export function reasoningEffortMappingsToRows(
  mappings?: ReasoningEffortMapping[] | null,
  platform: GroupPlatform = "openai",
): ReasoningEffortMappingRow[] {
  return (mappings ?? []).flatMap((mapping) => {
    const from = normalizeReasoningEffortMappingSourceForPlatform(platform, mapping.from);
    const to = normalizeReasoningEffortTargetForPlatform(platform, mapping.to);
    return from && to
      ? [createReasoningEffortMappingRow({
          from,
          to,
          match_type: mapping.match_type,
          model: mapping.model,
        })]
      : [];
  });
}

export function reasoningEffortMappingsToAPI(
  rows: ReasoningEffortMappingRow[],
): ReasoningEffortMapping[] {
  return rows.map((row) => {
    const base = { from: row.from.trim(), to: row.to.trim() };
    if (row.match_type === reasoningEffortMappingGlobal) return base;
    return { ...base, match_type: row.match_type, model: row.model.trim() };
  });
}

export function validateReasoningEffortMappings(
  rows: ReasoningEffortMappingRow[],
  platform: GroupPlatform = "openai",
): ReasoningEffortMappingErrors {
  const errors: ReasoningEffortMappingErrors = {};
  const sourceRows = new Map<string, ReasoningEffortMappingRow[]>();
  rows.forEach((row) => {
    const from = row.from.trim();
    const to = row.to.trim();
    const model = row.model.trim();
    const scoped = row.match_type !== reasoningEffortMappingGlobal;
    if (!from) {
      errors[row.id] = { ...errors[row.id], from: "fromRequired" };
    } else if (!normalizeReasoningEffortMappingSourceForPlatform(platform, from)) {
      errors[row.id] = { ...errors[row.id], from: "unsupportedFrom" };
    }
    if (!to) {
      errors[row.id] = { ...errors[row.id], to: "toRequired" };
    } else if (!normalizeReasoningEffortTargetForPlatform(platform, to)) {
      errors[row.id] = { ...errors[row.id], to: "unsupportedTo" };
    }
    if (row.match_type !== reasoningEffortMappingGlobal && !reasoningEffortMatchTypes.includes(row.match_type as ReasoningEffortMatchType)) {
      errors[row.id] = { ...errors[row.id], match_type: "invalidMatchType" };
    }
    if (scoped && !model) errors[row.id] = { ...errors[row.id], model: "modelRequired" };
    if (scoped && model.length > 200) errors[row.id] = { ...errors[row.id], model: "modelTooLong" };
    if (!scoped && model) errors[row.id] = { ...errors[row.id], model: "modelUnexpected" };
    if (from) {
      const key = `${from.toLowerCase()}\u0000${row.match_type}\u0000${model.toLowerCase()}`;
      sourceRows.set(key, [...(sourceRows.get(key) ?? []), row]);
    }
  });
  sourceRows.forEach((duplicates) => {
    if (duplicates.length < 2) return;
    duplicates.forEach((row) => {
      errors[row.id] = { ...errors[row.id], from: "duplicateFrom" };
    });
  });
  return errors;
}
