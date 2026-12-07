package httpadapter

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/admin_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/admin_payment_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/admin_review_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/audit_log_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/calendar_connection_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/category_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/claim_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/consumer_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/conversation_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/coverage_zone_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/file_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/health_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/identity_verification_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/installation_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/job_request_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/operation_chat_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/operation_detail_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/operation_funnel_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/operation_inbox_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/operation_media_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/payment_account_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/payment_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/provider_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/service_proposal_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/test_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/user_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/handler/work_order_handler"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/http/middleware"
	"github.com/LoResuelvo/loresuelvo-api/internal/adapters/realtime"
	"github.com/auth0/go-jwt-middleware/v3/validator"
	"github.com/gin-gonic/gin"
)

const readConsumersPermission = "read:consumers"
const readProvidersPermission = "read:providers"
const readAdminAuditPermission = "read:admin_audit"
const readAdminChatAuditPermission = "read:admin_chat_audit"
const readAdminOperationsPermission = "read:admin_operations"
const readAdminPaymentsPermission = "read:admin_payments"
const readAdminClaimsPermission = "read:admin_claims"
const writeAdminClaimsPermission = "write:admin_claims"
const readAdminMetricsPermission = "read:admin_metrics"
const createCategoriesPermission = "create:categories"

type Environment string

const (
	readAdminReviewsPermission              = "read:admin_reviews"
	writeAdminReviewsPermission             = "write:admin_reviews"
	DevelopmentEnvironment      Environment = "development"
	TestEnvironment             Environment = "test"
	StagingEnvironment          Environment = "staging"
	ProductionEnvironment       Environment = "production"
)

type RouterConfig struct {
	AdminReviewHandler          *admin_review_handler.Handler
	AdminClaimHandler           *claim_handler.AdminHandler
	ClaimHandler                *claim_handler.Handler
	InstallationHandler         *installation_handler.Handler
	Environment                 Environment
	AdminHandler                *admin_handler.AdminHandler
	ProviderDiagnosticHandler   *admin_handler.ProviderDiagnosticHandler
	ConsumerHistoryHandler      *admin_handler.ConsumerHistoryHandler
	AdminPaymentHandler         *admin_payment_handler.Handler
	OperationFunnelHandler      *operation_funnel_handler.Handler
	AuditLogHandler             *audit_log_handler.Handler
	OperationInboxHandler       *operation_inbox_handler.Handler
	OperationDetailHandler      *operation_detail_handler.Handler
	OperationMediaHandler       *operation_media_handler.Handler
	OperationChatHandler        *operation_chat_handler.Handler
	CategoryHandler             *category_handler.CategoryHandler
	CalendarConnectionHandler   *calendar_connection_handler.CalendarConnectionHandler
	CoverageZoneHandler         *coverage_zone_handler.CoverageZoneHandler
	ConsumerHandler             *consumer_handler.ConsumerHandler
	ProviderHandler             *provider_handler.ProviderHandler
	ActivityHandler             *provider_handler.ActivityHandler
	ConversionHandler           *provider_handler.ConversionHandler
	CollectionHandler           *provider_handler.CollectionHandler
	ReputationHandler           *provider_handler.ReputationHandler
	ConversationHandler         *conversation_handler.ConversationHandler
	JobRequestHandler           *job_request_handler.JobRequestHandler
	IdentityVerificationHandler *identity_verification_handler.IdentityVerificationHandler
	PaymentAccountHandler       *payment_account_handler.PaymentAccountHandler
	PaymentHandler              *payment_handler.PaymentHandler
	UserHandler                 *user_handler.UserHandler
	FileHandler                 *file_handler.FileHandler
	HealthHandler               *health_handler.HealthHandler
	ServiceProposalHandler      *service_proposal_handler.ServiceProposalHandler
	WorkOrderHandler            *work_order_handler.WorkOrderHandler
	ReviewReportHandler         *work_order_handler.ReviewReportHandler
	TestHandler                 *test_handler.TestHandler
	RealtimeHandler             *realtime.Handler
	Auth0Validator              *validator.Validator
	Logger                      *slog.Logger
}

