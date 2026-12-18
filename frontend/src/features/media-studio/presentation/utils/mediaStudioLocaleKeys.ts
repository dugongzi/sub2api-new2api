// Locale keys come from closed local enums, never API-provided key fragments.
export const attachmentLocaleKeys = {
  image: 'mediaStudio.composer.attachmentType.image',
  video: 'mediaStudio.composer.attachmentType.video',
  audio: 'mediaStudio.composer.attachmentType.audio',
  chat: 'mediaStudio.composer.attachmentType.chat',
} as const

export const rejectionLocaleKeys = {
  type: 'mediaStudio.composer.upload.rejections.type',
  size: 'mediaStudio.composer.upload.rejections.size',
  count: 'mediaStudio.composer.upload.rejections.count',
  total: 'mediaStudio.composer.upload.rejections.total',
  empty: 'mediaStudio.composer.upload.rejections.empty',
  unreadable: 'mediaStudio.composer.upload.rejections.unreadable',
  complex: 'mediaStudio.composer.upload.rejections.complex',
  characters: 'mediaStudio.composer.upload.rejections.characters',
  missing: 'mediaStudio.composer.upload.rejections.missing',
  history: 'mediaStudio.composer.upload.rejections.history',
} as const

export const reasoningLocaleKeys = {
  default: 'mediaStudio.chat.reasoningLevels.default',
  low: 'mediaStudio.chat.reasoningLevels.low',
  medium: 'mediaStudio.chat.reasoningLevels.medium',
  high: 'mediaStudio.chat.reasoningLevels.high',
  xhigh: 'mediaStudio.chat.reasoningLevels.xhigh',
  max: 'mediaStudio.chat.reasoningLevels.max',
} as const

export const modeLocaleKeys = {
  image: {
    title: 'mediaStudio.modeItems.image.title',
    shortTitle: 'mediaStudio.modeItems.image.shortTitle',
    short: 'mediaStudio.modeItems.image.short',
  },
  video: {
    title: 'mediaStudio.modeItems.video.title',
    shortTitle: 'mediaStudio.modeItems.video.shortTitle',
    short: 'mediaStudio.modeItems.video.short',
  },
  chat: {
    title: 'mediaStudio.modeItems.chat.title',
    shortTitle: 'mediaStudio.modeItems.chat.shortTitle',
    short: 'mediaStudio.modeItems.chat.short',
  },
} as const

export const starterLocaleKeys = {
  image: {
    a: { title: 'mediaStudio.starters.image.a.title', prompt: 'mediaStudio.starters.image.a.prompt' },
    b: { title: 'mediaStudio.starters.image.b.title', prompt: 'mediaStudio.starters.image.b.prompt' },
    c: { title: 'mediaStudio.starters.image.c.title', prompt: 'mediaStudio.starters.image.c.prompt' },
  },
  video: {
    a: { title: 'mediaStudio.starters.video.a.title', prompt: 'mediaStudio.starters.video.a.prompt' },
    b: { title: 'mediaStudio.starters.video.b.title', prompt: 'mediaStudio.starters.video.b.prompt' },
    c: { title: 'mediaStudio.starters.video.c.title', prompt: 'mediaStudio.starters.video.c.prompt' },
  },
  chat: {
    a: { title: 'mediaStudio.starters.chat.a.title', prompt: 'mediaStudio.starters.chat.a.prompt' },
    b: { title: 'mediaStudio.starters.chat.b.title', prompt: 'mediaStudio.starters.chat.b.prompt' },
    c: { title: 'mediaStudio.starters.chat.c.title', prompt: 'mediaStudio.starters.chat.c.prompt' },
  },
} as const
