package main

import (
    "context"
    "fmt"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-migrate/migrate/v4"
    _ "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
    "github.com/jmoiron/sqlx"
    _ "github.com/lib/pq"
    "go.uber.org/zap"

    "subscriptions/internal/config"
    "subscriptions/internal/handler"
    "subscriptions/internal/middleware"
    "subscriptions/internal/repository"
    "subscriptions/internal/service"

    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
    _ "subscriptions/docs" // сгенерированные swagger docs
)

// @title           Subscription Aggregator API
// @version         1.0
// @description     REST API для управления онлайн-подписками пользователей.
// @host            localhost:8080
// @BasePath        /api/v1
func main() {
    // Загрузка конфигурации
    cfg, err := config.Load()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
        os.Exit(1)
    }

    // Инициализация логгера
    logger, err := zap.NewProduction()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Failed to create logger: %v\n", err)
        os.Exit(1)
    }
    defer logger.Sync()

    // Выполнение миграций
    runMigrations(cfg.DSN(), logger)

    // Подключение к БД
    db, err := sqlx.Open("postgres", cfg.DSN())
    if err != nil {
        logger.Fatal("Failed to connect to database", zap.Error(err))
    }
    defer db.Close()
    db.SetMaxOpenConns(20)

    // Инициализация слоев
    repo := repository.NewPostgresRepo(db)
    svc := service.NewSubscriptionService(repo)
    hand := handler.NewSubscriptionHandler(svc, logger)

    // Настройка роутера
    router := gin.New()
    router.Use(middleware.GinZapLogger(logger), gin.Recovery())

    // Swagger endpoint
    router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    api := router.Group("/api/v1")
    {
        api.POST("/subscriptions", hand.Create)
        api.GET("/subscriptions", hand.List)
        api.GET("/subscriptions/cost", hand.GetCost)
        api.GET("/subscriptions/:id", hand.GetByID)
        api.PUT("/subscriptions/:id", hand.Update)
        api.DELETE("/subscriptions/:id", hand.Delete)
    }

    // HTTP сервер
    srv := &http.Server{
        Addr:    ":" + cfg.ServerPort,
        Handler: router,
    }

    // Graceful shutdown
    go func() {
        logger.Info("Server starting", zap.String("port", cfg.ServerPort))
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Fatal("server listen error", zap.Error(err))
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    logger.Info("Shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        logger.Fatal("Server forced to shutdown", zap.Error(err))
    }

    logger.Info("Server exited")
}

func runMigrations(dsn string, logger *zap.Logger) {
    // Используем driver "postgres" для migrate
    m, err := migrate.New("file://internal/migration/migrations", dsn)
    if err != nil {
        logger.Fatal("Migration init failed", zap.Error(err))
    }
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        logger.Fatal("Migration up failed", zap.Error(err))
    }
    logger.Info("Migrations applied successfully")
}