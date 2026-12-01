import type { Ref } from 'vue'
import type { useI18n } from 'vue-i18n'
import type { ModelMapping } from '../accountFormPolicy'

type Translate = ReturnType<typeof useI18n>['t']

type BulkEditModelMappingsOptions = {
  modelMappings: Ref<ModelMapping[]>
  openAICompactModelMappings: Ref<ModelMapping[]>
  showInfo: (message: string) => void
  t: Translate
}

export function useBulkEditModelMappings({
  modelMappings,
  openAICompactModelMappings,
  showInfo,
  t
}: BulkEditModelMappingsOptions) {
  const addModelMapping = () => {
    modelMappings.value.push({ from: '', to: '' })
  }

  const removeModelMapping = (index: number) => {
    modelMappings.value.splice(index, 1)
  }

  const addOpenAICompactModelMapping = () => {
    openAICompactModelMappings.value.push({ from: '', to: '' })
  }

  const removeOpenAICompactModelMapping = (index: number) => {
    openAICompactModelMappings.value.splice(index, 1)
  }

  const addPresetMapping = (from: string, to: string) => {
    const exists = modelMappings.value.some((mapping) => mapping.from === from)
    if (exists) {
      showInfo(t('admin.accounts.mappingExists', { model: from }))
      return
    }
    modelMappings.value.push({ from, to })
  }

  return {
    addModelMapping,
    addOpenAICompactModelMapping,
    addPresetMapping,
    removeModelMapping,
    removeOpenAICompactModelMapping
  }
}
