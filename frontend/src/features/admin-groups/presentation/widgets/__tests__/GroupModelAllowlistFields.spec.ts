import { mount } from "@vue/test-utils";
import { computed, reactive, ref } from "vue";
import { describe, expect, it, vi } from "vitest";
vi.mock("vue-i18n", () => ({ useI18n: () => ({ t: (key: string) => key }) }));

import GroupModelAllowlistFields from "@/features/admin-groups/presentation/widgets/GroupModelAllowlistFields.vue";
import {
  addCustomModelAllowlistItem as addModelAllowlistEntry,
  createModelAllowlistState,
  setModelAllowlistCandidates,
} from "@/features/admin-groups/presentation/groupModelAllowlist";
import type { GroupEditorDialogContext } from "@/features/admin-groups/presentation/groupEditorContext";

function mountFields() {
  const modelAllowlistState = reactive(
    createModelAllowlistState({ enabled: true, models: ["Saved-Model"] }),
  );
  setModelAllowlistCandidates(modelAllowlistState, ["Saved-Model", "candidate-model"]);
  const modelAllowlistCustomEntry = ref("");
  const modelAllowlistCustomError = ref<"empty" | "duplicate" | null>(null);
  const addCustomModelAllowlistItem = () => {
    const error = addModelAllowlistEntry(
      modelAllowlistState,
      modelAllowlistCustomEntry.value,
    );
    if (error) {
      modelAllowlistCustomError.value = error;
      return;
    }
    modelAllowlistCustomEntry.value = "";
    modelAllowlistCustomError.value = null;
  };
  const context = {
    modelAllowlistState,
    modelAllowlistLoading: ref(false),
    modelAllowlistSelectedCount: computed(
      () => modelAllowlistState.items.filter((item) => item.selected).length,
    ),
    modelAllowlistCustomEntry,
    modelAllowlistCustomError,
    addCustomModelAllowlistItem,
    moveModelAllowlistItem: (from: number, to: number) => {
      const [item] = modelAllowlistState.items.splice(from, 1);
      modelAllowlistState.items.splice(to, 0, item);
    },
  } as unknown as GroupEditorDialogContext;

  return mount(GroupModelAllowlistFields, {
    props: { context },
    global: {
      stubs: { Icon: true },
      mocks: { $t: (key: string) => key },
    },
  });
}

describe("GroupModelAllowlistFields", () => {
  it("shows empty and duplicate validation messages", async () => {
    const wrapper = mountFields();
    const input = wrapper.get('input[type="text"]');
    const add = wrapper.get("button.bg-primary-600");

    await input.setValue("   ");
    await add.trigger("click");
    expect(wrapper.get('[role="alert"]').text()).toContain(
      "admin.groups.modelAllowlist.errors.empty",
    );

    await input.setValue("sAvEd-mOdEl");
    await add.trigger("click");
    expect(wrapper.get('[role="alert"]').text()).toContain(
      "admin.groups.modelAllowlist.errors.duplicate",
    );
  });

  it("adds custom wildcard entries on Enter as selected rows and clears the input", async () => {
    const wrapper = mountFields();
    const input = wrapper.get('input[type="text"]');

    await input.setValue("  model-*-custom  ");
    await input.trigger("keydown.enter");

    expect(wrapper.text()).toContain("model-*-custom");
    expect((input.element as HTMLInputElement).value).toBe("");
    expect(wrapper.findAll('input[type="checkbox"]').at(-1)?.element).toMatchObject({
      checked: true,
    });
    expect(wrapper.find('[role="alert"]').exists()).toBe(false);
  });
});