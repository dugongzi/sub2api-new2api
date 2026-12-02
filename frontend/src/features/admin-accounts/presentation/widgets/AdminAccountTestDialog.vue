<template>
  <BaseDialog
    :show="show"
    :title="t('admin.accounts.testAccountConnection')"
    width="normal"
    @close="handleClose"
  >
    <div class="space-y-4">
      <!-- Account Info Card -->
      <div
        v-if="account"
        class="flex items-center justify-between rounded-xl border border-gray-200 bg-gradient-to-r from-gray-50 to-gray-100 p-3 dark:border-dark-500 dark:from-dark-700 dark:to-dark-600"
      >
        <div class="flex items-center gap-3">
          <div
            class="flex h-10 w-10 items-center justify-center rounded-lg bg-gradient-to-br from-primary-500 to-primary-600"
          >
            <Icon name="play" size="md" class="text-white" :stroke-width="2" />
          </div>
          <div>
            <div class="font-semibold text-gray-900 dark:text-gray-100">{{ account.name }}</div>
            <div class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
              <span
                class="rounded bg-gray-200 px-1.5 py-0.5 text-[10px] font-medium uppercase dark:bg-dark-500"
              >
                {{ account.type }}
              </span>
              <span>{{ t('admin.accounts.account') }}</span>
            </div>
          </div>
        </div>
        <span
          :class="[
            'rounded-full px-2.5 py-1 text-xs font-semibold',
            account.status === 'active'
              ? 'bg-green-100 text-green-700 dark:bg-green-500/20 dark:text-green-400'
              : 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-400'
          ]"
        >
          {{ account.status }}
        </span>
      </div>

      <label v-if="isGrokKey" class="block space-y-1.5">
        <span>{{ t('admin.accounts.grok.testMode') }}</span>
        <select v-model="grokMode" class="input" data-testid="grok-mode" :disabled="status === 'connecting'">
          <option v-for="option in grokModes" :key="option.value" :value="option.value">{{ option.label }}</option>
        </select>
      </label>
      <label v-if="wantsImage || wantsAudio" class="block space-y-1.5">
        <span>{{ wantsAudio ? t('admin.accounts.grok.uploadAudio') : t('admin.accounts.grok.uploadImage') }}</span>
        <input :key="grokMode" type="file" :accept="wantsAudio ? 'audio/wav,audio/x-wav' : 'image/png,image/jpeg,image/webp'"
          :disabled="status === 'connecting'" @change="chooseFile" />
        <span aria-live="polite" data-testid="upload-filename">{{ uploadFilename ? t('common.selectedFile', { name: uploadFilename }) : t('common.noFileSelected') }}</span>
        <span v-if="fileError" role="alert" class="block text-red-600">{{ fileError }}</span>
      </label>
      <div v-if="needsModel" class="space-y-1.5">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.accounts.selectTestModel') }}
        </label>
        <Select
          v-model="selectedModelId"
          :options="testModels"
          :disabled="loadingModels || status === 'connecting'"
          value-key="id"
          label-key="display_name"
          :placeholder="loadingModels ? t('common.loading') + '...' : t('admin.accounts.selectTestModel')"
        />
      </div>

      <GPTImageOutputFields v-if="supportsOpenAIImageTest && supportsGPTImage26Output(selectedModelId)" v-model="imageOutput" :disabled="status === 'connecting'" />

      <div v-if="isOpenAIAccount && !supportsImageTest && !supportsVideoTest" class="space-y-1.5">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
          {{ t('admin.accounts.openai.testMode') }}
        </label>
        <Select
          v-model="testMode"
          :options="openAITestModeOptions"
          :disabled="status === 'connecting'"
        />
      </div>

      <div v-if="!supportsVideoTest && (supportsImageTest || showTextPrompt || wantsPrompt)" class="space-y-1.5">
        <TextArea
          v-model="testPrompt"
          :label="wantsPrompt ? grokLabel : supportsImageTest ? t('admin.accounts.imagePromptLabel') : t('admin.accounts.customPromptLabel')"
          :placeholder="wantsPrompt ? grokLabel : supportsImageTest ? t('admin.accounts.imagePromptPlaceholder') : t('admin.accounts.customPromptPlaceholder')"
          :hint="wantsPrompt ? '' : supportsImageTest ? t('admin.accounts.imageTestHint') : t('admin.accounts.customPromptHint')"
          :disabled="status === 'connecting'"
          rows="3"
        />
      </div>

      <div
        v-if="supportsVideoTest"
        class="flex items-center gap-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2.5 text-sm text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300"
      >
        <Icon name="infoCircle" size="sm" :stroke-width="2" />
        <span>{{ t('admin.accounts.videoTestUnsupported') }}</span>
      </div>

      <!-- Terminal Output -->
      <div class="group relative">
        <div
          ref="terminalRef"
          class="max-h-[240px] min-h-[120px] overflow-y-auto rounded-xl border border-gray-700 bg-gray-900 p-4 font-mono text-sm dark:border-gray-800 dark:bg-black"
        >
          <!-- Status Line -->
          <div v-if="status === 'idle'" class="flex items-center gap-2 text-gray-500">
            <Icon name="play" size="sm" :stroke-width="2" />
            <span>{{ t('admin.accounts.readyToTest') }}</span>
          </div>
          <div v-else-if="status === 'connecting'" class="flex items-center gap-2 text-yellow-400">
            <Icon name="refresh" size="sm" class="animate-spin" :stroke-width="2" />
            <span>{{ t('admin.accounts.connectingToApi') }}</span>
          </div>

          <!-- Output Lines -->
          <div v-for="(line, index) in outputLines" :key="index" :class="line.class">
            {{ line.text }}
          </div>

          <!-- Streaming Content -->
          <div v-if="streamingContent" class="text-green-400">
            {{ streamingContent }}<span class="animate-pulse">_</span>
          </div>

          <!-- Result Status -->
          <div
            v-if="status === 'success'"
            class="mt-3 flex items-center gap-2 border-t border-gray-700 pt-3 text-green-400"
          >
            <Icon name="check" size="sm" :stroke-width="2" />
            <span>{{ t('admin.accounts.testCompleted') }}</span>
          </div>
          <div
            v-else-if="status === 'error'"
            class="mt-3 flex items-center gap-2 border-t border-gray-700 pt-3 text-red-400"
          >
            <Icon name="x" size="sm" :stroke-width="2" />
            <span>{{ errorMessage }}</span>
          </div>
        </div>

        <!-- Copy Button -->
        <button
          v-if="outputLines.length > 0"
          @click="copyOutput"
          class="absolute right-2 top-2 rounded-lg bg-gray-800/80 p-1.5 text-gray-400 opacity-0 transition-all hover:bg-gray-700 hover:text-white group-hover:opacity-100"
          :title="t('admin.accounts.copyOutput')"
        >
          <Icon name="link" size="sm" :stroke-width="2" />
        </button>
      </div>

      <div v-if="generatedImages.length > 0" class="space-y-2">
        <div class="text-xs font-medium text-gray-600 dark:text-gray-300">
          {{ t('admin.accounts.imagePreview') }}
        </div>
        <div class="flex flex-wrap justify-center gap-3">
          <div
            v-for="(image, index) in generatedImages"
            :key="`${image.url}-${index}`"
            class="group/img relative cursor-pointer overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm transition hover:border-primary-300 hover:shadow-md dark:border-dark-500 dark:bg-dark-700"
            @click="previewImageUrl = image.url"
          >
            <img :src="image.url" :alt="t('admin.accounts.imagePreviewAlt', { index: index + 1 })" class="max-h-[360px] w-full object-contain" />
            <div class="absolute inset-0 flex items-center justify-center bg-black/0 transition-colors group-hover/img:bg-black/20">
              <Icon name="eye" size="lg" class="text-white opacity-0 drop-shadow-lg transition-opacity group-hover/img:opacity-100" :stroke-width="2" />
            </div>
            <div class="border-t border-gray-100 px-3 py-1.5 text-xs text-gray-500 dark:border-dark-500 dark:text-gray-300">
              {{ image.mimeType || 'image/*' }}
              <a :href="image.url" :download="`image-test-${index + 1}.${imageOutputExtension(image.mimeType)}`" class="ml-3 text-primary-600 hover:underline" @click.stop>{{ t('common.imageOutput.download') }}</a>
            </div>
          </div>
        </div>
      </div>

      <audio v-if="audioResult" :src="audioResult" controls preload="none" />
      <video v-if="videoResult" :src="videoResult" controls preload="none" crossorigin="anonymous" />

      <!-- Image Lightbox -->
      <Teleport to="body">
        <Transition name="fade">
          <div
            v-if="previewImageUrl"
            class="fixed inset-0 z-[100] flex items-center justify-center bg-black/80 p-4"
            @click.self="previewImageUrl = ''"
          >
            <button
              class="absolute right-4 top-4 rounded-full bg-black/50 p-2 text-white transition-colors hover:bg-black/70"
              @click="previewImageUrl = ''"
            >
              <Icon name="x" size="lg" :stroke-width="2" />
            </button>
            <img
              :src="previewImageUrl"
              :alt="t('admin.accounts.imageLightboxAlt')"
              class="max-h-[90vh] max-w-[90vw] rounded-lg object-contain shadow-2xl"
            />
          </div>
        </Transition>
      </Teleport>

      <!-- Test Info -->
      <div class="flex items-center justify-between px-1 text-xs text-gray-500 dark:text-gray-400">
        <div class="flex items-center gap-3">
          <span class="flex items-center gap-1">
            <Icon name="grid" size="sm" :stroke-width="2" />
            {{ t('admin.accounts.testModel') }}
          </span>
        </div>
        <span class="flex items-center gap-1">
          <Icon name="chat" size="sm" :stroke-width="2" />
          {{
            isGrokKey ? grokLabel : supportsImageTest
              ? t('admin.accounts.imageTestMode')
              : t('admin.accounts.testPrompt', { prompt: effectiveTestPrompt })
          }}
        </span>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button
          @click="handleClose"
          class="rounded-lg bg-gray-100 px-4 py-2 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-200 dark:bg-dark-600 dark:text-gray-300 dark:hover:bg-dark-500"
        >
          {{ t('common.close') }}
        </button>
        <button
          v-if="!supportsVideoTest"
          @click="startTest"
          :disabled="status === 'connecting' || !canStart"
          :class="[
            'flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-medium transition-all',
            status === 'connecting' || !selectedModelId
              ? 'cursor-not-allowed bg-primary-400 text-white'
              : status === 'success'
                ? 'bg-green-500 text-white hover:bg-green-600'
                : status === 'error'
                  ? 'bg-orange-500 text-white hover:bg-orange-600'
                  : 'bg-primary-500 text-white hover:bg-primary-600'
          ]"
        >
          <Icon
            v-if="status === 'connecting'"
            name="refresh"
            size="sm"
            class="animate-spin"
            :stroke-width="2"
          />
          <Icon v-else-if="status === 'idle'" name="play" size="sm" :stroke-width="2" />
          <Icon v-else name="refresh" size="sm" :stroke-width="2" />
          <span>
            {{
              status === 'connecting'
                ? t('admin.accounts.testing')
                : status === 'idle'
                  ? t('admin.accounts.startTest')
                  : t('admin.accounts.retry')
            }}
          </span>
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch, nextTick, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/common/widgets/feedback/BaseDialog.vue'
import Select from '@/common/widgets/forms/Select.vue'
import TextArea from '@/common/widgets/forms/TextArea.vue'
import GPTImageOutputFields from '@/common/widgets/forms/GPTImageOutputFields.vue'
import { supportsGPTImage26Output, imageOutputExtension, type GPTImageOutputOptions } from '@/core/utils/gptImageOutput'
import { Icon } from '@/common/widgets/icons'
import { useClipboard } from '@/common/composables/useClipboard'
import { buildApiUrl } from '@/core/networks/client'
import { ADMIN_UI_REQUEST_HEADER } from '@/core/networks/adminUIRequest'
import { getAccessToken } from '@/core/networks/tokenStore'
import { getAvailableModels } from '@/features/admin-accounts/data/datasources/adminAccountQueries'
import {
  isMediaStudioImageModel,
  isMediaStudioVideoModel
} from '@/features/custom-model-config/domain/services/modelCapabilityService'
import type { Account } from '@/types'
import type { AccountConnectionTestEvent, ClaudeModel } from '@/features/admin-accounts/data/dtos/adminAccountDtos'

