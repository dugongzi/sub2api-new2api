import { mount } from "@vue/test-utils";
import { computed, reactive } from "vue";
import { describe, expect, it, vi } from "vitest";
import { createEditGroupFormState } from "../../composables/groupEditorFormSupport";
import type { GroupEditorDialogContext } from "../../groupEditorContext";
import { createVideoModelPricesForm } from "../../groupsVideoModelPricing";
import GroupEditorMediaPricingFields from "../GroupEditorMediaPricingFields.vue";

vi.mock("vue-i18n", () => ({ useI18n: () => ({ t: (key: string) => key }) }));

describe("GroupEditorMediaPricingFields video model prices", () => {
  it("hydrates the saved zero price and lets the editor clear a model cell", async () => {
    const form = reactive(createEditGroupFormState());
    form.platform = "grok";
    form.video_model_prices = createVideoModelPricesForm({
      "grok-imagine-video": { "480p": 0, "720p": 0.07 },
    });
    const context = {
      form,
      imageFinalPricePreview: computed(() => []),
      videoFinalPricePreview: computed(() => []),
    } as unknown as Pick<
      GroupEditorDialogContext,
      "form" | "imageFinalPricePreview" | "videoFinalPricePreview"
    >;
    const wrapper = mount(GroupEditorMediaPricingFields, {
      props: { context },
    });

    const zeroPrice = wrapper.get(
      '[data-testid="grok-video-price-grok-imagine-video-480p"]',
    );
    expect((zeroPrice.element as HTMLInputElement).value).toBe("0");
    await zeroPrice.setValue("");
    expect(form.video_model_prices["grok-imagine-video"]["480p"]).toBe("");
  });
});
