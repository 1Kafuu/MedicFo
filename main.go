package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"

	"medicfo/app/repository"
	"medicfo/app/service"
	"medicfo/config"
	"medicfo/database"
	_ "medicfo/docs"
	"medicfo/helper"
	"medicfo/middleware"
	"medicfo/route"
)

const jwtSecretMinLength = 32

// @title                       MedicFo Backend API
// @version                     1.0
// @description                 Sistem Manajemen dan Rekam Medis Rumah Sakit (E-Healthcare Backend) menggunakan Go, Fiber, PostgreSQL, dan MongoDB.
// @description                 Endpoint terproteksi menggunakan Bearer JWT pada header Authorization.
// @BasePath                    /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Isi dengan format: Bearer <access_token>
func main() {
	config.LoadENV()
	logger := config.NewLogger()

	role := flag.String("role", config.GetENV("APP_ROLE", "api"), "api | worker | all")
	flag.Parse()
	runAPI := *role == "api" || *role == "all"
	runWorker := *role == "worker" || *role == "all"
	if !runAPI && !runWorker {
		logger.Error("role tidak dikenal", slog.String("role", *role))
		os.Exit(1)
	}

	pool, err := database.NewPool(context.Background())
	if err != nil {
		logger.Error("gagal terhubung ke PostgreSQL", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if runWorker {
		stopWorker, err := startWorker(ctx, logger, pool)
		if err != nil {
			logger.Error("gagal menyalakan worker", slog.String("error", err.Error()))
			os.Exit(1)
		}
		defer stopWorker()
	}

	var app *fiber.App
	if runAPI {
		jwtSecret := config.GetENV("JWT_SECRET", "")
		if len(jwtSecret) < jwtSecretMinLength {
			logger.Error("JWT_SECRET tidak ada atau terlalu pendek", slog.Int("minLength", jwtSecretMinLength))
			os.Exit(1)
		}

		mongoClient, err := database.NewMongoClient(context.Background())
		if err != nil {
			logger.Error("gagal terhubung ke MongoDB", slog.String("error", err.Error()))
			os.Exit(1)
		}
		defer func() {
			disconnectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = mongoClient.Disconnect(disconnectCtx)
		}()
		mongoDB := mongoClient.Database(config.GetENV("MONGO_DATABASE", "medicfo_backend"))

		medicalRecordRepo := repository.NewMedicalRecordRepository(mongoDB)
		if err := medicalRecordRepo.EnsureIndexes(context.Background()); err != nil {
			logger.Error("gagal membuat index medical_records", slog.String("error", err.Error()))
			os.Exit(1)
		}
		reviewRepo := repository.NewReviewRepository(mongoDB)
		if err := reviewRepo.EnsureIndexes(context.Background()); err != nil {
			logger.Error("gagal membuat index doctor_reviews", slog.String("error", err.Error()))
			os.Exit(1)
		}
		analyticsRepo := repository.NewAnalyticsRepository(mongoDB)

		permissionRepo := repository.NewPermissionRepository(pool)
		rawPermissions, err := permissionRepo.ListRolePermissions(context.Background())
		if err != nil {
			logger.Error("gagal memuat permissions", slog.String("error", err.Error()))
			os.Exit(1)
		}
		permissionSet := helper.NewPermissionSet(rawPermissions)

		jwtManager := helper.NewJWTManager(
			jwtSecret,
			config.GetENV("JWT_ISSUER", "medicfo"),
			time.Duration(config.GetENVInt("JWT_ACCESS_TTL_MINUTES", 15))*time.Minute,
		)
		refreshTTL := time.Duration(config.GetENVInt("JWT_REFRESH_TTL_DAYS", 7)) * 24 * time.Hour
		txManager := repository.NewTxManager(pool)
		userRepo := repository.NewUserRepository(pool)
		doctorRepo := repository.NewDoctorRepository(pool)

		authSvc := service.NewAuthService(
			userRepo,
			repository.NewTokenRepository(pool),
			jwtManager,
			txManager,
			refreshTTL,
		)
		doctorSvc := service.NewDoctorService(doctorRepo, userRepo)
		scheduleSvc := service.NewScheduleService(repository.NewScheduleRepository(pool), doctorRepo)
		appointmentSvc := service.NewAppointmentService(
			txManager,
			repository.NewAppointmentRepository(pool),
			repository.NewScheduleCounterRepository(pool),
			repository.NewOutboxRepository(pool),
		)
		appointmentLookupRepo := repository.NewAppointmentLookupRepository(pool)
		medicalRecordSvc := service.NewMedicalRecordService(
			medicalRecordRepo,
			doctorRepo,
			userRepo,
			appointmentLookupRepo,
			permissionSet,
		)
		reviewSvc := service.NewReviewService(reviewRepo, doctorRepo)
		analyticsSvc := service.NewAnalyticsService(analyticsRepo, doctorRepo, permissionSet)
		reportSvc := service.NewReportService(repository.NewReportRepository(pool))

		inspector := config.NewInspector()
		defer inspector.Close()
		notificationSvc := service.NewNotificationService(
			repository.NewNotificationRepository(pool),
			repository.NewOutboxRelayRepository(pool),
			inspector,
		)

		app = fiber.New(fiber.Config{ErrorHandler: route.ErrorHandler})
		allowedOrigins := strings.TrimSpace(config.GetENV("ALLOWED_ORIGINS", "http://localhost:5173"))
		if allowedOrigins == "" || strings.Contains(allowedOrigins, "*") {
			logger.Error("ALLOWED_ORIGINS kosong atau wildcard")
			os.Exit(1)
		}
		middleware.RegisterHTTP(app, logger, allowedOrigins)
		route.Register(app, route.Dependencies{
			Pool:                 pool,
			JWT:                  jwtManager,
			AuthService:          authSvc,
			DoctorService:        doctorSvc,
			NotificationService:  notificationSvc,
			Permissions:          permissionSet,
			ScheduleService:      scheduleSvc,
			AppointmentService:   appointmentSvc,
			MedicalRecordService: medicalRecordSvc,
			ReviewService:        reviewSvc,
			AnalyticsService:     analyticsSvc,
			ReportService:        reportSvc,
			EnableSwagger:        config.GetENV("SWAGGER_ENABLED", "false") == "true",
		})

		port := config.GetENV("APP_PORT", "3000")
		logger.Info("server berjalan", slog.String("port", port))
		go func() {
			if err := app.Listen(":" + port); err != nil {
				logger.Error("server berhenti", slog.String("error", err.Error()))
				os.Exit(1)
			}
		}()
	}

	<-ctx.Done()
	logger.Info("sinyal berhenti diterima, menutup server...")
	if app != nil {
		_ = app.Shutdown()
	}
}
