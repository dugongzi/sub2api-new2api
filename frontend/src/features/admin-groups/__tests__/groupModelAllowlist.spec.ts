import { describe, expect, it } from "vitest";

import {
  addCustomModelAllowlistItem,
  buildModelAllowlistConfig,
  createModelAllowlistState,
  hydrateModelAllowlistState,
  invertModelAllowlistSelection,
  moveModelAllowlistItem,
  selectAllModelAllowlistItems,
  setModelAllowlistCandidates,
  toggleModelAllowlistItem,
  type ModelAllowlistAddError,
} from "../presentation/groupModelAllowlist";

describe("groupModelAllowlist", () => {
  it("selects default candidates for a new disabled config", () => {
    const state = createModelAllowlistState();

    setModelAllowlistCandidates(state, ["gpt-5.5", "gpt-5.4"]);

    expect(state.enabled).toBe(false);
    expect(state.items).toEqual([
      { id: "gpt-5.5", selected: true },
      { id: "gpt-5.4", selected: true },
    ]);
  });

  it("keeps saved selections and leaves new candidates unselected when editing", () => {
    const state = createModelAllowlistState({
      enabled: true,
      models: ["gpt-5.5", "gpt-5.4"],
    });

    setModelAllowlistCandidates(state, ["gpt-5.4", "legacy-gpt", "gpt-5.5"]);

    expect(state.enabled).toBe(true);
    expect(state.items).toEqual([
      { id: "gpt-5.5", selected: true },
      { id: "gpt-5.4", selected: true },
      { id: "legacy-gpt", selected: false },
    ]);
  });

  it("preserves saved selections when candidates refresh", () => {
    const state = createModelAllowlistState({ enabled: true, models: ["gpt-5.5"] });

    setModelAllowlistCandidates(state, ["gpt-5.5", "gpt-5.4"]);

    expect(state.items).toEqual([
      { id: "gpt-5.5", selected: true },
      { id: "gpt-5.4", selected: false },
    ]);
  });

  it("builds selected models in current display order", () => {
    const state = hydrateModelAllowlistState(
      { enabled: true, models: ["gpt-5.5", "gpt-5.4", "legacy-gpt"] },
      ["gpt-5.5", "gpt-5.4", "legacy-gpt"],
    );

    toggleModelAllowlistItem(state, "legacy-gpt");
    moveModelAllowlistItem(state, 1, 0);

    expect(buildModelAllowlistConfig(state)).toEqual({
      enabled: true,
      models: ["gpt-5.4", "gpt-5.5"],
    });
  });

  it("preserves selected models when disabled or candidates are not loaded", () => {
    const hydrated = hydrateModelAllowlistState(
      { enabled: false, models: ["gpt-5.5"] },
      ["gpt-5.5", "gpt-5.4"],
    );
    const notLoaded = createModelAllowlistState({
      enabled: true,
      models: ["gpt-5.5", "gpt-5.4"],
    });

    expect(buildModelAllowlistConfig(hydrated)).toEqual({
      enabled: false,
      models: ["gpt-5.5"],
    });
    expect(buildModelAllowlistConfig(notLoaded)).toEqual({
      enabled: true,
      models: ["gpt-5.5", "gpt-5.4"],
    });
  });

  it("supports select-all and invert selection", () => {
    const state = hydrateModelAllowlistState(
      { enabled: true, models: ["gpt-5.5"] },
      ["gpt-5.5", "gpt-5.4", "gpt-5.4-mini"],
    );

    invertModelAllowlistSelection(state);
    expect(state.items).toEqual([
      { id: "gpt-5.5", selected: false },
      { id: "gpt-5.4", selected: true },
      { id: "gpt-5.4-mini", selected: true },
    ]);

    selectAllModelAllowlistItems(state);
    expect(state.items.every((item) => item.selected)).toBe(true);
  });
});

describe("addCustomModelAllowlistItem", () => {
  const createState = () =>
    createModelAllowlistState({ enabled: true, models: ["gpt-5.4"] });

  it("trims and appends a new item as selected", () => {
    const state = createState();

    expect(addCustomModelAllowlistItem(state, "  claude-sonnet-4.5  ")).toBeNull();
    expect(state.items.at(-1)).toEqual({
      id: "claude-sonnet-4.5",
      selected: true,
    });
  });

  it("accepts trailing wildcard entries", () => {
    const state = createState();

    expect(addCustomModelAllowlistItem(state, "gpt-5.5-*")).toBeNull();
    expect(state.items.at(-1)?.id).toBe("gpt-5.5-*");
  });

  it("accepts wildcard characters at any position", () => {
    const state = createState();

    expect(addCustomModelAllowlistItem(state, "gpt-*-5.4")).toBeNull();
    expect(addCustomModelAllowlistItem(state, "*codex")).toBeNull();
    expect(addCustomModelAllowlistItem(state, "gpt-*-codex-*")).toBeNull();
    expect(buildModelAllowlistConfig(state).models).toEqual([
      "gpt-*-5.4",
      "*codex",
      "gpt-*-codex-*",
    ]);
  });

  it("rejects blank input", () => {
    expect(addCustomModelAllowlistItem(createState(), "   ")).toBe<ModelAllowlistAddError>(
      "empty",
    );
  });

  it("rejects case-insensitive duplicates in saved models and items", () => {
    const state = createState();
    setModelAllowlistCandidates(state, ["gpt-5.4", "gpt-5.5"]);

    expect(addCustomModelAllowlistItem(state, "GPT-5.4")).toBe<ModelAllowlistAddError>(
      "duplicate",
    );
    expect(addCustomModelAllowlistItem(state, "Gpt-5.5")).toBe<ModelAllowlistAddError>(
      "duplicate",
    );
  });
});