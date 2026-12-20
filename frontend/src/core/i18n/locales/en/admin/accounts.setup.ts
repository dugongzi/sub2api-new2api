export default {
  providerSetup: {
    oauthPlanHint: 'Applies to standard OAuth and refresh tokens. Session, Agent Identity and PAT imports use the plan supplied by the credential.',
    openai: 'OpenAI settings',
    chooseHint: 'Select the model provider or platform for this account.',
    back: 'Back to account setup',
    change: 'Change provider',
    settings: 'Account settings',
    connection: 'Connection & credentials',
    scheduling: 'Scheduling & policies',
    credentials: 'Credentials & models',
    oauthHint: 'Enter the account details, then continue to authorize the account.',
  },
  accountSchedulingThresholdOverride: 'Account Auto-Pause Threshold Override',
  accountSchedulingThresholdOverrideHint: 'Override the platform auto-pause threshold for this account only. Disable to use platform settings.',
  accountSchedulingThresholdOverrideValue: 'Account threshold percent',
  accountSchedulingThresholdOverrideDisabledHint:
    'Use 1-100. The account becomes temporarily unschedulable after reaching this usage percent; 100 disables it for this account.',
}
