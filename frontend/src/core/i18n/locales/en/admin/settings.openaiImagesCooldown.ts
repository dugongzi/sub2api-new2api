export default {
  title: 'OpenAI OAuth Image Generation Cooldown',
  description: 'Configure how long an OpenAI OAuth account pauses image generation routing after upstream reports the image tool unavailable',
  cooldownMinutes: 'Cooldown Duration (minutes)',
  cooldownMinutesHint: 'Pause image generation routing for the affected OAuth account (1-120 minutes, default: 30)',
  rangeError: 'Cooldown duration must be an integer between 1 and 120 minutes',
  loadFailed: 'Failed to load OpenAI OAuth image cooldown settings',
  saved: 'OpenAI OAuth image cooldown settings saved',
  saveFailed: 'Failed to save OpenAI OAuth image cooldown settings'
}
