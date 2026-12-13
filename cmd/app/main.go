package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/pre-deploy/sync-service/internal/config"
	"github.com/pre-deploy/sync-service/internal/domain"
	"github.com/pre-deploy/sync-service/internal/storage/postgres"

	"github.com/pre-deploy/sync-service/internal/transport"
	httptransport "github.com/pre-deploy/sync-service/internal/transport/http"
	httphandlers "github.com/pre-deploy/sync-service/internal/transport/http/handlers"
)

func main() {
	exitCode := 0
	defer func() {
		// Выполнится в самом конце, после всех остальных defer!
		if exitCode != 0 {
			os.Exit(exitCode)
		}
	}()

	// Настраиваем опции: включаем уровень Debug и вывод файла/строки вызова
	logopts := &slog.HandlerOptions{
		Level:     slog.LevelWarn,
		AddSource: false,
	}
	// Создаем JSON-логгер, пишущий в stdout
	handler := slog.NewJSONHandler(os.Stdout, logopts)
	logger := slog.New(handler)
	// Делаем этот логгер глобальным для всего приложения (опционально)
	slog.SetDefault(logger)

	dbctx, dbcancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer dbcancel()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to parse config", "error", err)
		exitCode = 1
		return
	}

	// Инициализируем хранилище (работаем только с интерфейсом domain.Storage)
	var pgStore domain.Storage
	pgStore, err = postgres.New(dbctx, cfg.DB)
	if err != nil {
		slog.Error("Unable to connect DB", "error", err)
		exitCode = 1
		return
	}
	defer pgStore.Close()

	httpctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	userService := domain.NewUserService(pgStore)
	userHandler := httphandlers.NewUserHandler(userService)
	router := httptransport.NewRouter(logger, userHandler)
	httpServer := httptransport.NewServer(cfg.HTTP, router, logger)

	// Сюда же можно добавить консьюмер Kafka/RabbitMQ, если он реализует Run(ctx)
	runners := []transport.Runner{
		httpServer,
		// kafkaConsumer,
	}

	// 4. Параллельный запуск всех компонентов микросервиса
	g, gCtx := errgroup.WithContext(httpctx)
	for _, r := range runners {
		runner := r // фиксация переменной цикла (для версий Go < 1.22)
		g.Go(func() error {
			return runner.Run(gCtx)
		})
	}

	// 5. Ожидание завершения всех компонентов или критической ошибки
	if err := g.Wait(); err != nil {
		slog.Warn("application stopped with error", slog.Any("error", err))
		exitCode = 1
		return
	}

	slog.Info("application exited cleanly")
}
