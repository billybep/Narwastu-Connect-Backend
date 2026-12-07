package server

import (
	"time"

	"app/internal/admin"
	admindashboard "app/internal/admin/dashboard"
	"app/internal/auth"
	"app/internal/config"
	"app/internal/event"
	adminevent "app/internal/event/admin"
	"app/internal/finance"
	adminfinance "app/internal/finance/admin"
	"app/internal/member"
	myMiddleware "app/internal/middleware"
	"app/internal/organization"
	adminorganization "app/internal/organization/admin"
	"app/internal/schedule"
	adminschedule "app/internal/schedule/admin"
	"app/internal/sermon"
	supabase "app/internal/storage"
	"app/internal/verse"
	"app/internal/wartajemaat"

	fbauth "firebase.google.com/go/v4/auth"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

// Dependencies bundles all external dependencies required to wire HTTP routes and handlers.
type Dependencies struct {
	Config   config.Config
	DB       *gorm.DB
	Supabase *supabase.Client
	Firebase *fbauth.Client
}

// ConfigureMiddlewares attaches Echo logging, recovery, security headers, rate limiter, CORS, and audit middleware.
func ConfigureMiddlewares(e *echo.Echo) {
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.Secure())
	e.Use(echoMiddleware.RateLimiterWithConfig(echoMiddleware.RateLimiterConfig{
		Skipper: func(c echo.Context) bool {
			return c.Path() == "/health" || c.Request().URL.Path == "/health"
		},
		Store: echoMiddleware.NewRateLimiterMemoryStoreWithConfig(
			echoMiddleware.RateLimiterMemoryStoreConfig{
				Rate:      rate.Limit(20),
				Burst:     60,
				ExpiresIn: 3 * time.Minute,
			},
		),
	}))
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.OPTIONS},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))
	e.Use(myMiddleware.NewSecurityAuditMiddleware(nil))
}