type Router struct {
	adminReviewHandler          *admin_review_handler.Handler
	adminClaimHandler           *claim_handler.AdminHandler
	claimHandler                *claim_handler.Handler
	installationHandler         *installation_handler.Handler
	environment                 Environment
	adminHandler                *admin_handler.AdminHandler
	providerDiagnosticHandler   *admin_handler.ProviderDiagnosticHandler
	consumerHistoryHandler      *admin_handler.ConsumerHistoryHandler
	adminPaymentHandler         *admin_payment_handler.Handler
	operationFunnelHandler      *operation_funnel_handler.Handler
	auditLogHandler             *audit_log_handler.Handler
	operationInboxHandler       *operation_inbox_handler.Handler
	operationDetailHandler      *operation_detail_handler.Handler
	operationMediaHandler       *operation_media_handler.Handler
	operationChatHandler        *operation_chat_handler.Handler
	categoryHandler             *category_handler.CategoryHandler
	calendarConnectionHandler   *calendar_connection_handler.CalendarConnectionHandler
	coverageZoneHandler         *coverage_zone_handler.CoverageZoneHandler
	consumerHandler             *consumer_handler.ConsumerHandler
	providerHandler             *provider_handler.ProviderHandler
	activityHandler             *provider_handler.ActivityHandler
	conversionHandler           *provider_handler.ConversionHandler
	collectionHandler           *provider_handler.CollectionHandler
	reputationHandler           *provider_handler.ReputationHandler
	conversationHandler         *conversation_handler.ConversationHandler
	jobRequestHandler           *job_request_handler.JobRequestHandler
	identityVerificationHandler *identity_verification_handler.IdentityVerificationHandler
	paymentAccountHandler       *payment_account_handler.PaymentAccountHandler
	paymentHandler              *payment_handler.PaymentHandler
	userHandler                 *user_handler.UserHandler
	fileHandler                 *file_handler.FileHandler
	healthHandler               *health_handler.HealthHandler
	serviceProposalHandler      *service_proposal_handler.ServiceProposalHandler
	workOrderHandler            *work_order_handler.WorkOrderHandler
	reviewReportHandler         *work_order_handler.ReviewReportHandler
	testHandler                 *test_handler.TestHandler
	realtimeHandler             *realtime.Handler
	auth0Validator              *validator.Validator
	logger                      *slog.Logger
}

func NewRouter(config RouterConfig) *Router {
	logger := config.Logger
	if logger == nil {
		logger = slog.Default()
	}

	router := &Router{
		adminReviewHandler:          config.AdminReviewHandler,
		claimHandler:                config.ClaimHandler,
		adminClaimHandler:           config.AdminClaimHandler,
		installationHandler:         config.InstallationHandler,
		environment:                 config.Environment,
		adminHandler:                config.AdminHandler,
		providerDiagnosticHandler:   config.ProviderDiagnosticHandler,
		consumerHistoryHandler:      config.ConsumerHistoryHandler,
		adminPaymentHandler:         config.AdminPaymentHandler,
		operationFunnelHandler:      config.OperationFunnelHandler,
		auditLogHandler:             config.AuditLogHandler,
		operationInboxHandler:       config.OperationInboxHandler,
		operationDetailHandler:      config.OperationDetailHandler,
		operationMediaHandler:       config.OperationMediaHandler,
		operationChatHandler:        config.OperationChatHandler,
		categoryHandler:             config.CategoryHandler,
		calendarConnectionHandler:   config.CalendarConnectionHandler,
		coverageZoneHandler:         config.CoverageZoneHandler,
		consumerHandler:             config.ConsumerHandler,
		providerHandler:             config.ProviderHandler,
		activityHandler:             config.ActivityHandler,
		conversionHandler:           config.ConversionHandler,
		collectionHandler:           config.CollectionHandler,
		reputationHandler:           config.ReputationHandler,
		conversationHandler:         config.ConversationHandler,
		jobRequestHandler:           config.JobRequestHandler,
		identityVerificationHandler: config.IdentityVerificationHandler,
		paymentAccountHandler:       config.PaymentAccountHandler,
		paymentHandler:              config.PaymentHandler,
		userHandler:                 config.UserHandler,
		fileHandler:                 config.FileHandler,
		healthHandler:               config.HealthHandler,
		serviceProposalHandler:      config.ServiceProposalHandler,
		workOrderHandler:            config.WorkOrderHandler,
		reviewReportHandler:         config.ReviewReportHandler,
		testHandler:                 config.TestHandler,
		realtimeHandler:             config.RealtimeHandler,
		auth0Validator:              config.Auth0Validator,
		logger:                      logger,
	}

	return router
}

func (router *Router) middlewareSetup() (gin.HandlerFunc, error) {
	return middleware.BaseAutheticationLayer(router.auth0Validator)
}

