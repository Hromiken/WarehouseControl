package app

import (
	"WarehouseControl/config"
	"WarehouseControl/internal/handler"
	"WarehouseControl/internal/handler/router"
	"WarehouseControl/internal/service"
	"WarehouseControl/internal/storage/postgres"
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/wb-go/wbf/zlog"
)

func Run() {
	cfg, err := config.NewAppConfig()
	if err != nil {
		panic(err)
	}

	zlog.Init()
	err = zlog.SetLevel(cfg.Logger.LogLevel)
	if err != nil {
		panic(err)
	}
	zlog.Logger.Info().Msg("Logger initialized")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	p, err := postgres.NewPostgresStorage(cfg.Database)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("Failed to connect to database")
		panic(err)
	}
	zlog.Logger.Info().Msg("Postgres initialized")

	itemStorage := postgres.NewItemStorage(p)
	historyStorage := postgres.NewItemHistoryStorage(p)
	userStorage := postgres.NewUserStorage(p)

	itemService := service.NewItemService(itemStorage)
	historyService := service.NewHistoryService(historyStorage)
	authService := service.NewAuthService(userStorage, cfg.JWT.Secret, cfg.JWT.TTL)
	userService := service.NewUserService(userStorage)

	h := handler.NewHandler(itemService, historyService, authService, userService)
	rou := router.New(h, cfg.JWT.Secret)
	server := &http.Server{
		Addr:    cfg.Server.Addr,
		Handler: rou,
	}

	go func() {
		zlog.Logger.Info().Msg("server started on " + cfg.Server.Addr)
		err = server.ListenAndServe()
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			zlog.Logger.Fatal().Err(err).Msg("server failed")
		}
	}()

	<-ctx.Done()
	zlog.Logger.Info().Msg("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = server.Shutdown(shutdownCtx)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("graceful shutdown failed")
	}

	zlog.Logger.Info().Msg("server stopped gracefully")
}
