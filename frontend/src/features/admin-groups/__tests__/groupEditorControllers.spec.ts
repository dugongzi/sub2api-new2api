import { effectScope, nextTick, ref, type EffectScope } from "vue";
import { flushPromises, mount } from "@vue/test-utils";
import GroupEditorProviderFields from "../presentation/widgets/GroupEditorProviderFields.vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AdminGroup } from "@/types";
import { useCreateGroupController } from "../presentation/composables/useCreateGroupController";
import { useEditGroupController } from "../presentation/composables/useEditGroupController";
import { useGroupEditorRuntime } from "../presentation/composables/useGroupEditorRuntime";
import { groupPricingFromAPI } from "../presentation/groupsModelPricing";

const {
  createGroup,
  updateGroup,
  getModelsListCandidates,
  getModelAllowlistCandidates,
  getModelDefaultPricing,
  getLiveCapability,
  listAccounts,
  getAccountByID,
  showError,
  showSuccess,
  isCurrentStep,
  nextStep,
} = vi.hoisted(() => ({
  createGroup: vi.fn(),
  updateGroup: vi.fn(),
  getModelsListCandidates: vi.fn(),
  getModelAllowlistCandidates: vi.fn(),
  getModelDefaultPricing: vi.fn(),
  getLiveCapability: vi.fn(),
  listAccounts: vi.fn(),
  getAccountByID: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
  isCurrentStep: vi.fn(),
  nextStep: vi.fn(),
}));

vi.mock(
  "@/features/admin-groups/data/datasources/adminGroupActions",
  () => ({
    create: createGroup,
    update: updateGroup,
  }),
);
vi.mock(
  "@/features/admin-groups/data/datasources/adminGroupQueries",
  () => ({
    getModelsListCandidates,
    getModelAllowlistCandidates,
    getModelDefaultPricing,
    getLiveCapability,
  }),
);
vi.mock(
  "@/features/admin-accounts/data/datasources/adminAccountsDatasource",
  () => ({
    list: listAccounts,
    getById: getAccountByID,
  }),
);
vi.mock("@/core/stores/appStore", () => ({
  useAppStore: () => ({ showError, showSuccess }),
}));
vi.mock("@/core/stores/onboardingStore", () => ({
  useOnboardingStore: () => ({ isCurrentStep, nextStep }),
}));
vi.mock("vue-i18n", async () => {
  const actual = await vi.importActual<typeof import("vue-i18n")>("vue-i18n");
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  };
});

const sourceGroup: AdminGroup = {
  id: 42,
  name: "Primary",
  description: null,
  platform: "openai",
  rate_multiplier: 1,
  rpm_limit: 0,
  is_exclusive: false,
  status: "active",
  subscription_type: "standard",
  daily_limit_usd: null,
  weekly_limit_usd: null,
  monthly_limit_usd: null,
  long_context_pricing_enabled: false,
  model_pricing: [
    {
      platform: "openai",
      models: ["gpt-5.4"],
      billing_mode: "token",
      input_price: 2.5e-6,
      output_price: 15e-6,
      cache_write_price: null,
      cache_read_price: 0.25e-6,
      image_input_price: null,
      image_output_price: null,
      per_request_price: null,
      intervals: [],
    },
  ],
  allow_image_generation: false,
  allow_batch_image_generation: false,
  image_rate_independent: false,
  image_rate_multiplier: 1,
  batch_image_discount_multiplier: 0.5,
  batch_image_hold_multiplier: 0.6,
  image_price_1k: null,
  image_price_2k: null,
  image_price_4k: null,
  video_rate_independent: false,
  video_rate_multiplier: 1,
  video_price_480p: null,
  video_price_720p: null,
  video_price_1080p: null,
  web_search_price_per_call: null,
  peak_rate_enabled: false,
  peak_start: "",
  peak_end: "",
  peak_rate_multiplier: 1,
  claude_code_only: false,
  fallback_group_id: null,
  fallback_group_id_on_invalid_request: null,
  allow_messages_dispatch: false,
  default_mapped_model: "",
  messages_dispatch_model_config: undefined,
  require_oauth_only: false,
  require_privacy_set: false,
  created_at: "2026-07-16T00:00:00Z",
  updated_at: "2026-07-16T00:00:00Z",
  model_routing: null,
  model_routing_enabled: false,
  mcp_xml_inject: true,
  supported_model_scopes: [],
  account_count: 1,
  active_account_count: 1,
  rate_limited_account_count: 0,
  models_list_config: undefined,
  model_allowlist: undefined,
  sort_order: 10,
};

