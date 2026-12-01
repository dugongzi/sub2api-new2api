import { mount } from "@vue/test-utils";
import { reactive } from "vue";
import { describe, expect, it, vi } from "vitest";
import { createCreateGroupFormState } from "../../composables/groupEditorFormSupport";
import type { GroupEditorDialogContext } from "../../groupEditorContext";
import GroupEditorExplicitPricingFields from "../GroupEditorExplicitPricingFields.vue";

vi.mock("vue-i18n", () => ({ useI18n: () => ({ t: (key: string) => key }) }));

describe("GroupEditorExplicitPricingFields", () => {
  it("edits all Grok explicit prices and keeps an explicit zero", async () => {
    const form = reactive(createCreateGroupFormState());
    form.platform = "grok";
    const context = { form } as unknown as Pick<
      GroupEditorDialogContext,
      "form"
    >;
    const wrapper = mount(GroupEditorExplicitPricingFields, {
      props: { context },
    });

    expect(wrapper.findAll('[data-testid^="group-"]').length).toBe(4);
    const searchPrice = wrapper.get('[data-testid="group-search-price-per-1k"]');
    await searchPrice.setValue("0");
    expect(form.search_price_per_1k).toBe(0);

    await wrapper.get('[data-testid="group-audio-realtime-price"]').setValue("0.5");
    await wrapper.get('[data-testid="group-audio-tts-price"]').setValue("1.25");
    await wrapper.get('[data-testid="group-audio-stt-price"]').setValue("2");
    expect(form).toMatchObject({
      audio_realtime_price_per_min: 0.5,
      audio_tts_price_per_million_chars: 1.25,
      audio_stt_price_per_hour: 2,
    });
  });

  it("does not show Grok-only explicit prices on another platform", () => {
    const form = reactive(createCreateGroupFormState());
    const wrapper = mount(GroupEditorExplicitPricingFields, {
      props: { context: { form } as unknown as Pick<GroupEditorDialogContext, "form"> },
    });

    expect(wrapper.find('[data-testid="grok-explicit-pricing"]').exists()).toBe(false);
  });
});