// New builds and configures the Echo instance with all v1 routes and injected dependencies.
func New(deps Dependencies) *echo.Echo {
	e := echo.New()
	ConfigureMiddlewares(e)

	// ========================
	// 📌 Public Routes
	// ========================
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// Auth routes
	repo := auth.NewUserRepository(deps.DB)
	googleCfg := auth.NewGoogleOAuthConfigFrom(
		deps.Config.GoogleOAuth.ClientID,
		deps.Config.GoogleOAuth.ClientSecret,
		deps.Config.GoogleOAuth.RedirectURL,
	)
	svc := auth.NewAuthService(repo, googleCfg, deps.Firebase)
	h := auth.NewAuthHandler(svc)

	e.GET("/auth/google/login", h.GoogleLogin)
	e.GET("/auth/google/callback", h.GoogleCallback)
	e.POST("/auth/signout", h.SignOut)

	// Verse routes (public)
	verseRepo := verse.NewVerseRepository(deps.DB)
	verseSvc := verse.NewVerseService(verseRepo)
	verseH := verse.NewVerseHandler(verseSvc)

	e.GET("/verse/latest", verseH.GetLatestVerse)
	e.POST("/verse", verseH.CreateVerse)
	e.POST("/auth/mobile", h.MobileLogin)

	// ========================
	// 🔒 Protected Routes (/api/*)
	// ========================
	api := e.Group("/api", myMiddleware.JWTMiddleware(deps.Config.JWT.UserSecret))

	api.DELETE("/auth/delete", h.DeleteMyAccount)

	// Sample protected route
	api.GET("/me", func(c echo.Context) error {
		claims := c.Get("claims")
		return c.JSON(200, claims)
	})

	// Verse actions (protected)
	api.POST("/verse/:id/like", verseH.LikeVerse)
	api.POST("/verse/:id/share", verseH.ShareVerse)

	// Event routes
	eventRepo := event.NewRepository(deps.DB)
	eventSvc := event.NewService(eventRepo)
	eventH := event.NewHandler(eventSvc)
	eventH.RegisterRoutes(e, api)

	// Member (Weekly Birthday)
	memberRepo := member.NewRepository(deps.DB)
	memberSvc := member.NewService(memberRepo)
	memberH := member.NewHandler(memberSvc, deps.Supabase)

	// Sermon routes
	sermonRepo := sermon.NewRepository(deps.DB)
	sermonSvc := sermon.NewService(sermonRepo)
	sermonH := sermon.NewHandler(sermonSvc)

	// Services Schedule
	scheduleRepo := schedule.NewRepository(deps.DB)
	scheduleService := schedule.NewService(scheduleRepo)
	scheduleHandler := schedule.NewHandler(scheduleService)
	schedule.RegisterRoutes(e.Group(""), scheduleHandler)

	// Finance routes
	financeRepo := finance.NewRepository(deps.DB)
	financeSvc := finance.NewService(financeRepo)
	financeH := finance.NewHandler(financeSvc)
	finance.RegisterRoutes(api, financeH)

	// Organization
	organizationRepo := organization.NewRepository(deps.DB)
	organizationSvc := organization.NewService(organizationRepo)
	organizationH := organization.NewHandler(organizationSvc)
	organization.RegisterRoutes(api, organizationH)

	// ========================
	// 📰 Warta Jemaat Routes
	// ========================
	wartaService := wartajemaat.NewService(deps.DB, deps.Supabase)
	wartaHandler := wartajemaat.NewHandler(wartaService)
	wartajemaat.RegisterRoutes(e.Group(""), wartaHandler)

	// Public routes
	member.RegisterRoutes(e.Group(""), memberH)
	sermon.RegisterRoutes(e.Group(""), sermonH)

	/**
	ADMIN ROUTES ---------------------------------------------------------------
	*/
	adminRepo := admin.NewRepository(deps.DB)
	adminSvc := admin.NewService(adminRepo)
	adminH := admin.NewHandler(adminSvc)

	// Untuk admin kita pisahkan prefix /admin
	// dan group ini TIDAK menggunakan JWT global, karena login pakai 2FA dulu
	adminGroup := e.Group("/admin")
	admin.RegisterRoutes(adminGroup, adminH)

	// =========================
	// 🎉 Event Admin Routes
	// =========================
	eventAdminRepo := adminevent.NewRepository(deps.DB)
	eventAdminService := adminevent.NewService(eventAdminRepo)
	eventAdminHandler := adminevent.NewHandler(eventAdminService)
	adminevent.RegisterRoutes(adminGroup, eventAdminHandler)

	// =========================
	// 📊 Finance Admin Routes
	// =========================
	financeAdminService := adminfinance.NewService(financeRepo)
	financeAdminHandler := adminfinance.NewHandler(financeAdminService)
	adminfinance.RegisterRoutes(adminGroup, financeAdminHandler)

	// =========================
	// 📅 Schedule Admin Routes
	// =========================
	scheduleAdminRepo := adminschedule.NewRepository(deps.DB)
	scheduleAdminService := adminschedule.NewService(scheduleAdminRepo)
	scheduleAdminHandler := adminschedule.NewHandler(scheduleAdminService)
	adminschedule.RegisterRoutes(adminGroup, scheduleAdminHandler)

	// =========================
	// 🏢 Organization Admin Routes
	// =========================
	organizationAdminRepo := adminorganization.NewRepository(deps.DB)
	organizationAdminService := adminorganization.NewService(organizationAdminRepo)
	organizationAdminHandler := adminorganization.NewHandler(organizationAdminService, deps.Supabase)
	adminorganization.RegisterRoutes(adminGroup, organizationAdminHandler)

	// =========================
	// 📊 Dashboard Admin Routes
	// =========================
	dashboardRepo := admindashboard.NewRepository(deps.DB)
	dashboardService := admindashboard.NewService(dashboardRepo)
	dashboardHandler := admindashboard.NewHandler(dashboardService)
	admindashboard.RegisterRoutes(adminGroup, dashboardHandler)

	return e
}
