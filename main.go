// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"extend-discord/pkg/admin"
	"extend-discord/pkg/ags"
	"extend-discord/pkg/clan"
	"extend-discord/pkg/config"
	"extend-discord/pkg/discord"
	"extend-discord/pkg/leaderboard"
	"extend-discord/pkg/partycache"
	"extend-discord/pkg/rolesync"
	"extend-discord/pkg/service"
	"extend-discord/pkg/taskscheduler"
	"extend-discord/pkg/usertoken"
	"extend-discord/pkg/web"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/go-openapi/loads"

	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/cloudsave"

	"extend-discord/pkg/common"

	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"

	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/iam"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/propagators/b3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	pb "extend-discord/pkg/pb"
	ts "extend-discord/pkg/pb/task_scheduler"

	sdkAuth "github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/utils/auth"
	prometheusGrpc "github.com/grpc-ecosystem/go-grpc-prometheus"
	prometheusCollectors "github.com/prometheus/client_golang/prometheus/collectors"
)

const (
	metricsEndpoint     = "/metrics"
	metricsPort         = 8080
	grpcServerPort      = 6565
	grpcGatewayHTTPPort = 8000
)

var (
	serviceName = "extend-app-service-extension"
	logLevelStr = common.GetEnv("LOG_LEVEL", "info")
	basePath    = common.GetBasePath()
)

