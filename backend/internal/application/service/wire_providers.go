package service

import (
	"context"
	"database/sql"
	"time"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/payment"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/google/wire"
)

// ProviderSet is the Wire provider set for all services
var ProviderSet = wire.NewSet(
	ProvideClusterService,
	ProvideClusterReleaseService,
	// Core services
	ProvideMCPAwareAuthService,
	NewMCPOAuthService,
	NewOAuth2ProviderService,
	NewPasskeyService,
	NewUserService,
	ProvideAPIKeyService,
	ProvideAPIKeyAuthCacheInvalidator,
	ProvideAuthCacheInvalidationWorker,
	NewGroupService,
	NewRoutingSchemeService,
	NewCompositeRouteResolver,
	NewAccountServiceWithBilling,
	NewProxyService,
	NewRedeemService,
	NewPromoService,
	NewUsageService,
	NewDashboardService,
	ProvidePricingService,
	ProvideBillingService,
	ProvideBillingCacheService,
	ProvideGeminiCachedContentService,
	NewAnnouncementService,
	ProvideActivityCenterService,
	NewAdminService,
	NewSupportChatTransferService,
	NewGatewayService,
	ProvideOpenAIGatewayService,
	NewCustomModelConfigService,
	wire.Bind(new(CustomModelCapabilityResolver), new(*CustomModelConfigService)),
	ProvideImageStorageSettingService,
	ProvideImageTaskService,
	ProvideBatchImageModelPricingResolver,
	NewBatchImagePublicService,
	NewBatchImageDownloadService,
	ProvideBatchImageCleanupService,
	ProvideBatchImageWorkerRuntime,
	wire.Bind(new(AccountRuntimeBlocker), new(*OpenAIGatewayService)),
	ProvideOAuthService,
	ProvideOpenAIOAuthService,
	ProvideGrokOAuthService,
	wire.Bind(new(GrokOAuthTokenService), new(*GrokOAuthService)),
	ProvideGeminiOAuthService,
	NewGeminiQuotaService,
	NewCompositeTokenCacheInvalidator,
	wire.Bind(new(TokenCacheInvalidator), new(*CompositeTokenCacheInvalidator)),
	ProvideAntigravityOAuthService,
	ProvideOAuthRefreshAPI,
	ProvideGeminiTokenProvider,
	NewGeminiMessagesCompatService,
	ProvideAntigravityTokenProvider,
	ProvideAccountRuntimeStateCleaner,
	ProvideGrokTokenProvider,
	ProvideOpenAITokenProvider,
	ProvideOpenAIQuotaService,
	ProvideOpenAIUsageSyncService,
	ProvideOpenAIQuotaAutoResetService,
	ProvideGrokQuotaService,
	NewCNProviderQuotaService,
	ProvideCNProviderBalanceService,
	ProvideAdminNotifications,
	ProvideCNProviderBalanceCheckService,
	ProvideClaudeTokenProvider,
	NewAntigravityGatewayService,
	ProvideRateLimitService,
	ProvideAccountUsageService,
	ProvideAccountTestService,
	ProvidePluginManager,
	ProvideOAuthModelSyncService,
	ProvideUpstreamBillingProbeService,
	ProvideOllamaCloudUsageService,
	// 移植自 W backend/internal/service/wire.go:896,925。
	ProvideOpenCodeGoUsageService,
	ProvideClaudeResetCreditService,
	ProvideSettingService,
	ProvideMediaStudioService,
	NewCloudflareIngressSettingService,
	NewDataManagementService,
	ProvideBackupService,
	ProvideOpsSystemLogSink,
	ProvideOpsService,
	ProvideOpsIngressRejectAggregator,
	ProvideAuditLogService,
	ProvideOpsMetricsCollector,
	ProvideOpsAggregationService,
	ProvideOpsAlertEvaluatorService,
	ProvideOpsCleanupService,
	ProvideOpsScheduledReportService,
	NewEmailService,
	NewNotificationEmailService,
	ProvideEmailQueueService,
	NewHumanVerificationServiceWithAliyun,
	NewSubscriptionService,
	wire.Bind(new(DefaultSubscriptionAssigner), new(*SubscriptionService)),
	ProvideConcurrencyService,
	ProvideUserMessageQueueService,
	NewUsageRecordWorkerPool,
	ProvideUsageBillingQueueRuntimeCoordinator,
	ProvideSchedulerSnapshotService,
	NewIdentityService,
	ProvideCRSSyncService,
	ProvideUpdateService,
	ProvideTokenRefreshService,
	wire.Bind(new(GrokOAuthReconciler), new(*TokenRefreshService)),
	ProvideAccountExpiryService,
	ProvideClaudeReleaseSync,
	ProvideOpenAICodexVersionSyncService,
	ProvideProxyExpiryService,
	ProvideProxyHealthService,
	ProvideSubscriptionExpiryService,
	ProvideTimingWheelService,
	ProvideDashboardAggregationService,
	ProvideUsageCleanupService,
	ProvideDeferredService,
	NewAntigravityQuotaFetcher,
	NewGrokQuotaFetcher,
	NewUserAttributeService,
	NewUsageCache,
	NewTotpService,
	NewErrorPassthroughService,
	NewTLSFingerprintProfileService,
	NewDigestSessionStore,
	ProvideIdempotencyCoordinator,
	ProvideSystemOperationLockService,
	ProvideIdempotencyCleanupService,
	ProvideSupportChatRetentionService,
	ProvideScheduledTestService,
	ProvideScheduledTestRunnerService,
	ProvideAccountInspectionService,
	ProvideAccountQualityMonitoringService,
	NewGroupCapacityService,
	ProvideChannelService,
	wire.Bind(new(ChannelCacheInvalidator), new(*ChannelService)),
	NewModelPricingResolver,
	ProvideContentModerationService,
	NewAffiliateService,
	ProvidePaymentConfigService,
	ProvidePaymentService,
	ProvidePaymentOrderExpiryService,
	ProvideBalanceNotifyService,
	NewChannelMonitorQuotaFetcher,
	ProvideChannelMonitorService,
	ProvideChannelMonitorRunner,
	NewChannelMonitorRequestTemplateService,
	ProvideModelPlazaHealthService,
	ProvideUserPlatformQuotaUsageFlusher,
)