const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const imageOutput = ref<GPTImageOutputOptions>({})

interface OutputLine {
  text: string
  class: string
}

interface PreviewImage {
  url: string
  mimeType?: string
}

const props = defineProps<{
  show: boolean
  account: Account | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const terminalRef = ref<HTMLElement | null>(null)
const status = ref<'idle' | 'connecting' | 'success' | 'error'>('idle')
const outputLines = ref<OutputLine[]>([])
const streamingContent = ref('')
const errorMessage = ref('')
const availableModels = ref<ClaudeModel[]>([])
const selectedModelId = ref('')
const testPrompt = ref('')
const loadingModels = ref(false)
let abortController: AbortController | null = null
let loadVersion = 0
const generatedImages = ref<PreviewImage[]>([])
const previewImageUrl = ref('')
type OpenAITestMode = 'default' | 'responses' | 'chat_completions' | 'compact'

const testMode = ref<OpenAITestMode>('default')
const isOpenAIAccount = computed(() => props.account?.platform === 'openai')
const openAITestModeOptions = computed(() => {
  const options = [{ value: 'default', label: t('admin.accounts.openai.testModeDefault') }]
  if (props.account?.type === 'apikey') {
    options.push({ value: 'responses', label: t('admin.accounts.openai.testModeResponses') })
    options.push({
      value: 'chat_completions',
      label: t('admin.accounts.openai.testModeChatCompletions')
    })
  }
  options.push({ value: 'compact', label: t('admin.accounts.openai.testModeCompact') })
  return options
})
const prioritizedGeminiModels = ['gemini-3.1-flash-image', 'gemini-2.5-flash-image', 'gemini-3.5-flash', 'gemini-2.5-flash', 'gemini-2.5-pro', 'gemini-3-flash-preview', 'gemini-3-pro-preview', 'gemini-2.0-flash']
const supportsGeminiImageTest = computed(() => {
  const modelID = selectedModelId.value.toLowerCase()
  const isGeminiAccount =
    props.account?.platform === 'gemini' ||
    props.account?.platform === 'antigravity'
  if (!isGeminiAccount) return false

  return (
    (modelID.startsWith('gemini-') && modelID.includes('-image')) ||
    isMediaStudioImageModel(selectedModelId.value)
  )
})

const supportsOpenAIImageTest = computed(() => {
  return (
    props.account?.platform === 'openai' &&
    isMediaStudioImageModel(selectedModelId.value)
  )
})

const supportsImageTest = computed(() => supportsGeminiImageTest.value || supportsOpenAIImageTest.value)
type GrokMode = 'text' | 'image' | 'video' | 'search' | 'tts' | 'stt' | 'realtime'
const grokMode = ref<GrokMode>('text')
const isGrokKey = computed(() => props.account?.platform === 'grok' && props.account.type === 'apikey')
const grokModes = computed(() => [
  { value: 'text', label: t('admin.accounts.grok.text') },
  { value: 'image', label: t('admin.accounts.grok.image') },
  { value: 'video', label: t('admin.accounts.grok.video') },
  { value: 'search', label: t('admin.accounts.grok.search') },
  { value: 'tts', label: t('admin.accounts.grok.tts') },
  { value: 'stt', label: t('admin.accounts.grok.stt') },
  { value: 'realtime', label: t('admin.accounts.grok.realtime') },
].filter(option => props.account?.extra?.grok_media_eligible !== false || !['image', 'video'].includes(option.value)))
const grokLabel = computed(() => grokModes.value.find(option => option.value === grokMode.value)?.label || '')
const wantsImage = computed(() => isGrokKey.value && ['image', 'video'].includes(grokMode.value))
const wantsAudio = computed(() => isGrokKey.value && grokMode.value === 'stt')
const wantsPrompt = computed(() => isGrokKey.value && ['image', 'video', 'search', 'tts'].includes(grokMode.value))
const needsModel = computed(() => !isGrokKey.value || grokMode.value === 'text' || wantsImage.value)
const testModels = computed(() => isGrokKey.value ? availableModels.value.filter(model => {
  if (grokMode.value === 'video') return isMediaStudioVideoModel(model.id)
  if (grokMode.value === 'image') return isMediaStudioImageModel(model.id)
  return !isMediaStudioImageModel(model.id) && !isMediaStudioVideoModel(model.id)
}) : availableModels.value)
const supportsVideoTest = computed(() => !isGrokKey.value && isMediaStudioVideoModel(selectedModelId.value))
const upload = ref('')
const uploadFilename = ref('')
const fileError = ref('')
const readingFile = ref(false)
const audioResult = ref('')
const videoResult = ref('')
let fileVersion = 0
const canStart = computed(() => (!needsModel.value || !!selectedModelId.value) && !readingFile.value && !fileError.value &&
  (!wantsAudio.value || !!upload.value) && (!wantsPrompt.value || !!testPrompt.value.trim()))
function clearFile() {
  fileVersion++
  uploadFilename.value = ''
  upload.value = fileError.value = ''
  readingFile.value = false
}
function chooseFile(event: Event) {
  clearFile()
  const version = fileVersion
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  const mime = file.type === 'audio/x-wav' ? 'audio/wav' : file.type
  if (!file.size || file.size > 4 * 1024 * 1024 || !(wantsAudio.value ? ['audio/wav'] : ['image/png', 'image/jpeg', 'image/webp']).includes(mime)) {
    fileError.value = t('admin.accounts.grok.invalidFile')
    return
  }
  uploadFilename.value = file.name
  const reader = new FileReader()
  readingFile.value = true
  reader.onloadend = () => {
    if (version !== fileVersion) return
    readingFile.value = false
    if (typeof reader.result !== 'string') fileError.value = t('admin.accounts.grok.invalidFile')
    else upload.value = reader.result.replace(/^data:audio\/x-wav;/, 'data:audio/wav;')
  }
  reader.readAsDataURL(file)
}
watch(grokMode, () => {
  abortStream()
  clearFile()
  resetState()
  testPrompt.value = ''
  selectedModelId.value = testModels.value[0]?.id || ''
})
const showTextPrompt = computed(() => isOpenAIAccount.value && testMode.value !== 'compact')
const effectiveTestPrompt = computed(() => testPrompt.value.trim() || 'hi')

const sortTestModels = (models: ClaudeModel[]) => {
  const priorityMap = new Map(prioritizedGeminiModels.map((id, index) => [id, index]))

  return [...models].sort((a, b) => {
    const aPriority = priorityMap.get(a.id) ?? Number.MAX_SAFE_INTEGER
    const bPriority = priorityMap.get(b.id) ?? Number.MAX_SAFE_INTEGER
    if (aPriority !== bPriority) return aPriority - bPriority
    return 0
  })
}

watch(selectedModelId, () => {
  if (supportsImageTest.value && !testPrompt.value.trim()) {
    testPrompt.value = t('admin.accounts.imagePromptDefault')
  }
})

const loadAvailableModels = async () => {
  if (!props.account) return

  const version = ++loadVersion
  availableModels.value = []
  loadingModels.value = true
  selectedModelId.value = '' // Reset selection before loading
  try {
    const models = await getAvailableModels(props.account.id)
    if (version !== loadVersion) return
    availableModels.value = props.account.platform === 'gemini' || props.account.platform === 'antigravity'
      ? sortTestModels(models)
      : models
    // Default selection by platform
    if (availableModels.value.length > 0) {
      if (isGrokKey.value) {
        selectedModelId.value = testModels.value.find(m => m.id.startsWith('grok'))?.id || testModels.value[0]?.id || ''
      } else if (props.account.platform === 'gemini') {
        selectedModelId.value = availableModels.value[0].id
      } else {
        // Try to select Sonnet as default, otherwise use first model
        const sonnetModel = availableModels.value.find((m) => m.id.includes('sonnet'))
        selectedModelId.value = sonnetModel?.id || availableModels.value[0].id
      }
    }
  } catch {
    if (version !== loadVersion) return
    // Fallback to empty list
    availableModels.value = []
    selectedModelId.value = ''
  } finally {
    if (version === loadVersion) loadingModels.value = false
  }
}

const resetState = () => {
  status.value = 'idle'
  outputLines.value = []
  streamingContent.value = ''
  errorMessage.value = ''
  audioResult.value = videoResult.value = ''
  generatedImages.value = []
  previewImageUrl.value = ''
}

const handleClose = () => {
  abortStream()
  emit('close')
}

const abortStream = () => {
  if (abortController) {
    abortController.abort()
    abortController = null
  }
}

onBeforeUnmount(() => { loadVersion++; clearFile(); abortStream() })

const addLine = (text: string, className: string = 'text-gray-300') => {
  outputLines.value.push({ text, class: className })
  scrollToBottom()
}

const scrollToBottom = async () => {
  await nextTick()
  if (terminalRef.value) {
    terminalRef.value.scrollTop = terminalRef.value.scrollHeight
  }
}

const startTest = async () => {
  if (supportsVideoTest.value || !props.account || !canStart.value) return

  resetState()
  status.value = 'connecting'
  addLine(t('admin.accounts.startingTestForAccount', { name: props.account.name }), 'text-blue-400')
  addLine(t('admin.accounts.testAccountTypeLabel', { type: props.account.type }), 'text-gray-400')
  addLine('', 'text-gray-300')

  abortStream()

  const controller = new AbortController()
  abortController = controller

  try {
    const requestBody: {
      model_id: string
      prompt: string
      mode?: OpenAITestMode | GrokMode
      image_data_url?: string
      audio_data_url?: string
    } & GPTImageOutputOptions = {
      ...(supportsOpenAIImageTest.value && supportsGPTImage26Output(selectedModelId.value) ? imageOutput.value : {}),
      model_id: selectedModelId.value,
      prompt: testMode.value === 'compact' ? '' : testPrompt.value.trim()
    }
    if (isOpenAIAccount.value) {
      requestBody.mode = supportsImageTest.value ? 'default' : testMode.value
    }

    if (isGrokKey.value) {
      requestBody.mode = grokMode.value
      if (!needsModel.value) requestBody.model_id = ''
      if (wantsImage.value && upload.value) requestBody.image_data_url = upload.value
      if (wantsAudio.value) requestBody.audio_data_url = upload.value
    }

    // Use the configured API base; EventSource does not support POST.
    const url = buildApiUrl(`/admin/accounts/${props.account.id}/test`)
    const accessToken = getAccessToken()
    if (!accessToken) {
      throw new Error('Authentication required')
    }

    // Use fetch with streaming for SSE since EventSource doesn't support POST
    const response = await fetch(url, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${accessToken}`,
        'Content-Type': 'application/json',
        [ADMIN_UI_REQUEST_HEADER]: '1'
      },
      body: JSON.stringify(requestBody),
      signal: controller.signal
    })

    if (!response.ok) {
      throw new Error(t('admin.accounts.testHttpError', { status: response.status }))
    }

    const reader = response.body?.getReader()
    if (!reader) {
      throw new Error(t('admin.accounts.noResponseBody'))
    }

    const decoder = new TextDecoder()
    let buffer = ''

    while (true) {
      const { done, value } = await reader.read()
      if (controller.signal.aborted) return
      if (done) break

      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop() || ''

      for (const line of lines) {
        if (line.startsWith('data: ')) {
          const jsonStr = line.slice(6).trim()
          if (jsonStr) {
            try {
              const event = JSON.parse(jsonStr)
              handleEvent(event)
            } catch {
              // Ignore malformed frames without logging provider payloads.
            }
          }
        }
      }
    }
    if (status.value === 'connecting') throw new Error(t('admin.accounts.testFailed'))
  } catch (error: unknown) {
    if (controller.signal.aborted) return
    if (error instanceof DOMException && error.name === 'AbortError') {
      status.value = 'idle'
      return
    }
    status.value = 'error'
    const msg = error instanceof Error ? error.message : t('common.unknownError')
    errorMessage.value = msg
    addLine(t('admin.accounts.errorPrefix', { message: msg }), 'text-red-400')
  }
}

const handleEvent = (event: AccountConnectionTestEvent) => {
  switch (event.type) {
    case 'test_start':
      addLine(t('admin.accounts.connectedToApi'), 'text-green-400')
      if (event.model) {
        addLine(t('admin.accounts.usingModel', { model: event.model }), 'text-cyan-400')
      }
      addLine(
        isGrokKey.value ? grokLabel.value : supportsImageTest.value
            ? t('admin.accounts.sendingImageRequest')
            : t('admin.accounts.sendingTestMessage', { prompt: effectiveTestPrompt.value }),
        'text-gray-400'
      )
      addLine('', 'text-gray-300')
      addLine(t('admin.accounts.response'), 'text-yellow-400')
      break

    case 'content':
      if (event.text) {
        streamingContent.value += event.text
        scrollToBottom()
      }
      break

    case 'audio':
      if (isGrokKey.value && grokMode.value === 'tts' && typeof event.audio_url === 'string' &&
          /^data:audio\/(mpeg|wave|wav|ogg);base64,[A-Za-z0-9+/]+={0,2}$/.test(event.audio_url)) {
        audioResult.value = event.audio_url
      }
      break
    case 'video':
      if (isGrokKey.value && grokMode.value === 'video' && event.video_url && URL.canParse(event.video_url)) {
        const url = new URL(event.video_url)
        if (url.protocol === 'https:' && !url.username && !url.password) videoResult.value = url.href
      }
      break
    case 'image':
      if (isGrokKey.value && (grokMode.value !== 'image' ||
          !/^data:image\/(png|jpeg|webp);base64,[A-Za-z0-9+/]+={0,2}$/.test(event.image_url ?? ''))) break
      if (event.image_url) {
        generatedImages.value.push({
          url: event.image_url,
          mimeType: event.mime_type
        })
        addLine(t('admin.accounts.imageReceived', { count: generatedImages.value.length }), 'text-purple-300')
      }
      break

    case 'status':
      if (event.text) {
        addLine(event.text, 'text-cyan-300')
      }
      break

    case 'test_complete':
      // Move streaming content to output lines
      if (streamingContent.value) {
        addLine(streamingContent.value, 'text-green-300')
        streamingContent.value = ''
      }
      if (isGrokKey.value && event.success && (
        (grokMode.value === 'image' && !generatedImages.value.length) ||
        (grokMode.value === 'video' && !videoResult.value) ||
        (grokMode.value === 'tts' && !audioResult.value)
      )) {
        status.value = 'error'
        errorMessage.value = t('admin.accounts.grok.missingMedia')
      } else if (event.success) {
        status.value = 'success'
      } else {
        status.value = 'error'
        errorMessage.value = event.error || t('admin.accounts.testFailed')
      }
      break

    case 'error':
      status.value = 'error'
      errorMessage.value = event.error || t('common.unknownError')
      if (streamingContent.value) {
        addLine(streamingContent.value, 'text-green-300')
        streamingContent.value = ''
      }
      break
  }
}

const copyOutput = () => {
  const text = outputLines.value.map((l) => l.text).join('\n')
  copyToClipboard(text, t('admin.accounts.outputCopied'))
}
// Load available models when modal opens
watch(
  () => [props.show, props.account?.id] as const,
  async ([newVal]) => {
    loadVersion++
    abortStream()
    clearFile()
    grokMode.value = 'text'
    if (newVal && props.account) {
      testPrompt.value = ''
      testMode.value = 'default'
      resetState()
      await loadAvailableModels()
    } else {
      abortStream()
    }
  }, { immediate: true }
)

</script>

<style>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
