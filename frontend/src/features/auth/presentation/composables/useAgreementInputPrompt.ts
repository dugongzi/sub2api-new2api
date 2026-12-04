import { nextTick, type Ref } from 'vue'

export function useAgreementInputPrompt(visible: Ref<boolean>) {
  let pending: HTMLInputElement | null = null

  function promptForInput(event: Event) {
    const field = event.target
    if (visible.value || !(field instanceof HTMLInputElement) || !field.readOnly || field.disabled) return
    pending = field
    field.blur()
    visible.value = true
  }

  async function finishInputPrompt(accepted: boolean) {
    const field = pending
    pending = null
    visible.value = false
    if (accepted && field) {
      await nextTick()
      if (field.isConnected && !field.readOnly && !field.disabled) field.focus()
    }
  }

  return { promptForInput, finishInputPrompt }
}
