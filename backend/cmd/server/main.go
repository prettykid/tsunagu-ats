package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/config"
	"github.com/prettykid/tsunagu-ats/backend/internal/demo"
	"github.com/prettykid/tsunagu-ats/backend/internal/httpapi"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	st, err := store.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer st.Close()

	// 初回起動時だけサンプルデータを登録する。既存のデータは上書きしない。
	if cfg.DemoMode {
		found, err := st.HasData(ctx, httpapi.TenantID)
		if err != nil {
			return err
		}
		if !found {
			if err := st.Reset(ctx, httpapi.TenantID, demo.Sample()); err != nil {
				return err
			}
		}
	}

	provider := ai.New(cfg.GeminiKey, cfg.GeminiModel)
	e := httpapi.New(st, provider, cfg.DemoMode)
	srv := &http.Server{Addr: cfg.ListenAddr, Handler: e, ReadHeaderTimeout: 5 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("server started", "addr", cfg.ListenAddr, "demo", cfg.DemoMode, "ai", provider.Model())

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(sctx)
	}
}