func parseSlogLevel(levelStr string) slog.Level {
	switch strings.ToLower(levelStr) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error", "fatal", "panic":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func main() {
	slogLevel := parseSlogLevel(logLevelStr)
	opts := &slog.HandlerOptions{
		Level: slogLevel,
	}
	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler)
	slog.SetDefault(logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	loggingOptions := []logging.Option{
		logging.WithLogOnEvents(logging.StartCall, logging.FinishCall, logging.PayloadReceived, logging.PayloadSent),
		logging.WithFieldsFromContext(func(ctx context.Context) logging.Fields {
			if span := trace.SpanContextFromContext(ctx); span.IsSampled() {
				return logging.Fields{"traceID", span.TraceID().String()}
			}

			return nil
		}),
		logging.WithLevels(logging.DefaultClientCodeToLevel),
		logging.WithDurationField(logging.DurationToDurationField),
	}

	unaryServerInterceptors := []grpc.UnaryServerInterceptor{
		prometheusGrpc.UnaryServerInterceptor,
		logging.UnaryServerInterceptor(common.InterceptorLogger(logger), loggingOptions...),
	}
	streamServerInterceptors := []grpc.StreamServerInterceptor{
		prometheusGrpc.StreamServerInterceptor,
		logging.StreamServerInterceptor(common.InterceptorLogger(logger), loggingOptions...),
	}

	// Preparing the IAM authorization
	var tokenRepo repository.TokenRepository = sdkAuth.DefaultTokenRepositoryImpl()
	var configRepo repository.ConfigRepository = sdkAuth.DefaultConfigRepositoryImpl()
	var refreshRepo repository.RefreshTokenRepository = &sdkAuth.RefreshTokenImpl{RefreshRate: 0.8, AutoRefresh: true}

	oauthService := iam.OAuth20Service{
		Client:                 factory.NewIamClient(configRepo),
		TokenRepository:        tokenRepo,
		RefreshTokenRepository: refreshRepo,
		ConfigRepository:       configRepo,
	}

	if strings.ToLower(common.GetEnv("PLUGIN_GRPC_SERVER_AUTH_ENABLED", "true")) == "true" {
		refreshInterval := common.GetEnvInt("REFRESH_INTERVAL", 600)
		common.Validator = common.NewTokenValidator(oauthService, time.Duration(refreshInterval)*time.Second, true)
		err := common.Validator.Initialize(ctx)
		if err != nil {
			logger.Info(err.Error())
		}

		unaryServerInterceptor := common.NewUnaryAuthServerIntercept()
		serverServerInterceptor := common.NewStreamAuthServerIntercept()

		unaryServerInterceptors = append(unaryServerInterceptors, unaryServerInterceptor)
		streamServerInterceptors = append(streamServerInterceptors, serverServerInterceptor)
		logger.Info("added auth interceptors")
	}

	// Create gRPC Server
	s := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(unaryServerInterceptors...),
		grpc.ChainStreamInterceptor(streamServerInterceptors...),
	)

	// Configure IAM authorization
	clientId := configRepo.GetClientId()
	clientSecret := configRepo.GetClientSecret()
	if err := oauthService.LoginClient(&clientId, &clientSecret); err != nil {
		logger.Error("error unable to login using clientId and clientSecret", "error", err)
		os.Exit(1)
	}

	// Initialize the AccelByte CloudSave service
	adminGameRecordService := cloudsave.AdminGameRecordService{
		Client:           factory.NewCloudsaveClient(configRepo),
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}
	adminPlayerRecordService := cloudsave.AdminPlayerRecordService{
		Client:           factory.NewCloudsaveClient(configRepo),
		ConfigRepository: configRepo,
		TokenRepository:  tokenRepo,
	}

	// Initialize config manager with CloudSave
	namespace := common.GetEnv("AB_NAMESPACE", "")
	if namespace == "" {
		logger.Error("AB_NAMESPACE environment variable is required")
		os.Exit(1)
	}

	guildID := common.GetEnv("DISCORD_GUILD_ID", "")
	if guildID == "" {
		logger.Error("DISCORD_GUILD_ID environment variable is required")
		os.Exit(1)
	}

	cloudSaveClient := config.NewCloudSaveClient(&adminGameRecordService, namespace)
	configManager := config.NewManager(cloudSaveClient, namespace, guildID, logger)

	if err := configManager.LoadInitial(ctx); err != nil {
		logger.Error("failed to load config from CloudSave", "error", err)
		os.Exit(1)
	}

	// Start config refresh loop
	configManager.StartRefreshLoop(ctx)

	discordBotToken := common.GetEnv("DISCORD_BOT_TOKEN", "")
	if discordBotToken == "" {
		logger.Error("DISCORD_BOT_TOKEN is required for role sync")
		os.Exit(1)
	}
	roleClient := discord.NewRoleClient(discordBotToken)
	entitlementClient := ags.NewEntitlementClient(tokenRepo, configRepo)
	statisticsClient := ags.NewStatisticsClient(tokenRepo, configRepo)
	roleSyncService := rolesync.NewServiceWithStatistics(configManager, configManager, entitlementClient, statisticsClient, roleClient)

	// Register Service
	myServiceServer := service.NewMyServiceServer(tokenRepo, configRepo, refreshRepo)
	pb.RegisterServiceServer(s, myServiceServer)

	// Enable gRPC Reflection
	reflection.Register(s)

	// Enable gRPC Health Check
	grpc_health_v1.RegisterHealthServer(s, health.NewServer())

	// Create a new HTTP server for the gRPC-Gateway
	grpcGateway, err := common.NewGateway(ctx, fmt.Sprintf("localhost:%d", grpcServerPort), basePath)
	if err != nil {
		logger.Error("failed to create gRPC-Gateway", "error", err)
		os.Exit(1)
	}

	// Initialize AGS IAM client for account linking
	iamClient := ags.NewIAMClient(tokenRepo, configRepo)
	logger.Info("AGS IAM client initialized for account linking")

	// Initialize leaderboard service and task scheduler handler
	leaderboardClient := ags.NewLeaderboardClient(tokenRepo, configRepo)
	leaderboardService := leaderboard.NewService(
		leaderboardClient,
		iamClient,
		roleClient,
		configManager,
		logger,
	)
	taskSchedulerHandler := taskscheduler.NewHandler(leaderboardService, logger)
	ts.RegisterScheduledTaskHandlerServer(s, taskSchedulerHandler)
	logger.Info("Task scheduler service registered")

	// Initialize admin handler
	adminAuthService := admin.NewAuthService(tokenRepo, configRepo)
	adminHandler := admin.NewHandler(adminAuthService, configManager, roleClient, logger)
	logger.Info("Admin handler initialized", "auth_disabled", adminAuthService.IsAuthDisabled())

	// Initialize Discord interactions handler (optional based on env var)
	var discordHandler *discord.Handler
	var linkHandler *discord.LinkHandler
	var linkAPIHandler *discord.LinkAPIHandler
	var pageHandler *discord.PageHandler
	var userTokenProvider *usertoken.Provider

	discordPublicKey := common.GetEnv("DISCORD_PUBLIC_KEY", "")
	discordClientID := common.GetEnv("DISCORD_CLIENT_ID", "")
	discordClientSecret := common.GetEnv("DISCORD_CLIENT_SECRET", "")
	discordRedirectURI := common.GetEnv("DISCORD_REDIRECT_URI", "")
	discordStateSecret := common.GetEnv("DISCORD_STATE_SECRET", "change-this-to-a-secure-random-string")
	abBaseURL := common.GetEnv("AB_BASE_URL", "")
	launchRedirectBaseURL := strings.TrimRight(abBaseURL, "/") + basePath

	if discordPublicKey != "" {
		var discordErr error
		discordHandler, discordErr = discord.NewHandler(discordPublicKey, logger)
		if discordErr != nil {
			logger.Error("failed to create Discord handler", "error", discordErr)
			os.Exit(1)
		}
		logger.Info("Discord interactions handler initialized")
		discordHandler.SetRoleSyncService(roleSyncService, iamClient)

		// Initialize session client and wire versus dependencies
		sessionClient := ags.NewSessionClient(tokenRepo, configRepo)
		discordHandler.SetVersusService(sessionClient, roleClient)
		logger.Info("Discord versus challenge handler initialized")

		tokenCryptor, cryptoErr := usertoken.NewTokenCryptor(discordStateSecret, 1)
		if cryptoErr != nil {
			logger.Error("failed to initialize user token cryptor", "error", cryptoErr)
			os.Exit(1)
		}
		tokenVault, vaultErr := usertoken.NewCloudSaveVault(&adminPlayerRecordService, namespace, tokenCryptor)
		if vaultErr != nil {
			logger.Error("failed to initialize user token vault", "error", vaultErr)
			os.Exit(1)
		}
		userTokenProvider = usertoken.NewProvider(tokenVault, iamClient)
		discordHandler.SetUserTokenProvider(userTokenProvider)
		logger.Info("User token provider initialized")

		groupClient := ags.NewGroupClient(tokenRepo, configRepo)
		clanStore, clanStoreErr := clan.NewCloudSaveStore(&adminGameRecordService, namespace)
		if clanStoreErr != nil {
			logger.Error("failed to initialize clan cloudsave store", "error", clanStoreErr)
			os.Exit(1)
		}
		clanCache := clan.NewWhitelistCache(clanStore)
		if err = clanCache.Load(ctx); err != nil {
			logger.Error("failed to load clan whitelist cache", "error", err)
			os.Exit(1)
		}
		clanService := clan.NewService(
			clanStore,
			clanCache,
			groupClient,
			iamClient,
			roleClient,
			&clanDiscordMessenger{client: roleClient},
			configManager.GetClanConfig,
			guildID,
			logger,
		)
		clanService.StartCacheRefreshLoop(ctx, 5*time.Minute)
		discordHandler.SetClanService(clanService)
		logger.Info("Discord clan sync handler initialized")

		// Initialize leaderboard and statistics clients for /rank command
		leaderboardClient := ags.NewLeaderboardClient(tokenRepo, configRepo)
		statisticsClient := ags.NewStatisticsClient(tokenRepo, configRepo)
		discordHandler.SetRankService(leaderboardClient, statisticsClient, configManager.GetRankConfig)
		logger.Info("Discord rank command handler initialized")

		// Initialize match command handler
		discordHandler.SetMatchService(configManager.GetMatchConfig)
		logger.Info("Discord match command handler initialized")

		// Initialize party command handler
		discordHandler.SetPartyService(configManager.GetPartyConfig)
		cacheStore, cacheErr := partycache.NewCloudSavePartyCache(&adminGameRecordService, namespace)
		if cacheErr != nil {
			logger.Error("failed to initialize party cache", "error", cacheErr)
			os.Exit(1)
		}
		discordHandler.SetPartyCache(cacheStore)
		logger.Info("Discord create-party command handler initialized")

		// Set game launch config getter
		discordHandler.SetGameLaunchConfigGetter(configManager.GetGameLaunchConfig)
		discordHandler.SetLaunchRedirectBaseURL(launchRedirectBaseURL)
		logger.Info("Discord game launch config initialized")

		// Initialize link handler if OAuth credentials are provided
		if discordClientID != "" && discordClientSecret != "" && discordRedirectURI != "" {
			linkConfig := &discord.LinkConfig{
				ClientID:     discordClientID,
				ClientSecret: discordClientSecret,
				RedirectURI:  discordRedirectURI,
				StateSecret:  discordStateSecret,
				BasePath:     basePath,
			}

			linkHandler = discord.NewLinkHandler(linkConfig, iamClient, logger)
			linkHandler.SetOAuthActionResumer(discordHandler)
			linkHandler.SetRefreshTokenStore(userTokenProvider)
			discordHandler.SetLinkHandler(linkHandler)
			logger.Info("Discord account linking handler initialized")

			// Initialize link API handler
			linkAPIHandler = discord.NewLinkAPIHandler(iamClient, roleSyncService, logger, discordStateSecret)
			logger.Info("Discord link API handler initialized")

			// Initialize page handler
			pageHandler, discordErr = discord.NewPageHandler(basePath, logger)
			if discordErr != nil {
				logger.Error("failed to create page handler", "error", discordErr)
				os.Exit(1)
			}
			logger.Info("Discord link page handler initialized")
		} else {
			logger.Info("Discord account linking disabled (missing OAuth credentials)")
		}
	} else {
		logger.Info("Discord interactions handler disabled (DISCORD_PUBLIC_KEY not set)")
	}

	// Start the gRPC-Gateway HTTP server
	go func() {
		swaggerDir := "gateway/apidocs" // Path to swagger directory
		launchRedirectHandler := discord.NewLaunchRedirectHandler(configManager.GetGameLaunchConfig, logger)
		grpcGatewayHTTPServer := newGRPCGatewayHTTPServer(
			fmt.Sprintf(":%d", grpcGatewayHTTPPort),
			grpcGateway,
			logger,
			swaggerDir,
			discordHandler,
			linkHandler,
			linkAPIHandler,
			pageHandler,
			adminHandler,
			launchRedirectHandler,
		)
		logger.Info("starting gRPC-Gateway HTTP server", "port", grpcGatewayHTTPPort)
		if err := grpcGatewayHTTPServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("failed to run gRPC-Gateway HTTP server", "error", err)
			os.Exit(1)
		}
	}()

	prometheusGrpc.Register(s)

	// Register Prometheus Metrics
	prometheusRegistry := prometheus.NewRegistry()
	prometheusRegistry.MustRegister(
		prometheusCollectors.NewGoCollector(),
		prometheusCollectors.NewProcessCollector(prometheusCollectors.ProcessCollectorOpts{}),
		prometheusGrpc.DefaultServerMetrics,
	)

	go func() {
		http.Handle(metricsEndpoint, promhttp.HandlerFor(prometheusRegistry, promhttp.HandlerOpts{}))
		if err := http.ListenAndServe(fmt.Sprintf(":%d", metricsPort), nil); err != nil {
			logger.Error("failed to start metrics server", "error", err)
			os.Exit(1)
		}
	}()
	logger.Info("serving prometheus metrics", "port", metricsPort, "endpoint", metricsEndpoint)

	// Set Tracer Provider
	if val := common.GetEnv("OTEL_SERVICE_NAME", ""); val != "" {
		serviceName = "extend-app-se-" + strings.ToLower(val)
	}
	tracerProvider, err := common.NewTracerProvider(serviceName)
	if err != nil {
		logger.Error("failed to create tracer provider", "error", err)
		os.Exit(1)
	}
	otel.SetTracerProvider(tracerProvider)
	defer func(ctx context.Context) {
		if err := tracerProvider.Shutdown(ctx); err != nil {
			logger.Error("failed to shutdown tracer provider", "error", err)
			os.Exit(1)
		}
	}(ctx)

	// Set Text Map Propagator
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			b3.New(),
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)

	// Start gRPC Server
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcServerPort))
	if err != nil {
		logger.Error("failed to listen to tcp", "port", grpcServerPort, "error", err)
		os.Exit(1)
	}
	go func() {
		if err = s.Serve(lis); err != nil {
			logger.Error("failed to run gRPC server", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("app server started", "service", serviceName)

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	logger.Info("signal received")
}

type clanDiscordMessenger struct {
	client *discord.RoleClient
}

func (m *clanDiscordMessenger) CreateDMChannel(ctx context.Context, userID string) (string, error) {
	return m.client.CreateDMChannel(ctx, userID)
}

func (m *clanDiscordMessenger) SendMessage(ctx context.Context, channelID string, content string) error {
	return m.client.SendMessage(ctx, channelID, content, nil)
}

func newGRPCGatewayHTTPServer(
	addr string, handler http.Handler, logger *slog.Logger, swaggerDir string,
	discordHandler *discord.Handler,
	linkHandler *discord.LinkHandler,
	linkAPIHandler *discord.LinkAPIHandler,
	pageHandler *discord.PageHandler,
	adminHandler *admin.Handler,
	launchRedirectHandler *discord.LaunchRedirectHandler,
) *http.Server {
	// Create a new ServeMux
	mux := http.NewServeMux()

	// Register Discord interactions handler BEFORE the catch-all
	if discordHandler != nil {
		discordPath := fmt.Sprintf("%s/interactions", basePath)
		mux.Handle(discordPath, discordHandler)
		logger.Info("registered Discord interactions endpoint", "path", discordPath)
	}

	// Register Discord account linking routes
	if linkHandler != nil {
		callbackPath := fmt.Sprintf("%s/link/callback", basePath)
		mux.HandleFunc(callbackPath, linkHandler.HandleCallback)
		logger.Info("registered Discord link callback endpoint", "path", callbackPath)
	}

	// Register game launch redirect endpoint
	if launchRedirectHandler != nil {
		launchPath := fmt.Sprintf("%s/launch_game", basePath)
		mux.Handle(launchPath, launchRedirectHandler)
		logger.Info("registered game launch redirect endpoint", "path", launchPath)
	}

	if linkAPIHandler != nil {
		configPath := fmt.Sprintf("%s/link/api/config", basePath)
		registerPath := fmt.Sprintf("%s/link/api/register", basePath)
		loginPath := fmt.Sprintf("%s/link/api/login", basePath)
		sendVerificationCodePath := fmt.Sprintf("%s/link/api/send-verification-code", basePath)
		verifyEmailPath := fmt.Sprintf("%s/link/api/verify-email", basePath)
		mux.HandleFunc(configPath, linkAPIHandler.HandleConfig)
		mux.HandleFunc(registerPath, linkAPIHandler.HandleRegister)
		mux.HandleFunc(loginPath, linkAPIHandler.HandleLogin)
		mux.HandleFunc(sendVerificationCodePath, linkAPIHandler.HandleSendVerificationCode)
		mux.HandleFunc(verifyEmailPath, linkAPIHandler.HandleVerifyEmail)
		logger.Info("registered Discord link API endpoints", "register", registerPath, "login", loginPath)
	}

	if pageHandler != nil {
		// Serve React SPA for /discord/link/* routes
		linkPath := fmt.Sprintf("%s/link/", basePath)
		reactFS := web.ReactApp()
		mux.HandleFunc(linkPath, func(w http.ResponseWriter, r *http.Request) {
			// Check if the request is for a static asset (has file extension)
			path := strings.TrimPrefix(r.URL.Path, linkPath)
			if path == "" {
				path = "index.html"
			}

			// Try to serve the file directly
			file, err := reactFS.(interface {
				Open(name string) (fs.File, error)
			}).Open(path)
			if err == nil {
				file.Close()
				http.StripPrefix(linkPath, http.FileServer(http.FS(reactFS))).ServeHTTP(w, r)
				return
			}

			// For SPA client-side routing, serve index.html for all other paths
			indexFile, err := reactFS.(interface {
				Open(name string) (fs.File, error)
			}).Open("index.html")
			if err != nil {
				http.Error(w, "Not Found", http.StatusNotFound)
				return
			}
			defer indexFile.Close()

			stat, err := indexFile.Stat()
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			http.ServeContent(w, r, "index.html", stat.ModTime(), indexFile.(fs.File).(interface {
				io.ReadSeeker
			}).(io.ReadSeeker))
		})
		logger.Info("registered React SPA for Discord link pages", "path", linkPath)

		// Keep legacy static files for backward compatibility
		staticPath := fmt.Sprintf("%s/link/static/", basePath)
		staticFS := http.FileServer(http.FS(web.Static()))
		mux.Handle(staticPath, http.StripPrefix(staticPath, staticFS))
		logger.Info("registered Discord link static files", "path", staticPath)
	}

	// Register admin routes
	if adminHandler != nil {
		adminAuthCheckPath := fmt.Sprintf("%s/admin/api/auth/check", basePath)
		mux.HandleFunc(adminAuthCheckPath, adminHandler.HandleAuthCheck)
		logger.Info("registered admin auth check endpoint", "path", adminAuthCheckPath)

		// Config endpoint
		adminConfigPath := fmt.Sprintf("%s/admin/api/config", basePath)
		mux.HandleFunc(adminConfigPath, adminHandler.HandleConfig)
		logger.Info("registered admin config endpoint", "path", adminConfigPath)

		// Role mappings endpoints (handles all methods and sub-paths)
		adminRoleMappingsPath := fmt.Sprintf("%s/admin/api/role-mappings", basePath)
		mux.HandleFunc(adminRoleMappingsPath, adminHandler.HandleRoleMappings)
		mux.HandleFunc(adminRoleMappingsPath+"/", adminHandler.HandleRoleMappings)
		logger.Info("registered admin role-mappings endpoint", "path", adminRoleMappingsPath)

		// Discord roles endpoint (fetch from Discord API)
		adminDiscordRolesPath := fmt.Sprintf("%s/admin/api/discord/roles", basePath)
		mux.HandleFunc(adminDiscordRolesPath, adminHandler.HandleDiscordRoles)
		logger.Info("registered admin discord roles endpoint", "path", adminDiscordRolesPath)

		// Discord role aliases endpoint (stored config)
		adminDiscordRoleAliasesPath := fmt.Sprintf("%s/admin/api/discord-role-aliases", basePath)
		mux.HandleFunc(adminDiscordRoleAliasesPath, adminHandler.HandleDiscordRoleAliases)
		logger.Info("registered admin discord role aliases endpoint", "path", adminDiscordRoleAliasesPath)

		// Leaderboard post config endpoint
		adminLeaderboardPostPath := fmt.Sprintf("%s/admin/api/leaderboard-post", basePath)
		mux.HandleFunc(adminLeaderboardPostPath, adminHandler.HandleLeaderboardPostConfig)
		logger.Info("registered admin leaderboard post config endpoint", "path", adminLeaderboardPostPath)

		// Rank config endpoint
		adminRankPath := fmt.Sprintf("%s/admin/api/rank", basePath)
		mux.HandleFunc(adminRankPath, adminHandler.HandleRankConfig)
		logger.Info("registered admin rank config endpoint", "path", adminRankPath)

		// Match config endpoint
		adminMatchPath := fmt.Sprintf("%s/admin/api/match", basePath)
		mux.HandleFunc(adminMatchPath, adminHandler.HandleMatchConfig)
		logger.Info("registered admin match config endpoint", "path", adminMatchPath)

		// Party config endpoint
		adminPartyPath := fmt.Sprintf("%s/admin/api/party", basePath)
		mux.HandleFunc(adminPartyPath, adminHandler.HandlePartyConfig)
		logger.Info("registered admin party config endpoint", "path", adminPartyPath)

		// Clan config endpoint
		adminClanPath := fmt.Sprintf("%s/admin/api/clan", basePath)
		mux.HandleFunc(adminClanPath, adminHandler.HandleClanConfig)
		logger.Info("registered admin clan config endpoint", "path", adminClanPath)

		// Game launch config endpoint
		adminGameLaunchPath := fmt.Sprintf("%s/admin/api/game-launch", basePath)
		mux.HandleFunc(adminGameLaunchPath, adminHandler.HandleGameLaunchConfig)
		logger.Info("registered admin game launch config endpoint", "path", adminGameLaunchPath)

		// Statistics role mappings endpoints
		adminStatsRoleMappingsPath := fmt.Sprintf("%s/admin/api/statistics-role-mappings", basePath)
		mux.HandleFunc(adminStatsRoleMappingsPath, adminHandler.HandleStatisticsRoleMappings)
		mux.HandleFunc(adminStatsRoleMappingsPath+"/", adminHandler.HandleStatisticsRoleMappings)
		logger.Info("registered admin statistics role mappings endpoint", "path", adminStatsRoleMappingsPath)

		// Serve admin SPA for /discord/admin/* routes
		adminPath := fmt.Sprintf("%s/admin/", basePath)
		adminFS := web.AdminApp()
		mux.HandleFunc(adminPath, func(w http.ResponseWriter, r *http.Request) {
			// Check if the request is for a static asset (has file extension)
			path := strings.TrimPrefix(r.URL.Path, adminPath)
			if path == "" {
				path = "index.html"
			}

			// Try to serve the file directly
			file, err := adminFS.(interface {
				Open(name string) (fs.File, error)
			}).Open(path)
			if err == nil {
				file.Close()
				http.StripPrefix(adminPath, http.FileServer(http.FS(adminFS))).ServeHTTP(w, r)
				return
			}

			// For SPA client-side routing, serve index.html for all other paths
			indexFile, err := adminFS.(interface {
				Open(name string) (fs.File, error)
			}).Open("index.html")
			if err != nil {
				http.Error(w, "Not Found", http.StatusNotFound)
				return
			}
			defer indexFile.Close()

			stat, err := indexFile.Stat()
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			http.ServeContent(w, r, "index.html", stat.ModTime(), indexFile.(fs.File).(interface {
				io.ReadSeeker
			}).(io.ReadSeeker))
		})
		logger.Info("registered admin SPA", "path", adminPath)
	}

	// Add the gRPC-Gateway handler
	mux.Handle("/", handler)

	// Serve Swagger UI and JSON
	serveSwaggerUI(mux)
	serveSwaggerJSON(mux, swaggerDir)

	// Add logging middleware
	loggedMux := loggingMiddleware(logger, mux)

	return &http.Server{
		Addr:     addr,
		Handler:  loggedMux,
		ErrorLog: log.New(os.Stderr, "httpSrv: ", log.LstdFlags), // Configure the logger for the HTTP server
	}
}

// loggingMiddleware is a middleware that logs HTTP requests
func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		duration := time.Since(start)
		logger.Info("HTTP request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", duration,
		)
	})
}

