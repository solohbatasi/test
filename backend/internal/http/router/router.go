package router

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
	"github.com/kadilabs/kadi-labs/backend/internal/config"
	"github.com/kadilabs/kadi-labs/backend/internal/content"
	"github.com/kadilabs/kadi-labs/backend/internal/database"
	"github.com/kadilabs/kadi-labs/backend/internal/http/handlers"
	"github.com/kadilabs/kadi-labs/backend/internal/http/middleware"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
	"github.com/kadilabs/kadi-labs/backend/internal/observability"
	"github.com/kadilabs/kadi-labs/backend/internal/users"
)

type Dependencies struct {
	Config         config.Config
	Logger         *slog.Logger
	Database       database.Pool
	Metrics        observability.Metrics
	ErrorMonitor   observability.ErrorMonitor
	Authenticator  middleware.Authenticator
	AuthService    *authdomain.Service
	ResetNotifier  handlers.ResetNotifier
	UserService    *users.Service
	ContentService *content.Service
	Operations     *handlers.Operations
}

func New(deps Dependencies) *gin.Engine {
	if deps.Metrics == nil {
		deps.Metrics = observability.NoopMetrics{}
	}
	if deps.ErrorMonitor == nil {
		deps.ErrorMonitor = observability.NoopErrorMonitor{}
	}
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.HandleMethodNotAllowed = true
	_ = engine.SetTrustedProxies(nil)

	limiter := middleware.NewRateLimiter(deps.Config.HTTP.RateLimit, deps.Config.HTTP.RateLimitWindow)
	engine.Use(
		middleware.RequestID(),
		middleware.RequestLogger(deps.Logger, deps.Metrics),
		middleware.Recovery(deps.Logger, deps.ErrorMonitor),
		middleware.SecurityHeaders(deps.Config.App.Environment == "production"),
		middleware.CORS(deps.Config.CORS.AllowedOrigins),
		middleware.MaxRequestSize(deps.Config.HTTP.MaxRequestBytes),
		middleware.Timeout(deps.Config.HTTP.RequestTimeout),
		limiter.Middleware(),
		middleware.ErrorHandler(deps.Logger),
	)

	system := handlers.NewSystem(deps.Database, deps.Config.Database.ConnectTimeout)
	v1 := engine.Group("/api/v1")
	v1.GET("/health", system.Health)
	v1.GET("/readiness", system.Readiness)
	public := v1.Group("/public")
	if deps.Operations != nil {
		public.POST("/inquiries", deps.Operations.CreateInquiry)
		public.GET("/careers", deps.Operations.Careers)
		public.GET("/careers/:slug", deps.Operations.Career)
		public.POST("/careers/:id/applications", deps.Operations.Apply)
		public.GET("/site-settings", deps.Operations.PublicSettings)
		public.GET("/media/:id", deps.Operations.PublicMedia)
	}
	if deps.ContentService != nil {
		contentHandler := handlers.NewContent(deps.ContentService)
		for _, path := range []string{"products", "services", "industries", "case-studies"} {
			public.GET("/"+path, contentHandler.PublicList)
			public.GET("/"+path+"/:slug", contentHandler.PublicGet)
		}
	}

	authRoutes := v1.Group("/auth")
	if deps.AuthService != nil {
		authHandler := handlers.NewAuth(deps.AuthService, deps.Config, deps.ResetNotifier)
		authRoutes.POST("/login", authHandler.Login)
		authRoutes.POST("/forgot-password", authHandler.Forgot)
		authRoutes.POST("/reset-password", authHandler.Reset)
		protectedAuth := authRoutes.Group("", authdomain.Middleware(deps.AuthService, deps.Config.Session.CookieName))
		protectedAuth.GET("/me", authHandler.Me)
		protectedAuth.Use(authdomain.RequireCSRF(deps.AuthService))
		protectedAuth.POST("/logout", authHandler.Logout)
		protectedAuth.POST("/logout-all", authHandler.LogoutAll)
		protectedAuth.POST("/change-password", authHandler.Change)
	}
	// Admin is deliberately protected even before concrete admin routes exist.
	if deps.AuthService != nil {
		admin := v1.Group("/admin", authdomain.Middleware(deps.AuthService, deps.Config.Session.CookieName), authdomain.RequireCSRF(deps.AuthService))
		if pool, ok := deps.Database.(*pgxpool.Pool); ok {
			admin.Use(middleware.AdminAudit(pool))
		}
		if deps.UserService != nil {
			usersHandler := handlers.NewUsers(deps.UserService)
			admin.GET("/users", middleware.RequirePermission("users.view"), usersHandler.List)
			admin.POST("/users", middleware.RequirePermission("users.create"), usersHandler.Create)
			admin.PATCH("/users/:id", middleware.RequirePermission("users.update"), usersHandler.Update)
			admin.PATCH("/users/:id/status", middleware.RequirePermission("users.update"), usersHandler.Status)
			admin.POST("/users/:id/roles", middleware.RequirePermission("roles.update"), usersHandler.AssignRole)
			admin.DELETE("/users/:id/roles/:role", middleware.RequirePermission("roles.update"), usersHandler.RemoveRole)
			admin.POST("/users/:id/revoke-sessions", middleware.RequirePermission("users.update"), usersHandler.Revoke)
		}
		if deps.ContentService != nil {
			contentHandler := handlers.NewContent(deps.ContentService)
			admin.GET("/media", middleware.RequirePermission("media.view"), contentHandler.MediaList)
			admin.POST("/media", middleware.RequirePermission("media.create"), contentHandler.MediaCreate)
			admin.GET("/technologies", middleware.RequirePermission("settings.view"), contentHandler.TechnologyList)
			admin.POST("/technologies", middleware.RequirePermission("settings.update"), contentHandler.TechnologyCreate)
			for _, item := range []struct{ path, permission string }{{"products", "products"}, {"services", "services"}, {"industries", "industries"}, {"case-studies", "case_studies"}} {
				group := admin.Group("/" + item.path)
				group.GET("", middleware.RequirePermission(item.permission+".view"), contentHandler.AdminList)
				group.GET("/:id", middleware.RequirePermission(item.permission+".view"), contentHandler.AdminGet)
				group.POST("", middleware.RequirePermission(item.permission+".create"), contentHandler.Create)
				group.PATCH("/:id", middleware.RequirePermission(item.permission+".update"), contentHandler.Update)
				group.POST("/:id/state", middleware.RequireAnyPermission(item.permission+".publish", item.permission+".archive"), contentHandler.State)
				group.POST("/:id/order", middleware.RequirePermission(item.permission+".update"), contentHandler.Order)
				group.PUT("/:id/seo", middleware.RequirePermission(item.permission+".update"), contentHandler.SEO)
				group.POST("/:id/media", middleware.RequirePermission("media.update"), contentHandler.AttachMedia)
				group.DELETE("/:id", middleware.RequirePermission(item.permission+".delete"), contentHandler.Delete)
				if item.path == "products" {
					group.PUT("/:id/features", middleware.RequirePermission("products.update"), contentHandler.Feature)
				}
			}
		}
		if deps.Operations != nil {
			admin.GET("/inquiries", middleware.RequirePermission("inquiries.view"), deps.Operations.InquiryList)
			admin.GET("/inquiries/export", middleware.RequirePermission("inquiries.export"), deps.Operations.InquiryExport)
			admin.GET("/inquiries/:id", middleware.RequirePermission("inquiries.view"), deps.Operations.InquiryGet)
			admin.PATCH("/inquiries/:id", middleware.RequirePermission("inquiries.update"), deps.Operations.InquiryUpdate)
			admin.GET("/applications", middleware.RequirePermission("applications.view"), deps.Operations.Applications)
			admin.PATCH("/applications/:id", middleware.RequirePermission("applications.update"), deps.Operations.ApplicationUpdate)
			admin.GET("/applications/:id/cv", middleware.RequirePermission("applications.download"), deps.Operations.CV)
			admin.GET("/careers", middleware.RequirePermission("careers.view"), deps.Operations.CareerAdminList)
			admin.POST("/careers", middleware.RequirePermission("careers.create"), deps.Operations.CareerSave)
			admin.PATCH("/careers/:id", middleware.RequirePermission("careers.update"), deps.Operations.CareerSave)
			admin.GET("/settings", middleware.RequirePermission("settings.view"), deps.Operations.Settings)
			admin.PUT("/settings/:key", middleware.RequirePermission("settings.update"), deps.Operations.Setting)
			admin.POST("/media/upload", middleware.RequirePermission("media.create"), deps.Operations.MediaUpload)
			admin.DELETE("/media/:id", middleware.RequirePermission("media.delete"), deps.Operations.MediaDelete)
		}
	} else {
		v1.Group("/admin", middleware.Authentication(deps.Authenticator))
	}

	engine.NoRoute(func(c *gin.Context) { response.Error(c, apperror.NotFound()) })
	engine.NoMethod(func(c *gin.Context) {
		response.Error(c, apperror.New(apperror.CodeNotFound, "The method is not allowed for this resource.", http.StatusMethodNotAllowed))
	})
	return engine
}
