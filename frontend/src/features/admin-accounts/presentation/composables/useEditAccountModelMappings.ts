import type { Ref } from 'vue'
import type { useI18n } from 'vue-i18n'
import {
  addEmptyModelMapping,
  addPresetModelMapping,
  removeModelMapping as removeModelMappingAt,
  type ModelMapping,
} from '../accountFormPolicy'

type Translate = ReturnType<typeof useI18n>['t']

type UseEditAccountModelMappingsOptions = {
  antigravityModelMappings: Ref<ModelMapping[]>
  modelMappings: Ref<ModelMapping[]>
  openAICompactModelMappings: Ref<ModelMapping[]>
  showInfo: (message: string) => void
  t: Translate
}

export function useEditAccountModelMappings({
  antigravityModelMappings,
  modelMappings,
  openAICompactModelMappings,
  showInfo,
  t,
}: UseEditAccountModelMappingsOptions) {
  const addModelMapping = () => {
    addEmptyModelMapping(modelMappings.value)
  }

  const removeModelMapping = (index: number) => {
    removeModelMappingAt(modelMappings.value, index)
  }

  const addPresetMapping = (from: string, to: string) => {
    if (!addPresetModelMapping(modelMappings.value, from, to)) {
      showInfo(t('admin.accounts.mappingExists', { model: from }))
    }
  }

  const addAntigravityModelMapping = () => {
    addEmptyModelMapping(antigravityModelMappings.value)
  }

  const addOpenAICompactModelMapping = () => {
    addEmptyModelMapping(openAICompactModelMappings.value)
  }

  const removeOpenAICompactModelMapping = (index: number) => {
    removeModelMappingAt(openAICompactModelMappings.value, index)
  }

  const removeAntigravityModelMapping = (index: number) => {
    removeModelMappingAt(antigravityModelMappings.value, index)
  }

  const addAntigravityPresetMapping = (from: string, to: string) => {
    if (!addPresetModelMapping(antigravityModelMappings.value, from, to)) {
      showInfo(t('admin.accounts.mappingExists', { model: from }))
    }
  }

  return {
    addAntigravityModelMapping,
    addAntigravityPresetMapping,
    addModelMapping,
    addOpenAICompactModelMapping,
    addPresetMapping,
    removeAntigravityModelMapping,
    removeModelMapping,
    removeOpenAICompactModelMapping,
  }
}
