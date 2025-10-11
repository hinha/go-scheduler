package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/hibiken/asynq"
	"github.com/hinha/go-scheduler/internal/delivery/http"
	"github.com/hinha/go-scheduler/internal/delivery/scheduler"
	"github.com/hinha/go-scheduler/internal/delivery/worker"
	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/hinha/go-scheduler/internal/repository/postgres"
	"github.com/hinha/go-scheduler/internal/repository/redis"
	"github.com/hinha/go-scheduler/internal/usecase"
	"github.com/hinha/go-scheduler/pkg/config"
	pkglogger "github.com/hinha/go-scheduler/pkg/logger"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"go.uber.org/zap"

	_ "github.com/hinha/go-scheduler/docs" // This line is necessary to load generated docs
)

// @title Go Scheduler API
// @version 1.0
// @description A flexible HTTP-based task scheduler with cron support, retry policies, and multi-tenancy
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url https://github.com/hinha/go-scheduler
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @BasePath /
// @schemes http https
func main() {
	// Load configuration using Viper
	cfg := config.LoadConfigWithDefaults("configs/app.yaml")

	// Initialize logger
	logger, err := pkglogger.NewLogger(cfg.Server.Mode, cfg.Server.Logging.Encoding, cfg.Server.Logging.Level)
	if err != nil {
		panic(err)
	}

	// Initialize database
	db, err := postgres.NewDB(&postgres.DBConfig{
		DSN:    cfg.Postgres.DSN, // Use DSN from the config
		Schema: cfg.Postgres.Schema,
		Debug:  cfg.Postgres.Debug,
	}, logger.LogDB())
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Get underlying SQL database to close it later
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to get underlying database:", err)
	}
	defer sqlDB.Close()

	// Initialize repositories
	scheduleRepo := postgres.NewPostgresScheduleRepository(db)
	executionRepo := postgres.NewPostgresExecutionRepository(db)

	// Initialize Asynq client and server
	redisClient := asynq.NewClient(asynq.RedisClientOpt{Addr: cfg.Redis.Addr, DB: cfg.Redis.DB, Password: cfg.Redis.Password})
	defer redisClient.Close()

	// Initialize Asynq Scheduler
	asynqScheduler := asynq.NewScheduler(
		asynq.RedisClientOpt{Addr: cfg.Redis.Addr, DB: cfg.Redis.DB, Password: cfg.Redis.Password},
		&asynq.SchedulerOpts{
			Logger: logger.LogQueue(),
		},
	)

	// Parse queue weights from configuration
	queueMap := parseQueueConfig(cfg.Workers.Queues) // TODO
	// TODO create project id base google cloud, make tenant is project id
	//

	asynqServer := asynq.NewServer(
		asynq.RedisClientOpt{Addr: cfg.Redis.Addr, DB: cfg.Redis.DB, Password: cfg.Redis.Password},
		asynq.Config{
			Concurrency: cfg.Workers.Concurrency,
			Queues:      queueMap,
			Logger:      logger.LogQueue(),
		},
	)

	// Initialize scheduler port with both scheduler and client
	schedulerPort := redis.NewAsynqSchedulerPort(asynqScheduler, redisClient)

	// Initialize clock
	clock := &domain.StandardClock{}

	// Initialize usecases
	createScheduleUsecase := usecase.NewCreateScheduleUsecase(scheduleRepo, clock)
	updateScheduleUsecase := usecase.NewUpdateScheduleUsecase(scheduleRepo, clock)
	pauseScheduleUsecase := usecase.NewPauseScheduleUsecase(scheduleRepo, clock)
	resumeScheduleUsecase := usecase.NewResumeScheduleUsecase(scheduleRepo, clock)
	runNowUsecase := usecase.NewRunNowScheduleUsecase(scheduleRepo, executionRepo, schedulerPort, clock)
	listSchedulesUsecase := usecase.NewListSchedulesUsecase(scheduleRepo)
	listExecutionsUsecase := usecase.NewListExecutionsUsecase(executionRepo)

	// Initialize scheduler manager
	schedulerManager := scheduler.NewSchedulerManager(scheduleRepo, executionRepo, schedulerPort, clock, logger.LogScheduler())

	// Initialize HTTP handlers
	scheduleHandler := http.NewScheduleHandler(
		createScheduleUsecase,
		updateScheduleUsecase,
		pauseScheduleUsecase,
		resumeScheduleUsecase,
		runNowUsecase,
		listSchedulesUsecase,
	)
	executionHandler := http.NewExecutionHandler(listExecutionsUsecase)

	// Initialize worker
	httpTaskHandler := worker.NewHTTPTaskHandler(executionRepo, logger.LogExecuteTask())

	// Create a mux to register task handlers
	mux := asynq.NewServeMux()
	mux.Use(pkglogger.AsynqMiddleware(logger.LogExecuteTask()))
	mux.HandleFunc("http:execute", httpTaskHandler.HandleHTTPTask)

	// Start the scheduler manager
	if err := schedulerManager.Start(); err != nil {
		logger.Fatal("Failed to start scheduler manager", zap.Error(err))
	}

	// Start Asynq scheduler in a goroutine
	go func() {
		logger.Info("Starting Asynq scheduler")
		if err := asynqScheduler.Run(); err != nil {
			logger.Fatal("Asynq scheduler failed", zap.Error(err))
		}
	}()

	// Start Asynq server in a goroutine
	go func() {
		logger.Info("Starting Asynq server")
		if err := asynqServer.Run(mux); err != nil {
			logger.Fatal("Asynq server failed", zap.Error(err))
		}
	}()

	// Setup Echo server
	e := echo.New()
	e.Use(pkglogger.EchoMiddleware(logger.LogHTTP(), cfg.Security.LogEncryptionKey, cfg.Security.EnableLogEncrypt))
	e.Use(middleware.Recover())
	// Serve static files
	e.Static("/", "web")

	// Setup routes
	setupRoutes(e, scheduleHandler, executionHandler)

	// Start HTTP server in a goroutine
	go func() {
		logger.Info("Starting HTTP server", zap.String("addr", cfg.Server.HTTPAddr))
		if err := e.Start(cfg.Server.HTTPAddr); err != nil {
			logger.Error("HTTP server failed", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down...")

	// Create a deadline for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop scheduler manager
	schedulerManager.Stop()

	// Stop Asynq scheduler
	asynqScheduler.Shutdown()

	// Stop Asynq server
	asynqServer.Stop()
	asynqServer.Shutdown()

	// Stop HTTP server
	if err := e.Shutdown(ctx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
		e.Logger.Fatal(err)
	}
}

func setupRoutes(e *echo.Echo, scheduleHandler *http.ScheduleHandler, executionHandler *http.ExecutionHandler) {
	// Swagger documentation endpoint
	e.File("/swagger/doc.json", "docs/swagger.json")
	e.File("/swagger/doc.yaml", "docs/swagger.yaml")
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// API v1 routes
	v1 := e.Group("/v1")

	// Schedule routes
	schedules := v1.Group("/schedules")
	schedules.POST("", scheduleHandler.CreateSchedule)
	schedules.PUT("/:id", scheduleHandler.UpdateSchedule)
	schedules.POST("/:id:pause", scheduleHandler.PauseSchedule)
	schedules.POST("/:id:resume", scheduleHandler.ResumeSchedule)
	schedules.POST("/:id:runNow", scheduleHandler.RunNowSchedule)
	schedules.GET("", scheduleHandler.ListSchedules)

	// Execution routes
	executions := v1.Group("/schedules/:schedule_id/executions")
	executions.GET("", executionHandler.ListExecutions)
}

// parseQueueConfig parses queue configuration strings and returns a map of queue name to weight
func parseQueueConfig(queues []string) map[string]int {
	queueMap := make(map[string]int)

	for _, queueStr := range queues {
		// Handle format: "queuename:weight" or "queuename=weight"
		// For this example, we'll handle both colon and equals separators
		var queueName, weightStr string

		if colonIdx := strings.Index(queueStr, ":"); colonIdx != -1 {
			queueName = queueStr[:colonIdx]
			weightStr = queueStr[colonIdx+1:]
		} else if equalsIdx := strings.Index(queueStr, "="); equalsIdx != -1 {
			queueName = queueStr[:equalsIdx]
			weightStr = queueStr[equalsIdx+1:]
		} else {
			// If no separator, assume it's a default queue with default weight
			queueMap["default"] = 10
			continue
		}

		// Find the weight number after the separator
		// For format like "acme:default=10", we might need to handle this differently
		if equalIdx := strings.Index(weightStr, "="); equalIdx != -1 {
			// Handle format like "acme:default=10"
			queueName = queueStr[:strings.Index(queueStr, "=")] // Extract queue name
			weightStr = weightStr[equalIdx+1:]                  // Get the weight after the equals
		}

		// For now, we'll set a default weight of 10 for all queues
		// In a real implementation, you would parse the weight string to int
		// and handle any parsing errors
		if queueName != "" {
			queueMap[queueName] = 10
		}
	}

	if len(queueMap) == 0 {
		queueMap["default"] = 10
	}

	return queueMap
}