func serveSwaggerUI(mux *http.ServeMux) {
	swaggerUIDir := "third_party/swagger-ui"
	fileServer := http.FileServer(http.Dir(swaggerUIDir))
	swaggerUiPath := fmt.Sprintf("%s/apidocs/", basePath)
	mux.Handle(swaggerUiPath, http.StripPrefix(swaggerUiPath, fileServer))
}

func serveSwaggerJSON(mux *http.ServeMux, swaggerDir string) {
	fileHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		matchingFiles, err := filepath.Glob(filepath.Join(swaggerDir, "*.swagger.json"))
		if err != nil || len(matchingFiles) == 0 {
			http.Error(w, "Error finding Swagger JSON file", http.StatusInternalServerError)

			return
		}

		firstMatchingFile := matchingFiles[0]
		swagger, err := loads.Spec(firstMatchingFile)
		if err != nil {
			http.Error(w, "Error parsing Swagger JSON file", http.StatusInternalServerError)

			return
		}

		// Update the base path
		swagger.Spec().BasePath = basePath

		updatedSwagger, err := swagger.Spec().MarshalJSON()
		if err != nil {
			http.Error(w, "Error serializing updated Swagger JSON", http.StatusInternalServerError)

			return
		}
		var prettySwagger bytes.Buffer
		err = json.Indent(&prettySwagger, updatedSwagger, "", "  ")
		if err != nil {
			http.Error(w, "Error formatting updated Swagger JSON", http.StatusInternalServerError)

			return
		}

		_, err = w.Write(prettySwagger.Bytes())
		if err != nil {
			http.Error(w, "Error writing Swagger JSON response", http.StatusInternalServerError)

			return
		}
	})
	apidocsPath := fmt.Sprintf("%s/apidocs/api.json", basePath)
	mux.Handle(apidocsPath, fileHandler)
}
