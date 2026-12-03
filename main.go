package main

import (
	"context"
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

	// 1. Secret JWT wajib ada dan cukup panjang — fail fast.
	jwtSecret := config.GetENV("JWT_SECRET", "")
	if len(jwtSecret) < jwtSecretMinLength {
		logger.Error("JWT_SECRET tidak ada atau terlalu pendek",
			slog.Int("minLength", jwtSecretMinLength))
		os.Exit(1)
	}

	// 2. Koneksi database — fail fast juga.
	pool, err := database.NewPool(context.Background())
	if err != nil {
		logger.Error("gagal terhubung ke PostgreSQL", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	mongoClient, err := database.NewMongoClient(context.Background())
	if err != nil {
		logger.Error("gagal terhubung ke MongoDB", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mongoClient.Disconnect(ctx)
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

	// 3. Susun dependensi: helper → repository → service → route.
	jwtManager := helper.NewJWTManager(
		jwtSecret,
		config.GetENV("JWT_ISSUER", "medicfo"),
		time.Duration(config.GetENVInt("JWT_ACCESS_TTL_MINUTES", 15))*time.Minute,
	)
	refreshTTL := time.Duration(config.GetENVInt("JWT_REFRESH_TTL_DAYS", 7)) * 24 * time.Hour

	txManager := repository.NewTxManager(pool)

	userRepo := repository.NewUserRepository(pool)

	authSvc := service.NewAuthService(
		userRepo,
		repository.NewTokenRepository(pool),
		jwtManager,
		txManager,
		refreshTTL,
	)

	doctorRepo := repository.NewDoctorRepository(pool)
	doctorSvc := service.NewDoctorService(doctorRepo, userRepo)
	scheduleRepo := repository.NewScheduleRepository(pool)
	scheduleSvc := service.NewScheduleService(scheduleRepo, doctorRepo)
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

	// 4. Fiber + error handler terpusat.
	app := fiber.New(fiber.Config{ErrorHandler: route.ErrorHandler})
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
		Permissions:          permissionSet,
		ScheduleService:      scheduleSvc,
		MedicalRecordService: medicalRecordSvc,
		ReviewService:        reviewSvc,
		AnalyticsService:     analyticsSvc,
		EnableSwagger:        config.GetENV("SWAGGER_ENABLED", "false") == "true",
	})

	// 5. Jalankan server + graceful shutdown.
	port := config.GetENV("APP_PORT", "3000")
	logger.Info("server berjalan", slog.String("port", port))

	go func() {
		if err := app.Listen(":" + port); err != nil {
			logger.Error("server berhenti", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	logger.Info("sinyal berhenti diterima, menutup server...")
	_ = app.Shutdown()
}
