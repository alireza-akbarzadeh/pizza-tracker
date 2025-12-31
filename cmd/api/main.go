package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint" // Beautiful colored slog handler
	"github.com/mattn/go-isatty"
)

func main() {
	w := os.Stdout
	logger := slog.New(tint.NewHandler(w, &tint.Options{
		Level:      slog.LevelDebug,
		TimeFormat: time.Kitchen,
		NoColor:    !isatty.IsTerminal(w.Fd()),
	}))
	slog.SetDefault(logger)

	// 2. Load Config
	cfg := loadConfig()

	// 3. Initialize App
	router, cleanup, err := SetupApp(*cfg)

	if err != nil {
		slog.Error("💥 Critical Startup Failure", "err", err)
		os.Exit(1)
	}
	router.Use(LoggerMiddleware())

	defer cleanup()

	// 4. Start Server
	slog.Info("🍕 Pizza Tracker starting", "url", "http://localhost:"+cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		slog.Error("❌ Server crashed", "err", err)
	}
}
