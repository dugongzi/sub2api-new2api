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
