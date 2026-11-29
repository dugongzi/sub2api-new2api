import { shallowMount } from "@vue/test-utils";
import { describe, expect, it, vi } from "vitest";
import GroupModelPricingEntry from "../presentation/widgets/GroupModelPricingEntry.vue";
import {
  createGroupPricingEntry,
  type GroupPricingFormEntry,
} from "../presentation/groupsModelPricing";

vi.mock("vue-i18n", async (importOriginal) => ({
  ...(await importOriginal<typeof import("vue-i18n")>()),
  useI18n: () => ({ t: (key: string) => key }),
}));

const mountEntry = (
  overrides: Partial<GroupPricingFormEntry> = {},
  billingMode: GroupPricingFormEntry["billing_mode"] = "token",
) =>
  shallowMount(GroupModelPricingEntry, {
    props: {
      // 空模型条目默认展开，便于直接操作倍率输入框。
      entry: { ...createGroupPricingEntry(), billing_mode: billingMode, ...overrides },
      platform: "openai",
    },
  });

const lastUpdate = (wrapper: ReturnType<typeof mountEntry>) =>
  wrapper.emitted("update")!.at(-1)![0] as GroupPricingFormEntry;

describe("GroupModelPricingEntry reasoning effort multipliers", () => {
  it.each(["token", "per_request", "image", "video"] as const)(
    "renders every reasoning level for %s pricing",
    (billingMode) => {
      const wrapper = mountEntry({}, billingMode);
      expect(
        wrapper
          .findAll("[data-reasoning-effort]")
          .map((input) => input.attributes("data-reasoning-effort")),
      ).toEqual(["none", "minimal", "low", "medium", "high", "xhigh", "max"]);
    },
  );

  it("edits levels independently, then clears individual and all overrides", async () => {
    const wrapper = mountEntry({
      reasoning_effort_multipliers: { high: 1.5, max: 3 },
    });

    await wrapper.get('[data-reasoning-effort="high"]').setValue("0.75");
    expect(lastUpdate(wrapper).reasoning_effort_multipliers).toEqual({
      high: "0.75",
      max: 3,
    });
    await wrapper.setProps({ entry: lastUpdate(wrapper) });

    await wrapper.get('[data-reasoning-effort="max"]').setValue("");
    expect(lastUpdate(wrapper).reasoning_effort_multipliers).toEqual({
      high: "0.75",
    });
    await wrapper.setProps({ entry: lastUpdate(wrapper) });

    await wrapper
      .get('[data-testid="reasoning-effort-multipliers"] button')
      .trigger("click");
    expect(lastUpdate(wrapper).reasoning_effort_multipliers).toBeNull();
  });

  it("clearing the last configured level restores default billing", async () => {
    const wrapper = mountEntry({ reasoning_effort_multipliers: { max: 3 } });
    await wrapper.get('[data-reasoning-effort="max"]').setValue("");
    expect(lastUpdate(wrapper).reasoning_effort_multipliers).toBeNull();
  });

  it("marks invalid multipliers and shows a validation error", () => {
    const wrapper = mountEntry({
      reasoning_effort_multipliers: { high: 0, max: 2 },
    });
    expect(
      wrapper.get('[data-reasoning-effort="high"]').attributes("aria-invalid"),
    ).toBe("true");
    expect(
      wrapper.get('[data-reasoning-effort="max"]').attributes("aria-invalid"),
    ).toBe("false");
    expect(wrapper.get('[role="alert"]').text()).toContain(
      "reasoningEffortMultiplierPositive",
    );
  });
});