// ProvideUserPlatformQuotaUsageFlusher 创建并启动 UserPlatformQuotaUsageFlusher。
func ProvideUserPlatformQuotaUsageFlusher(cfg *config.Config, cache BillingCache, quotaRepo UserPlatformQuotaRepository, tw *TimingWheelService) *UserPlatformQuotaUsageFlusher {
	svc := NewUserPlatformQuotaUsageFlusher(cfg, cache, quotaRepo, tw)
	svc.Start()
	return svc
}

// ProvidePaymentConfigService wraps NewPaymentConfigService to accept the named
// payment.EncryptionKey type instead of raw []byte, avoiding Wire ambiguity.
func ProvidePaymentConfigService(entClient *dbent.Client, settingRepo SettingRepository, key payment.EncryptionKey) (*PaymentConfigService, error) {
	svc := NewPaymentConfigService(entClient, settingRepo, []byte(key))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := svc.EncryptLegacyProviderConfigs(ctx); err != nil {
		return nil, err
	}
	return svc, nil
}

// ProvideBalanceNotifyService creates BalanceNotifyService
func ProvideBalanceNotifyService(emailService *EmailService, settingRepo SettingRepository, accountRepo AccountRepository, notificationEmailService *NotificationEmailService) *BalanceNotifyService {
	svc := NewBalanceNotifyService(emailService, settingRepo, accountRepo)
	svc.SetNotificationEmailService(notificationEmailService)
	return svc
}