describe("group editor controllers", () => {
  let scope: EffectScope;

  beforeEach(() => {
    scope = effectScope();
    for (const mock of [
      createGroup,
      updateGroup,
      getModelsListCandidates,
      getModelAllowlistCandidates,
      getModelDefaultPricing,
      getLiveCapability,
      listAccounts,
      getAccountByID,
      showError,
      showSuccess,
      isCurrentStep,
      nextStep,
    ]) {
      mock.mockReset();
    }
    getModelsListCandidates.mockResolvedValue([]);
    getModelAllowlistCandidates.mockResolvedValue([]);
    getModelDefaultPricing.mockResolvedValue({ found: false });
    getLiveCapability.mockResolvedValue({ supported: true });
    isCurrentStep.mockReturnValue(false);
  });

  afterEach(() => {
    scope.stop();
  });

  it("edits pinned manifest accounts without mutating saved groups or carrying IDs across groups", async () => {
    const saved = { enabled: true, account_ids: [8, 3], fallback_to_scheduler: true };
    const group = { ...sourceGroup, codex_models_manifest_config: saved };
    const controller = scope.run(() => useEditGroupController({
      groups: ref([group]), loadGroups: vi.fn(), runtime: useGroupEditorRuntime(),
    }))!;
    await controller.handleEdit(group);
    const form = controller.form;
    expect(form.codex_models_manifest_config).toEqual({ ...saved, keep_hidden_auto_modes: false });
    form.codex_models_manifest_config.account_ids.splice(0);
    await controller.dialogContext.submit();
    expect(updateGroup).not.toHaveBeenCalled();
    expect(showError).toHaveBeenCalledWith("admin.groups.codexModelsManifest.selectAtLeastOne");
    expect(saved.account_ids).toEqual([8, 3]);
    form.codex_models_manifest_config.account_ids.push(3, 5);
    form.codex_models_manifest_config.fallback_to_scheduler = false;
    form.codex_models_manifest_config.keep_hidden_auto_modes = true;
    updateGroup.mockResolvedValue(group);
    await controller.dialogContext.submit();
    expect(updateGroup).toHaveBeenCalledWith(group.id, expect.objectContaining({
      codex_models_manifest_config: { enabled: true, account_ids: [3, 5], fallback_to_scheduler: false, keep_hidden_auto_modes: true },
    }));
    expect(saved).toEqual({ enabled: true, account_ids: [8, 3], fallback_to_scheduler: true });
    await controller.handleEdit({ ...sourceGroup, id: 99 });
    expect(form.codex_models_manifest_config).toEqual({ enabled: false, account_ids: [], fallback_to_scheduler: false, keep_hidden_auto_modes: false });
  });

  it("enables Codex voice when legacy Desktop proof is unavailable", async () => {
    getLiveCapability.mockResolvedValue({ supported: false, codex_voice_supported: true });
    const runtime = scope.run(() => useGroupEditorRuntime())!;
    const form = { allow_live: false };
    await runtime.toggleLive("create", form);
    expect(form.allow_live).toBe(true);
    expect(runtime.showUnsupportedLiveConfirm.value).toBe(false);
  });

  it.each(["create", "edit"])("clears over-limit denial after an unsupported platform in %s", async (mode) => {
    const options = { groups: ref<AdminGroup[]>([sourceGroup]), loadGroups: vi.fn(), runtime: scope.run(() => useGroupEditorRuntime())! };
    const controller = scope.run(() => mode === "create"
      ? useCreateGroupController(options)
      : useEditGroupController(options))!;
    if ("handleEdit" in controller) await controller.handleEdit({ ...sourceGroup });
    const form = controller.dialogContext.form;
    form.platform = "openai";
    await nextTick();
    form.max_reasoning_effort_over_limit = "deny";
    form.platform = "composite";
    await nextTick();
    expect(form.max_reasoning_effort_over_limit).toBe("deny");
    form.platform = "grok";
    await nextTick();
    expect(form.max_reasoning_effort_over_limit).toBe("downgrade");
    form.platform = "openai";
    await nextTick();
    expect(form.max_reasoning_effort_over_limit).toBe("downgrade");
  });

  it("shows the Live switch for composite groups and preserves it on creation", async () => {
    const controller = scope.run(() => useCreateGroupController({
      groups: ref<AdminGroup[]>([]), loadGroups: vi.fn(), runtime: useGroupEditorRuntime(),
    }))!;
    const context = controller.dialogContext;
    const form = context.form;
    form.name = "Mixed";
    form.platform = "composite";
    await nextTick();
    const wrapper = mount(GroupEditorProviderFields, {
      props: { context },
      shallow: true,
    });
    const selector = '[role="switch"][aria-label="admin.groups.openaiLive.allow"]';
    expect(wrapper.get(selector).attributes("aria-checked")).toBe("false");
    await wrapper.get(selector).trigger("click");
    await flushPromises();
    expect(wrapper.get(selector).attributes("aria-checked")).toBe("true");
    form.platform = "openai";
    await nextTick();
    form.platform = "composite";
    await nextTick();
    expect(form.allow_live).toBe(true);
    createGroup.mockResolvedValue({ ...sourceGroup, platform: "composite" });
    await context.submit();
    expect(createGroup.mock.calls[0][0]).toMatchObject({ platform: "composite", allow_live: true });
    form.platform = "anthropic";
    await nextTick();
    expect(wrapper.find(selector).exists()).toBe(false);
    wrapper.unmount();
  });

  it("keeps composite Live while clearing the OpenAI-only default model on edit", async () => {
    const controller = scope.run(() => useEditGroupController({
      groups: ref<AdminGroup[]>([sourceGroup]), loadGroups: vi.fn(), runtime: useGroupEditorRuntime(),
    }))!;
    await controller.handleEdit({ ...sourceGroup, allow_live: true });
    controller.form.default_mapped_model = "legacy";
    controller.form.platform = "composite";
    await nextTick();
    expect(controller.form.allow_live).toBe(true);
    expect(controller.form.default_mapped_model).toBe("");
    updateGroup.mockResolvedValue({ ...sourceGroup, platform: "composite" });
    await controller.dialogContext.submit();
    expect(updateGroup.mock.calls[0][1]).toMatchObject({ platform: "composite", allow_live: true });
  });

  it("keeps create payload normalization and refresh timing", async () => {
    const loadGroups = vi.fn();
    const groups = ref<AdminGroup[]>([]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return {
        controller: useCreateGroupController({ groups, loadGroups, runtime }),
      };
    })!;
    const form = controller.dialogContext.form;
    form.name = "Created";
    form.daily_limit_usd = "";
    form.image_price_1k = "";
    controller.dialogContext.addModelPricing();
    form.model_pricing[0].models = ["grok-4.6"];
    form.model_pricing[0].input_price = 3;
    form.model_pricing[0].output_price = 15;
    form.model_pricing[0].intervals = [
      {
        min_tokens: 200_000,
        max_tokens: null,
        tier_label: "long",
        input_price: 6,
        output_price: 30,
        cache_write_price: null,
        cache_read_price: null,
        per_request_price: null,
        sort_order: 0,
      },
    ];

    let resolveCreate!: (group: AdminGroup) => void;
    createGroup.mockImplementationOnce(
      () =>
        new Promise<AdminGroup>((resolve) => {
          resolveCreate = resolve;
        }),
    );

    const submit = controller.dialogContext.submit() as Promise<void>;
    expect(createGroup).toHaveBeenCalledTimes(1);
    expect(loadGroups).not.toHaveBeenCalled();
    const request = createGroup.mock.calls[0][0];
    expect(request).toMatchObject({
      name: "Created",
      daily_limit_usd: null,
      image_price_1k: null,
      long_context_pricing_enabled: true,
      model_pricing: [
        expect.objectContaining({
          platform: "anthropic",
          models: ["grok-4.6"],
          input_price: 3e-6,
          output_price: 15e-6,
          intervals: [],
        }),
      ],
      messages_dispatch_model_config: undefined,
    });

    resolveCreate({ ...sourceGroup, id: 43, name: "Created" });
    await submit;
    expect(loadGroups).toHaveBeenCalledTimes(1);
  });

  it("keeps create model-list config separate from manually-added allowlist items", async () => {
    const loadGroups = vi.fn();
    const groups = ref<AdminGroup[]>([]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return { controller: useCreateGroupController({ groups, loadGroups, runtime }) };
    })!;

    controller.form.name = "Create allowlist";
    controller.openCreateModal();
    expect(getModelAllowlistCandidates).toHaveBeenCalledWith(0, "anthropic");
    controller.dialogContext.modelsListState.enabled = true;
    controller.dialogContext.modelsListState.savedModels = ["models-list-only"];
    controller.dialogContext.modelAllowlistState.enabled = true;
    controller.dialogContext.modelAllowlistCustomEntry.value = " manual-create-model ";
    controller.dialogContext.addCustomModelAllowlistItem();
    createGroup.mockResolvedValueOnce({ ...sourceGroup, id: 51, name: "Create allowlist" });

    await controller.dialogContext.submit();

    const payload = createGroup.mock.calls[0][0];
    expect(payload.models_list_config).toEqual({
      enabled: true,
      models: ["models-list-only"],
    });
    expect(payload.model_allowlist).toEqual({
      enabled: true,
      models: ["manual-create-model"],
    });
  });

  it("hydrates edit allowlist independently and submits its saved and custom entries", async () => {
    const loadGroups = vi.fn();
    const editGroup: AdminGroup = {
      ...sourceGroup,
      model_allowlist: { enabled: true, models: ["allowlist-saved"] },
      models_list_config: { enabled: true, models: ["models-list-saved"] },
    };
    const groups = ref<AdminGroup[]>([editGroup]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return { controller: useEditGroupController({ groups, loadGroups, runtime }) };
    })!;

    await controller.handleEdit(editGroup);
    await vi.waitFor(() =>
      expect(controller.dialogContext.modelAllowlistState.items).toContainEqual({
        id: "allowlist-saved",
        selected: true,
      }),
    );
    expect(controller.dialogContext.modelsListState.savedModels).toEqual([
      "models-list-saved",
    ]);

    controller.dialogContext.modelAllowlistCustomEntry.value = "ALLOWLIST-SAVED";
    controller.dialogContext.addCustomModelAllowlistItem();
    expect(controller.dialogContext.modelAllowlistCustomError.value).toBe("duplicate");

    controller.dialogContext.modelAllowlistCustomEntry.value = " manual-edit-model ";
    controller.dialogContext.addCustomModelAllowlistItem();
    updateGroup.mockResolvedValueOnce({ ...editGroup, name: "Edited allowlist" });

    await controller.dialogContext.submit();

    const payload = updateGroup.mock.calls[0][1];
    expect(payload.models_list_config).toEqual({
      enabled: true,
      models: ["models-list-saved"],
    });
    expect(payload.model_allowlist).toEqual({
      enabled: true,
      models: ["allowlist-saved", "manual-edit-model"],
    });
    expect(getModelAllowlistCandidates).toHaveBeenCalledWith(42, "openai");
  });

  it("applies the non-OpenAI watcher before the update payload and refresh", async () => {
    const loadGroups = vi.fn();
    const groups = ref<AdminGroup[]>([sourceGroup]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return {
        controller: useEditGroupController({ groups, loadGroups, runtime }),
      };
    })!;
    await controller.handleEdit(sourceGroup);
    controller.form.default_mapped_model = "legacy";
    controller.form.allow_messages_dispatch = true;
    controller.form.allow_live = true;
    controller.form.platform = "anthropic";
    await nextTick();

    expect(controller.form.default_mapped_model).toBe("");
    expect(controller.form.allow_messages_dispatch).toBe(false);
    expect(controller.form.allow_live).toBe(false);
    expect(controller.form.long_context_pricing_enabled).toBe(false);
    expect(controller.form.model_pricing[0]).toMatchObject({
      models: ["gpt-5.4"],
      input_price: 2.5,
      output_price: 15,
      cache_read_price: 0.25,
    });

    let resolveUpdate!: (group: AdminGroup) => void;
    updateGroup.mockImplementationOnce(
      () =>
        new Promise<AdminGroup>((resolve) => {
          resolveUpdate = resolve;
        }),
    );
    const submit = controller.dialogContext.submit() as Promise<void>;
    expect(updateGroup).toHaveBeenCalledTimes(1);
    expect(loadGroups).not.toHaveBeenCalled();
    expect(updateGroup.mock.calls[0][1]).toMatchObject({
      platform: "anthropic",
      default_mapped_model: "",
      allow_messages_dispatch: false,
      allow_live: false,
      fallback_group_id: 0,
      fallback_group_id_on_invalid_request: 0,
      image_price_1k: -1,
      long_context_pricing_enabled: false,
      model_pricing: [
        expect.objectContaining({
          platform: "anthropic",
          models: ["gpt-5.4"],
          input_price: 2.5e-6,
          output_price: 15e-6,
        }),
      ],
      messages_dispatch_model_config: undefined,
    });

    resolveUpdate({ ...sourceGroup, name: "Updated" });
    await submit;
    expect(loadGroups).toHaveBeenCalledTimes(1);
  });

  it("round-trips cache write TTL prices through the create form", async () => {
    const loadGroups = vi.fn();
    const groups = ref<AdminGroup[]>([]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return {
        controller: useCreateGroupController({ groups, loadGroups, runtime }),
      };
    })!;
    const form = controller.dialogContext.form;
    form.name = "CacheTTL";
    controller.dialogContext.addModelPricing();
    form.model_pricing[0].models = ["claude-fable-5-1"];
    form.model_pricing[0].input_price = "3";
    form.model_pricing[0].output_price = "15";
    form.model_pricing[0].cache_write_price = "3.75";
    form.model_pricing[0].cache_write_1h_price = "7.5";
    form.model_pricing[0].cache_write_12h_price = "30";

    createGroup.mockResolvedValueOnce({
      ...sourceGroup,
      id: 44,
      name: "CacheTTL",
    });
    await controller.dialogContext.submit();

    const request = createGroup.mock.calls[0][0];
    const sent = request.model_pricing[0];
    expect(sent).toMatchObject({
      models: ["claude-fable-5-1"],
      cache_write_price: 3.75e-6,
      cache_write_1h_price: 7.5e-6,
      cache_write_12h_price: 30e-6,
    });

    // 回读：服务端返回同一份定价后，表单应还原为 MTok 输入值。
    const reloaded = groupPricingFromAPI(request.model_pricing);
    expect(reloaded[0]).toMatchObject({
      cache_write_price: 3.75,
      cache_write_1h_price: 7.5,
      cache_write_12h_price: 30,
    });
  });

  const groupWithReasoningMultipliers = (
    multipliers: Record<string, number>,
  ): AdminGroup => ({
    ...sourceGroup,
    model_pricing: [
      {
        ...sourceGroup.model_pricing![0],
        reasoning_effort_multipliers: multipliers,
      },
    ],
  });

  it("loads, edits, and saves custom reasoning multipliers for group pricing", async () => {
    const group = groupWithReasoningMultipliers({ high: 1.5, max: 3 });
    const groups = ref<AdminGroup[]>([group]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return {
        controller: useEditGroupController({
          groups,
          loadGroups: vi.fn(),
          runtime,
        }),
      };
    })!;
    await controller.handleEdit(group);
    expect(controller.form.model_pricing[0].reasoning_effort_multipliers).toEqual({
      high: 1.5,
      max: 3,
    });
    // 表单持有副本，编辑不应回写到列表里的分组对象。
    expect(controller.form.model_pricing[0].reasoning_effort_multipliers).not.toBe(
      group.model_pricing![0].reasoning_effort_multipliers,
    );

    controller.form.model_pricing[0].reasoning_effort_multipliers = {
      high: "0.5",
      max: "",
    };
    updateGroup.mockResolvedValueOnce(group);
    await controller.dialogContext.submit();

    expect(updateGroup).toHaveBeenCalledWith(
      42,
      expect.objectContaining({
        model_pricing: [
          expect.objectContaining({ reasoning_effort_multipliers: { high: 0.5 } }),
        ],
      }),
    );
  });

  it("blocks saving an invalid group reasoning multiplier and allows clearing it", async () => {
    const group = groupWithReasoningMultipliers({ high: 1.5 });
    const groups = ref<AdminGroup[]>([group]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return {
        controller: useEditGroupController({
          groups,
          loadGroups: vi.fn(),
          runtime,
        }),
      };
    })!;
    await controller.handleEdit(group);

    controller.form.model_pricing[0].reasoning_effort_multipliers = { high: "0" };
    await controller.dialogContext.submit();
    expect(updateGroup).not.toHaveBeenCalled();
    expect(showError).toHaveBeenCalledWith(
      expect.stringContaining("reasoningEffortMultiplierPositive"),
    );

    controller.form.model_pricing[0].reasoning_effort_multipliers = null;
    updateGroup.mockResolvedValueOnce(group);
    await controller.dialogContext.submit();
    expect(updateGroup).toHaveBeenCalledWith(
      42,
      expect.objectContaining({
        model_pricing: [
          expect.objectContaining({ reasoning_effort_multipliers: null }),
        ],
      }),
    );
  });

  it("blocks creating a group with an unsupported reasoning effort key", async () => {
    const groups = ref<AdminGroup[]>([]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return {
        controller: useCreateGroupController({
          groups,
          loadGroups: vi.fn(),
          runtime,
        }),
      };
    })!;
    const form = controller.dialogContext.form;
    form.name = "Effort";
    controller.dialogContext.addModelPricing();
    form.model_pricing[0].models = ["example-model"];
    form.model_pricing[0].reasoning_effort_multipliers = { ultra: 2 };

    await controller.dialogContext.submit();
    expect(createGroup).not.toHaveBeenCalled();
    expect(showError).toHaveBeenCalledWith(
      expect.stringContaining("reasoningEffortLevelInvalid"),
    );
  });

  it("serializes Grok explicit prices and model prices without losing zero on create", async () => {
    const groups = ref<AdminGroup[]>([]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return { controller: useCreateGroupController({ groups, loadGroups: vi.fn(), runtime }) };
    })!;
    const form = controller.dialogContext.form;
    form.name = "Grok explicit pricing";
    form.platform = "grok";
    form.search_price_per_1k = 0;
    form.audio_realtime_price_per_min = null;
    form.audio_tts_price_per_million_chars = 0;
    form.audio_stt_price_per_hour = "";
    form.video_model_prices["grok-imagine-video"]["480p"] = 0;
    form.video_model_prices["grok-imagine-video"]["720p"] = "";
    form.force_openai_ultrafast = true;
    createGroup.mockResolvedValueOnce({ ...sourceGroup, id: 53, name: form.name, platform: "grok" });

    await controller.dialogContext.submit();

    expect(createGroup).toHaveBeenCalledWith(
      expect.objectContaining({
        platform: "grok",
        search_price_per_1k: 0,
        audio_realtime_price_per_min: null,
        audio_tts_price_per_million_chars: 0,
        audio_stt_price_per_hour: null,
        video_model_prices: { "grok-imagine-video": { "480p": 0 } },
        force_openai_ultrafast: false,
      }),
    );
  });

  it("hydrates and updates all six pricing fields, preserving zero and clearing an empty video map", async () => {
    const editGroup: AdminGroup = {
      ...sourceGroup,
      force_openai_ultrafast: true,
      video_model_prices: {
        "grok-imagine-video": { "480p": 0, "720p": 0.07 },
      },
      search_price_per_1k: 0,
      audio_realtime_price_per_min: 0,
      audio_tts_price_per_million_chars: 1.25,
      audio_stt_price_per_hour: null,
    };
    const groups = ref<AdminGroup[]>([editGroup]);
    const { controller } = scope.run(() => {
      const runtime = useGroupEditorRuntime();
      return { controller: useEditGroupController({ groups, loadGroups: vi.fn(), runtime }) };
    })!;

    await controller.handleEdit(editGroup);
    expect(controller.form).toMatchObject({
      force_openai_ultrafast: true,
      search_price_per_1k: 0,
      audio_realtime_price_per_min: 0,
      audio_tts_price_per_million_chars: 1.25,
      audio_stt_price_per_hour: null,
      video_model_prices: {
        "grok-imagine-video": { "480p": 0, "720p": 0.07, "1080p": null },
      },
    });

    controller.form.video_model_prices = {
      "grok-imagine-video": { "480p": "", "720p": null, "1080p": "" },
      "grok-imagine-video-1.5": { "480p": null, "720p": null, "1080p": null },
    };
    controller.form.search_price_per_1k = null;
    controller.form.audio_realtime_price_per_min = 0;
    controller.form.audio_tts_price_per_million_chars = "";
    controller.form.audio_stt_price_per_hour = null;
    updateGroup.mockResolvedValueOnce(editGroup);

    await controller.dialogContext.submit();

    expect(updateGroup).toHaveBeenCalledWith(
      editGroup.id,
      expect.objectContaining({
        force_openai_ultrafast: true,
        search_price_per_1k: -1,
        audio_realtime_price_per_min: 0,
        audio_tts_price_per_million_chars: -1,
        audio_stt_price_per_hour: -1,
        video_model_prices: {},
      }),
    );
  });

});
