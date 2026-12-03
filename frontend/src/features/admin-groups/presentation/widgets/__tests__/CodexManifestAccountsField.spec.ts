import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import CodexManifestAccountsField from "../CodexManifestAccountsField.vue";
import * as accounts from "@/features/admin-accounts/data/datasources/adminAccountsDatasource";

vi.mock("vue-i18n", () => ({ useI18n: () => ({ t: (key: string) => key }) }));
vi.mock("@/features/admin-accounts/data/datasources/adminAccountsDatasource", () => ({
  list: vi.fn(), getById: vi.fn(),
}));

afterEach(() => vi.useRealTimers());

it("keeps saved IDs and searches within the edited OpenAI group", async () => {
  vi.useFakeTimers();
  vi.mocked(accounts.getById).mockRejectedValue(new Error("fixture account unavailable"));
  vi.mocked(accounts.list).mockResolvedValue({ items: [{ id: 9, name: "Pinned Nine" }] } as Awaited<ReturnType<typeof accounts.list>>);
  const config = { enabled: true, account_ids: [4], fallback_to_scheduler: true };
  const wrapper = mount(CodexManifestAccountsField, { props: { groupId: 7, modelValue: config } });
  try {
    expect(wrapper.get('[data-testid="codex-manifest-selected-tags"]').text()).toContain("#4");
    const search = wrapper.get('[data-testid="codex-manifest-search"]');
    await search.trigger("focus");
    await search.setValue("Nine");
    await vi.advanceTimersByTimeAsync(300);
    await flushPromises();
    expect(accounts.list).toHaveBeenCalledWith(1, 20, { search: "Nine", platform: "openai", group: "7" }, { signal: expect.anything() });
    await wrapper.get('[data-testid="codex-manifest-dropdown"] button').trigger("click");
    expect(wrapper.emitted("update:modelValue")?.at(-1)).toEqual([{ ...config, account_ids: [4, 9] }]);
    await wrapper.setProps({ modelValue: { ...config, account_ids: [4, 9] } });
    expect(wrapper.get('[data-testid="codex-manifest-selected-tags"]').text()).toContain("Pinned Nine");
    await wrapper.get('[data-testid="codex-manifest-selected-tags"] button').trigger("click");
    expect(wrapper.emitted("update:modelValue")?.at(-1)).toEqual([{ ...config, account_ids: [9] }]);
  } finally {
    wrapper.unmount();
  }
});

it("shows account controls and validates empty selection only when enabled", async () => {
  const config = { enabled: false, account_ids: [], fallback_to_scheduler: false };
  const wrapper = mount(CodexManifestAccountsField, { props: { groupId: 7, modelValue: config } });
  try {
    expect(wrapper.find('[data-testid="codex-manifest-search"]').exists()).toBe(false);
    expect(wrapper.vm.validate()).toBe(true);
    await wrapper.get('[data-testid="codex-manifest-toggle"]').trigger('click');
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([{ ...config, enabled: true }]);
    await wrapper.setProps({ modelValue: { ...config, enabled: true } });
    await wrapper.get('[data-testid="codex-manifest-fallback-toggle"]').trigger('click');
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([{ ...config, enabled: true, fallback_to_scheduler: true }]);
    expect(wrapper.vm.validate()).toBe(false);
    await flushPromises();
    expect(wrapper.get('[role="alert"]').text()).toBe('admin.groups.codexModelsManifest.selectAtLeastOne');
    wrapper.vm.resetValidation();
    await flushPromises();
    expect(wrapper.find('[role="alert"]').exists()).toBe(false);
  } finally {
    wrapper.unmount();
  }
});

it("closes the empty search dropdown on outside click", async () => {
  vi.useFakeTimers();
  vi.mocked(accounts.list).mockResolvedValue({ items: [] } as Awaited<ReturnType<typeof accounts.list>>);
  const modelValue = { enabled: true, account_ids: [], fallback_to_scheduler: false };
  const wrapper = mount(CodexManifestAccountsField, { props: { groupId: 7, modelValue } });
  try {
    const search = wrapper.get('[data-testid="codex-manifest-search"]');
    await search.trigger('focus');
    await search.setValue('missing');
    await vi.advanceTimersByTimeAsync(300);
    expect(wrapper.get('[data-testid="codex-manifest-search-empty"]').text()).toContain('searchEmpty');
    document.body.click();
    await flushPromises();
    expect(wrapper.find('[data-testid="codex-manifest-dropdown"]').exists()).toBe(false);
  } finally {
    wrapper.unmount();
  }
});

it("keeps hidden automatic modes independently of pinned accounts", async () => {
  const config = { enabled: false, account_ids: [], fallback_to_scheduler: false };
  const wrapper = mount(CodexManifestAccountsField, { props: { modelValue: config } });
  await wrapper.get('[data-testid="codex-manifest-keep-hidden-auto-modes-toggle"]').trigger('click');
  expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([{ ...config, keep_hidden_auto_modes: true }]);
  wrapper.unmount();
});