func (router *Router) SetUp() (*gin.Engine, error) {
	authMiddleware, err := router.middlewareSetup()
	if err != nil {
		return nil, fmt.Errorf("setting up middleware: %w", err)
	}

	engine := gin.New()
	engine.Use(middleware.RequestLogger(router.logger))
	engine.Use(middleware.Recovery(router.logger))
	engine.Use(middleware.CORSLayer(middleware.NewCORSConfigFromEnv()))

	router.registerHealthRoutes(engine)
	router.registerAdminRoutes(engine, authMiddleware)
	router.registerCategoryRoutes(engine, authMiddleware)
	router.registerCalendarConnectionRoutes(engine, authMiddleware)
	router.registerCoverageZoneRoutes(engine, authMiddleware)
	router.registerInstallationRoutes(engine, authMiddleware)
	router.registerConsumerRoutes(engine, authMiddleware)
	router.registerProviderRoutes(engine, authMiddleware)
	router.registerPaymentAccountRoutes(engine, authMiddleware)
	router.registerJobRequestRoutes(engine, authMiddleware)
	router.registerConversationRoutes(engine, authMiddleware)
	router.registerChatbotRoutes(engine, authMiddleware)
	router.registerServiceProposalRoutes(engine, authMiddleware)
	router.registerPaymentRoutes(engine, authMiddleware)
	router.registerIdentityVerificationRoutes(engine)
	router.registerWorkOrderRoutes(engine, authMiddleware)
	router.registerAdminReviewRoutes(engine, authMiddleware)
	router.registerAuthenticatedRoutes(engine, authMiddleware)
	router.registerFileRoutes(engine, authMiddleware)
	router.registerClaimRoutes(engine, authMiddleware)
	router.registerRealtimeRoutes(engine, authMiddleware)
	router.registerTestRoutes(engine)

	return engine, nil
}

func privateNoStore(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Next()
}

func (router *Router) registerAdminRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.GET("/admin/payments", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(readAdminPaymentsPermission), router.adminPaymentHandler.List)
	engine.GET("/admin/metrics/funnel", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(readAdminMetricsPermission), router.operationFunnelHandler.Get)
	engine.GET("/admin/consumers/:consumer_id/history", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(readConsumersPermission), router.consumerHistoryHandler.Get)
	engine.GET("/admin/providers/:provider_id/diagnostic", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(readProvidersPermission), router.providerDiagnosticHandler.Get)
	engine.GET("/admin/operations/:operation_id/conversation", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(readAdminChatAuditPermission), router.operationChatHandler.Get)
	engine.GET(
		"/admin/audit-logs",
		privateNoStore,
		authMiddleware,
		middleware.RequirePermissionLayer(readAdminAuditPermission),
		router.auditLogHandler.List,
	)
	engine.GET(
		"/admin/operations",
		privateNoStore,
		authMiddleware,
		middleware.RequirePermissionLayer(readAdminOperationsPermission),
		router.operationInboxHandler.List,
	)
	engine.GET(
		"/admin/operations/:operation_id",
		privateNoStore,
		authMiddleware,
		middleware.RequirePermissionLayer(readAdminOperationsPermission),
		router.operationDetailHandler.Get,
	)
	engine.GET(
		"/admin/operations/:operation_id/images/:file_id",
		privateNoStore,
		authMiddleware,
		middleware.RequirePermissionLayer(readAdminOperationsPermission),
		router.operationMediaHandler.Get,
	)
	engine.GET(
		"/admin/consumers",
		authMiddleware,
		middleware.RequirePermissionLayer(readConsumersPermission),
		router.adminHandler.ListConsumers,
	)
	engine.GET(
		"/admin/providers",
		authMiddleware,
		middleware.RequirePermissionLayer(readProvidersPermission),
		router.adminHandler.ListProviders,
	)
}

func (router *Router) registerCalendarConnectionRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.POST("/me/calendar-connection/authorizations", authMiddleware, router.calendarConnectionHandler.StartAuthorization)
	engine.POST("/me/calendar-connection", authMiddleware, router.calendarConnectionHandler.Connect)
	engine.GET("/oauth/google-calendar/callback", router.calendarConnectionHandler.CompleteAuthorization)
}

func (router *Router) registerHealthRoutes(engine *gin.Engine) {
	engine.GET("/", router.healthHandler.Live)
	engine.GET("/health/ready", router.healthHandler.Ready)
}

