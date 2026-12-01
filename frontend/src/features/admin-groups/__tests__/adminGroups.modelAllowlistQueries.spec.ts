import { beforeEach, describe, expect, it, vi } from "vitest";

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock("@/core/networks/client", () => ({ apiClient: { get } }));

import groupsAPI from "../data/datasources/adminGroupsDatasource";
import {
  getModelAllowlistCandidates,
  getModelsListCandidates,
} from "@/features/admin-groups/data/datasources/adminGroupQueries";

describe("admin group model candidate queries", () => {
  beforeEach(() => get.mockReset());

  it("uses the dedicated allowlist candidate route without aliasing models-list config", async () => {
    get.mockResolvedValue({ data: { models: ["gpt-5.5", "custom-model"] } });

    expect(groupsAPI.getModelAllowlistCandidates).toBe(getModelAllowlistCandidates);
    await expect(groupsAPI.getModelAllowlistCandidates(42, "openai")).resolves.toEqual([
      "gpt-5.5",
      "custom-model",
    ]);
    expect(get).toHaveBeenLastCalledWith(
      "/admin/groups/42/model-allowlist-candidates",
      { params: { platform: "openai" } },
    );
  });

  it("retains a separate legacy models-list candidates request", async () => {
    get.mockResolvedValue({ data: { models: ["models-list-model"] } });

    await expect(getModelsListCandidates(42, "openai")).resolves.toEqual([
      "models-list-model",
    ]);
    expect(get).toHaveBeenLastCalledWith(
      "/admin/groups/42/models-list-candidates",
      { params: { platform: "openai" } },
    );
  });
});