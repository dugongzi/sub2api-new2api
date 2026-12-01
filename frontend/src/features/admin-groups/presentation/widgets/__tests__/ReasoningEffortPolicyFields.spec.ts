import { mount } from "@vue/test-utils";
import { describe, expect, it, vi } from "vitest";

import ReasoningEffortPolicyFields from "../ReasoningEffortPolicyFields.vue";
import { createReasoningEffortMappingRow } from "../../groupsReasoningEffort";

vi.mock("vue-i18n", async () => {
  const actual = await vi.importActual<typeof import("vue-i18n")>("vue-i18n");
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  };
});

describe("ReasoningEffortPolicyFields", () => {
  it("offers none only as a mapping source and deny only as a mapping target", () => {
    const mapping = createReasoningEffortMappingRow({
      from: "none",
      to: "low",
    });
    const wrapper = mount(ReasoningEffortPolicyFields, {
      props: {
        idPrefix: "edit-group-reasoning",
        platform: "openai",
        maxEffort: "",
        overLimit: "downgrade",
        mappings: [mapping],
      },
      global: {
        stubs: {
          Icon: true,
          Select: {
            props: ["id", "options"],
            template:
              '<div :id="id"><span v-for="option in options" :key="option.value" :data-value="option.value" /></div>',
          },
        },
      },
    });

    const optionValues = (id: string) =>
      wrapper
        .get(`#${id}`)
        .findAll("[data-value]")
        .map((option) => option.attributes("data-value"));

    expect(optionValues("edit-group-reasoning-max-effort")).not.toContain("none");
    expect(optionValues("edit-group-reasoning-max-effort")).not.toContain("deny");
    expect(optionValues(`edit-group-reasoning-${mapping.id}-from`)).toContain("none");
    expect(optionValues(`edit-group-reasoning-${mapping.id}-from`)).not.toContain("deny");
    expect(optionValues(`edit-group-reasoning-${mapping.id}-to`)).not.toContain("none");
    expect(optionValues(`edit-group-reasoning-${mapping.id}-to`)).toContain("deny");
  });

  it("renders model scope fields for non-global mappings", () => {
    const mapping = createReasoningEffortMappingRow({
      from: "max",
      to: "low",
      match_type: "prefix",
      model: "gpt",
    });
    const wrapper = mount(ReasoningEffortPolicyFields, {
      props: {
        idPrefix: "create-group-reasoning",
        platform: "openai",
        maxEffort: "",
        overLimit: "downgrade",
        mappings: [mapping],
      },
      global: {
        stubs: {
          Icon: { props: ["name"], template: '<i :data-icon="name" />' },
          Select: {
            props: ["id", "modelValue", "placeholder"],
            template:
              '<input :id="id" :value="modelValue ?? \'\'" :placeholder="placeholder" />',
          },
        },
      },
    });

    expect(wrapper.text()).toContain("admin.groups.form.reasoningEffortMatchType");
    expect(wrapper.text()).toContain("admin.groups.form.reasoningEffortModelScope");
    expect(wrapper.text()).toContain("admin.groups.form.reasoningEffortFrom");
    expect(wrapper.text()).toContain("admin.groups.form.reasoningEffortTo");
    expect(wrapper.text()).toContain("admin.groups.form.addReasoningEffortMapping");

    const modelInput = wrapper.get(`#create-group-reasoning-${mapping.id}-model`);
    expect(modelInput.element).toMatchObject({
      value: "gpt",
      placeholder: "admin.groups.form.reasoningEffortModelScopePlaceholder",
    });
  });

  it("emits a new global mapping row with empty source and target", async () => {
    const wrapper = mount(ReasoningEffortPolicyFields, {
      props: {
        idPrefix: "edit-group-reasoning",
        platform: "openai",
        maxEffort: "",
        overLimit: "downgrade",
        mappings: [],
      },
      global: {
        stubs: {
          Icon: { props: ["name"], template: '<i :data-icon="name" />' },
          Select: { template: "<div />" },
        },
      },
    });

    await wrapper.get("button").trigger("click");

    const emitted = wrapper.emitted("update:mappings");
    expect(emitted).toHaveLength(1);
    expect(emitted?.[0]?.[0]).toEqual([
      expect.objectContaining({
        match_type: "all",
        model: "",
        from: "",
        to: "",
      }),
    ]);
  });
});