func (router *Router) registerCategoryRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.PATCH("/categories/:id", privateNoStore, authMiddleware, middleware.RequirePermissionLayer("write:categories"), router.categoryHandler.EditCategory)
	engine.GET("/admin/categories/:id/impact", privateNoStore, authMiddleware, middleware.RequirePermissionLayer("read:categories"), router.categoryHandler.GetImpact)
	engine.GET("/categories", func(c *gin.Context) {
		value, _ := strconv.ParseBool(c.Query("include_disabled"))
		if value {
			privateNoStore(c)
		}
	}, authMiddleware, func(c *gin.Context) {
		value, _ := strconv.ParseBool(c.Query("include_disabled"))
		if value {
			middleware.RequirePermissionLayer("read:categories")(c)
		}
	}, router.categoryHandler.ListCategories)
	engine.POST(
		"/categories",
		authMiddleware,
		middleware.RequirePermissionLayer(createCategoriesPermission),
		router.categoryHandler.CreateCategory,
	)
}

func (router *Router) registerCoverageZoneRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.GET("/coverage-zones", authMiddleware, router.coverageZoneHandler.ListAvailable)
}

func (router *Router) registerInstallationRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	if router.installationHandler != nil {
		engine.PUT("/installations/:installation_id", privateNoStore, authMiddleware, router.installationHandler.Register)
		engine.DELETE("/installations/:installation_id", privateNoStore, authMiddleware, router.installationHandler.Unregister)
	}
}

func (router *Router) registerConsumerRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.POST("/consumers", authMiddleware, router.consumerHandler.RegisterConsumer)
}

func (router *Router) registerProviderRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.GET("/providers", authMiddleware, router.providerHandler.FilterProvidersByCategory)
	engine.GET("/providers/me/statistics/reputation", privateNoStore, authMiddleware, router.reputationHandler.Get)
	engine.GET("/providers/me/statistics/activity", privateNoStore, authMiddleware, router.activityHandler.Get)
	engine.GET("/providers/me/statistics/conversion", privateNoStore, authMiddleware, router.conversionHandler.Get)
	engine.GET("/providers/me/statistics/collections", privateNoStore, authMiddleware, router.collectionHandler.GetSummary)
	engine.GET("/providers/me/statistics/collections/transactions", privateNoStore, authMiddleware, router.collectionHandler.GetDetail)
	engine.GET("/providers/:providerID", authMiddleware, router.providerHandler.GetProviderProfile)
	engine.POST("/providers", authMiddleware, router.providerHandler.RegisterProvider)
	engine.POST("/providers/me/identity-verification-sessions", authMiddleware, router.identityVerificationHandler.StartSession)
}

func (router *Router) registerPaymentAccountRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.POST("/providers/me/payment-accounts/authorization", authMiddleware, router.paymentAccountHandler.StartAuthorization)
	engine.GET("/providers/me/payment-accounts", authMiddleware, router.paymentAccountHandler.GetConnection)
	engine.GET("/oauth/payment-accounts/callback", router.paymentAccountHandler.CompleteAuthorization)
}

func (router *Router) registerJobRequestRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.POST("/job-requests", authMiddleware, router.jobRequestHandler.CreateJobRequest)
	engine.GET("/job-requests", authMiddleware, router.jobRequestHandler.GetJobRequests)
	engine.POST("/job-requests/:jobRequestID/accept", authMiddleware, router.jobRequestHandler.AcceptJobRequest)
}

func (router *Router) registerConversationRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.GET("/conversations", authMiddleware, router.conversationHandler.ListWorkConversations)
	engine.GET("/conversations/:conversationID", authMiddleware, router.conversationHandler.GetConversation)
	engine.POST("/conversations/:conversationID/messages", authMiddleware, router.conversationHandler.SendMessage)
	engine.GET("/conversations/:conversationID/job-request", authMiddleware, router.jobRequestHandler.GetConversationJobRequest)
}

func (router *Router) registerChatbotRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.GET("/chatbot/conversations", authMiddleware, router.conversationHandler.ListChatbotConversations)
	engine.POST("/chatbot/conversations", authMiddleware, router.conversationHandler.CreateChatbotConversation)
	engine.POST("/chatbot/conversations/:conversationID/messages", authMiddleware, router.conversationHandler.ContinueChatbotConversation)
	engine.POST("/chatbot/conversations/:conversationID/job-requests", authMiddleware, router.jobRequestHandler.CreateFromChatbotAssessment)
}