// ProvidePaymentService creates PaymentService and attaches notification email delivery.
func ProvidePaymentService(entClient *dbent.Client, registry *payment.Registry, loadBalancer payment.LoadBalancer, redeemService *RedeemService, subscriptionSvc *SubscriptionService, configService *PaymentConfigService, userRepo UserRepository, groupRepo GroupRepository, affiliateService *AffiliateService, notificationEmailService *NotificationEmailService) *PaymentService {
	svc := NewPaymentService(entClient, registry, loadBalancer, redeemService, subscriptionSvc, configService, userRepo, groupRepo, affiliateService)
	svc.SetNotificationEmailService(notificationEmailService)
	return svc
}

// ProvidePaymentOrderExpiryService creates and starts PaymentOrderExpiryService.
func ProvidePaymentOrderExpiryService(paymentSvc *PaymentService, lockCache LeaderLockCache, db *sql.DB) *PaymentOrderExpiryService {
	svc := NewPaymentOrderExpiryService(paymentSvc, 60*time.Second)
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

// ProvideChannelMonitorService 创建渠道监控服务（CRUD + RunCheck + 用户视图聚合）。
// 加密器复用 wire 中已注入的 SecretEncryptor（AES-256-GCM）。
func ProvideChannelMonitorService(
	repo ChannelMonitorRepository,
	encryptor SecretEncryptor,
	channelRepo ChannelRepository,
	groupRepo GroupRepository,
	apiKeyService *APIKeyService,
	gatewayService *GatewayService,
	cfg *config.Config,
	quotaFetcher *ChannelMonitorQuotaFetcher,
	settingService *SettingService,
) *ChannelMonitorService {
	svc := NewChannelMonitorService(repo, encryptor, channelRepo)
	svc.quotaFetcher = quotaFetcher
	svc.SetViewerPolicyReader(settingService)
	if rankingRepo, ok := repo.(ChannelMonitorUserRankingRepository); ok {
		svc.SetUserRankingRepository(rankingRepo)
	}
	svc.SetGroupRepository(groupRepo)
	if cfg != nil {
		svc.SetStatusBoardKeySecret(cfg.JWT.Secret)
		svc.managedOrigin = normalizeTrustedMonitorOrigin(cfg.Server.FrontendURL)
		if svc.managedOrigin == "" && len(cfg.CORS.AllowedOrigins) == 1 && cfg.CORS.AllowedOrigins[0] != "*" {
			svc.managedOrigin = normalizeTrustedMonitorOrigin(cfg.CORS.AllowedOrigins[0])
		}
	}
	svc.SetManagedAPIKeyService(apiKeyService)
	svc.SetModelSource(gatewayService)
	return svc
}

// ProvideChannelMonitorRunner 创建并启动渠道监控调度器。
// 通过 SetScheduler 注入回 service 后再 Start，确保启动时加载所有 enabled monitor，
// 后续 CRUD 也能即时同步任务表。Runner.Stop 由 cleanup function 调用。
// settingService 用于 runner 每次 fire 读取功能开关。
func ProvideChannelMonitorRunner(svc *ChannelMonitorService, settingService *SettingService, lockCache LeaderLockCache, db *sql.DB, cfg *config.Config, cluster *ClusterService) *ChannelMonitorRunner {
	r := NewChannelMonitorRunner(svc, settingService)
	r.SetLeaderLock(lockCache, db)
	r.SetClusterTaskCoordinator(cluster)
	if cfg.Deployment.WorkerEnabledResolved() {
		svc.SetScheduler(r)
		r.Start()
	}
	return r
}

// ProvideBillingService wires the gateway setting that selects RMB list prices
// for Chinese provider models.
func ProvideBillingService(cfg *config.Config, pricingService *PricingService, settingService *SettingService) *BillingService {
	svc := NewBillingService(cfg, pricingService)
	if settingService != nil {
		svc.SetCNYPricingSource(settingService.IsCNModelCNYPricingEnabled)
	}
	return svc
}
