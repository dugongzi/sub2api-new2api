/**
 * Stable compatibility entrypoint for shared frontend types.
 *
 * Domain declarations live in bounded files so feature code can keep using
 * '@/types' while new ownership boundaries remain explicit.
 */
export * from './common'
export * from './gateway'
export * from './usage'

export type { CodexModelsManifestConfig } from '@/features/admin-groups/data/dtos/adminGroupDtos'
export type ReasoningEffortMatchType = NonNullable<import('./group').ReasoningEffortMapping['match_type']>

// Payment types
export type { SubscriptionPlan, PaymentOrder, CheckoutInfoResponse } from './payment'

export type {
  PlatformQuotaItem,
  PlatformQuotaUpdateItem,
  PlatformQuotaPlatform,
  PlatformQuotaWindow,
  PlatformQuotasResponse,
} from '@/features/admin-users/data/dtos/adminUserDtos'

export type {
  CheckMixedChannelRequest,
  CheckMixedChannelResponse,
  ClaudeModel,
  CodexSessionImportItem,
  CodexSessionImportMessage,
  CodexSessionImportRequest,
  CodexSessionImportResult,
  CreateAccountRequest,
  MixedChannelWarningDetails,
  OpenAICodexPATCreateRequest,
  TempUnschedulableRule,
  TempUnschedulableScope,
  TempUnschedulableState,
  TempUnschedulableStatus,
  UpdateAccountRequest,
} from '@/features/admin-accounts/data/dtos/adminAccountDtos'

export type { AccountPlatform as KnownAccountPlatform } from './gateway'
export type {
  OpenCodeGoUsageStatus,
  OpenCodeGoUsageWindow,
  OpenCodeGoUsageData,
  OpenCodeGoUsageSnapshot,
  OpenCodeGoUsageState,
  OpenCodeGoUsageSettings,
} from '@/features/admin-accounts/data/dtos/openCodeGoUsageDtos'
export type { GrokMediaEligibilityMode, GrokMediaEligibilityState } from '@/features/admin-accounts/data/datasources/grokMediaEligibilityDatasource'
export type { GrokModelDiagnostics } from '@/features/admin-accounts/data/dtos/grokModelDiagnostics'
