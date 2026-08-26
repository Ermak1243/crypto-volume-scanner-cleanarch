package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"cvs/api/server/middleware"
	"cvs/api/server/route"
	"cvs/internal/config"
	"cvs/internal/database/postgres"
	"cvs/internal/exchange"
	"cvs/internal/exchange/binance"
	"cvs/internal/exchange/bybit"
	"cvs/internal/orderbook"
	"cvs/internal/repository"
	"cvs/internal/service"
	"cvs/pkg/logger"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v2"
)

// Run initializes and starts the application.
func Run() error {
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pg, err := postgres.New(cfg.PG)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer pg.Close()

	db := pg.SQLX()

	userSettingsRepo := repository.NewUserSettings(db)
	userRepo := repository.NewUser(db)
	exchangeRepo := repository.NewExchange(db)
	pairRepo := repository.NewPair(db)

	userSettings := service.NewUserSettings(userSettingsRepo, cfg.ContextTimeout)
	user := service.NewUser(userRepo, cfg.ContextTimeout)
	pair := service.NewPair(pairRepo, cfg.ContextTimeout)
	exchangeSvc := service.NewExchange(exchangeRepo, cfg.ContextTimeout)
	httpRequest := service.NewHTTPRequest(cfg.ContextTimeout)
	foundVolume := service.NewFoundVolume()

	if err := user.LoadUserIDs(ctx); err != nil {
		return fmt.Errorf("load user ids: %w", err)
	}

	appLogger := logger.New(logger.Config{
		Level:    cfg.Logger.Level,
		Encoding: cfg.Logger.Encoding,
		IsDev:    cfg.Logger.Development,
	})

	allExchanges := exchange.NewAllExchanges()
	configProvider := exchange.NewCompositeConfigs(binance.New(), bybit.New())

	newOrderbook := exchange.OrderbookFactory(func() exchange.OrderbookService {
		return orderbook.NewOrderbook()
	})

	exchange.InitAllExchanges(
		user,
		userSettings,
		exchangeSvc,
		pair,
		httpRequest,
		foundVolume,
		allExchanges,
		configProvider,
		newOrderbook,
		appLogger,
	)

	app := fiber.New(fiber.Config{
		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,
		Immutable:   true,
	})
	middleware.Setup(app, cfg.CORSAllowedOrigins)

	route.Setup(
		app,
		user,
		userSettings,
		service.NewPaseto(cfg.PasetoKey, cfg.AccessTokenLifetime, cfg.RefreshTokenLifetime),
		foundVolume,
		allExchanges,
		appLogger,
	)

	// Start exchange workers in separate goroutines
	var exchangeWG sync.WaitGroup
	exchanges := allExchanges.All()
	exchangeWG.Add(len(exchanges))
	for _, ex := range exchanges {
		go func(e exchange.Exchange) {
			defer exchangeWG.Done()
			e.Run(ctx)
		}(ex)
	}

	// Start fiber in a goroutine
	errCh := make(chan error, 1)
	go func() {
		if err := app.Listen(":" + cfg.ServerPort); err != nil {
			errCh <- err
		}
	}()

	// Wait for signal or server error
	select {
	case <-ctx.Done():
		appLogger.Info("Shutdown signal received")
	case err := <-errCh:
		appLogger.Error("Server error: ", err)
		stop()
	}

	// 1. Stop HTTP server
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		appLogger.Error("Fiber shutdown error: ", err)
	}

	// 2. Wait for background exchange workers to finish
	exchangeWG.Wait()

	return nil
}