func (router *Router) registerServiceProposalRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.POST("/service-proposals", authMiddleware, router.serviceProposalHandler.CreateServiceProposal)
	engine.GET("/service-proposals", authMiddleware, router.serviceProposalHandler.GetServiceProposals)
	engine.POST("/service-proposals/:serviceProposalID/checkout-sessions", authMiddleware, router.paymentHandler.StartBookingCheckout)
}

func (router *Router) registerPaymentRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.GET("/payment-intents/:paymentIntentID", authMiddleware, router.paymentHandler.GetIntent)
	engine.POST("/webhooks/mercado-pago", router.paymentHandler.ProcessMercadoPagoWebhook)
}

func (router *Router) registerIdentityVerificationRoutes(engine *gin.Engine) {
	engine.POST("/webhooks/didit", router.identityVerificationHandler.ProcessWebhook)
}

func (router *Router) registerWorkOrderRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	if router.reviewReportHandler != nil {
		engine.POST("/work-orders/:workOrderID/reviews/reports", privateNoStore, authMiddleware, router.reviewReportHandler.Report)
	}
	engine.GET("/work-orders", authMiddleware, router.workOrderHandler.GetWorkOrders)
	engine.GET("/work-orders/:workOrderID", authMiddleware, router.workOrderHandler.GetWorkOrder)
	engine.POST("/work-orders/:workOrderID/completion-reports", authMiddleware, router.workOrderHandler.ReportCompletion)
	engine.POST("/work-orders/:workOrderID/reviews", authMiddleware, router.workOrderHandler.CreateReview)
	engine.POST("/work-orders/:workOrderID/checkout-sessions", authMiddleware, router.paymentHandler.StartServiceBalanceCheckout)
}

func (router *Router) registerAuthenticatedRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.GET("/me", authMiddleware, router.userHandler.GetCurrentUser)
}

func (router *Router) registerFileRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.POST("/files/presign", authMiddleware, router.fileHandler.PresignUpload)
	engine.POST("/files/:fileID/confirm", authMiddleware, router.fileHandler.ConfirmUpload)
}

func (router *Router) registerRealtimeRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.POST("/ws-tickets", authMiddleware, router.realtimeHandler.IssueTicket)
	engine.GET("/ws", router.realtimeHandler.Handle)
}

func (router *Router) registerTestRoutes(engine *gin.Engine) {
	if !testRoutesEnabled(router.environment) {
		return
	}
	engine.POST("/test/clock", router.testHandler.SetTime)
	engine.POST("/test/clear", router.testHandler.ClearTestData)
}

func testRoutesEnabled(environment Environment) bool {
	switch environment {
	case DevelopmentEnvironment, TestEnvironment, StagingEnvironment:
		return true
	default:
		return false
	}
}

func (router *Router) registerClaimRoutes(engine *gin.Engine, authMiddleware gin.HandlerFunc) {
	engine.GET("/admin/claims", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(readAdminClaimsPermission), router.adminClaimHandler.List)
	engine.GET("/admin/claims/:id", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(readAdminClaimsPermission), router.adminClaimHandler.Get)
	engine.POST("/admin/claims/:id/review", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(writeAdminClaimsPermission), router.adminClaimHandler.StartReview)
	engine.POST("/admin/claims/:id/resolution", privateNoStore, authMiddleware, middleware.RequirePermissionLayer(writeAdminClaimsPermission), router.adminClaimHandler.Resolve)

	engine.POST("/claims", privateNoStore, authMiddleware, router.claimHandler.Submit)
	engine.GET("/claims", privateNoStore, authMiddleware, router.claimHandler.List)
	engine.GET("/claims/:id", privateNoStore, authMiddleware, router.claimHandler.Get)
}

func (router *Router) registerAdminReviewRoutes(engine *gin.Engine, auth gin.HandlerFunc) {
	if router.adminReviewHandler == nil {
		return
	}
	engine.GET("/admin/reviews", privateNoStore, auth, middleware.RequirePermissionLayer(readAdminReviewsPermission), router.adminReviewHandler.List)
	engine.GET("/admin/reviews/:id", privateNoStore, auth, middleware.RequirePermissionLayer(readAdminReviewsPermission), router.adminReviewHandler.Get)
	engine.POST("/admin/reviews/:id/moderate", privateNoStore, auth, middleware.RequirePermissionLayer(writeAdminReviewsPermission), router.adminReviewHandler.Moderate)
}
