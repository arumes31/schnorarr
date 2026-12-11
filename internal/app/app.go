package app

import (
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"schnorarr/internal/monitor/config"
	"schnorarr/internal/monitor/database"
	"schnorarr/internal/monitor/handlers"
	"schnorarr/internal/monitor/health"
	"schnorarr/internal/monitor/notification"
	"schnorarr/internal/monitor/scheduler"
	"schnorarr/internal/monitor/tailer"
	ws "schnorarr/internal/monitor/websocket"
	"schnorarr/internal/storage"
	syncpkg "schnorarr/internal/sync"
	"schnorarr/internal/ui"
	"sync"
)

type App struct {
	Config      *config.Config
	HealthState *health.State
	WSHub       *ws.Hub
	Notifier    *notification.Service
	SyncEngines []*syncpkg.Engine
	BWManager   *syncpkg.BandwidthManager
	Storage     *storage.Receiver
	engineMu    sync.RWMutex
}

func New() (*App, error) {
	cfg := config.Load()
	if err := database.Init(); err != nil {
		return nil, fmt.Errorf("db init failed: %w", err)
	}
	initialBps := int64(0)
	if cfg.BwlimitMbps != nil {
		if bps, err := config.MbpsToBps(*cfg.BwlimitMbps); err == nil {
			initialBps = bps
		} else {
			log.Printf("Ignoring persisted bwlimit_mbps: %v", err)
		}
	}
	app := &App{
		Config: cfg, HealthState: health.New(), WSHub: ws.New(),
		Notifier:  notification.New(cfg.DiscordWebhook, cfg.TelegramToken, cfg.TelegramChatID),
		BWManager: syncpkg.NewBandwidthManager(initialBps),
		Storage:   storage.ReceiverFromEnv(),
	}

	// Load persisted settings
	override := database.GetSetting("sender_override", "false")
	app.HealthState.SetSenderOverride(override == "true")

	// Setup structured logging
	wsWriter := ws.NewLogWriter(app.WSHub)
	multiWriter := io.MultiWriter(os.Stdout, wsWriter)
	logger := slog.New(slog.NewJSONHandler(multiWriter, nil))
	slog.SetDefault(logger)
	log.SetOutput(multiWriter) // Keep standard log output redirected for legacy calls
	return app, nil
}

func (a *App) Start(port string) error {
	database.StartTrafficManager()
	a.startLogTailer()
	go a.startHousekeeping()
	if os.Getenv("MODE") == "sender" {
		go a.startSenderServices()
		sched := scheduler.New(a.Config, a.BWManager)
		go sched.Start()
	} else {
		go func() {
			if err := a.Storage.CheckKnown(context.Background()); err != nil {
				log.Printf("Receiver storage is waiting for shared token files: %v", err)
			}
		}()
	}

	h := handlers.New(a.Config, a.HealthState, a.WSHub, database.DB, a.Notifier, a.GetSyncEngines, a.BWManager)
	mux := http.NewServeMux()
	mux.HandleFunc("/", h.Index)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(ui.StaticFS))))
	mux.HandleFunc("/health", h.Health)
	// On-demand only: never called by the periodic liveness check.
	mux.Handle("/api/storage-ready", a.Storage)
	mux.HandleFunc("/history", h.History)
	mux.HandleFunc("/history/export", h.ExportHistory)
	mux.HandleFunc("/sync", h.ManualSync)
	mux.HandleFunc("/pause", h.GlobalPause)
	mux.HandleFunc("/resume", h.GlobalResume)
	mux.HandleFunc("/ws", h.WebSocket)
	mux.HandleFunc("/test-notify", h.TestNotify)
	mux.HandleFunc("/settings/scheduler", h.SetScheduler)
	mux.HandleFunc("/settings/notifications", h.SetNotifications)
	mux.HandleFunc("/settings/sync-mode", h.UpdateSyncMode)
	mux.HandleFunc("/settings/auto-approve", h.UpdateAutoApprove)
	mux.HandleFunc("/settings/sender-override", h.UpdateSenderOverride)
	mux.HandleFunc("/api/settings/bwlimit", h.UpdateBwlimit)

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			h.Login(w, r)
		} else {
			h.LoginPage(w, r)
		}
	})
	mux.HandleFunc("/logout", h.Logout)

	// Engine API
	// Sender <-> receiver calls require the shared engine API key.
	if syncpkg.EngineAPIKey() == "" {
		log.Printf("WARNING: neither ENGINE_API_KEY nor RSYNC_PASSWORD is set; the engine API (/api/manifest, /api/stat, /api/delete) will reject all requests")
	}
	mux.HandleFunc("/api/manifest", engineAuth(a.ManifestHandler))
	mux.HandleFunc("/api/delete", engineAuth(a.DeleteHandler))
	mux.HandleFunc("/api/stat", engineAuth(a.StatHandler))
	mux.HandleFunc("/api/engines/bulk", h.BulkAction)
	mux.HandleFunc("/api/engine/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/preview") {
			h.EnginePreview(w, r)
		} else if strings.HasSuffix(r.URL.Path, "/alias") {
			h.EngineAlias(w, r)
		} else if strings.HasSuffix(r.URL.Path, "/shared-token") {
			h.EngineSharedToken(w, r)
		} else {
			h.EngineAction(w, r)
		}
	})

	log.Printf("Monitor starting on port %s", port)
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handlers.SecurityHeaders(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second, // no WriteTimeout: manifest scans and previews can run long
		IdleTimeout:       120 * time.Second,
	}
	return srv.ListenAndServe()
}

// engineAuth rejects engine API requests without the shared engine API key
// and blocks an IP after repeated wrong keys.
func engineAuth(next http.HandlerFunc) http.HandlerFunc {
	next = handlers.LimitFailures(syncpkg.ValidEngineAPIKey, next)
	return func(w http.ResponseWriter, r *http.Request) {
		if syncpkg.EngineAPIKey() == "" {
			http.Error(w, "engine API key is not configured (set ENGINE_API_KEY or RSYNC_PASSWORD)", http.StatusServiceUnavailable)
			return
		}
		next(w, r)
	}
}

func (a *App) startLogTailer() {
	logTailer := tailer.New(func(ts, act, p string, sz int64) {
		_ = database.LogEvent(ts, act, p, sz, "Legacy")
		item := database.HistoryItem{Time: ts, Action: act, Path: p, Size: database.FormatBytes(sz)}
		a.WSHub.Broadcast("history", item)
		a.WSHub.Broadcast("stats", database.GetTrafficStats())
		a.WSHub.Broadcast("daily", database.GetDailyTraffic(7))
		a.HealthState.ReportSuccess(a.Notifier.Send)
	}, func(msg string) { a.HealthState.ReportError(msg, a.Notifier.Send) })
	go logTailer.Start()
}

func (a *App) startHousekeeping() {
	if err := database.PruneHistory(30); err != nil {
		log.Printf("Housekeeping error: %v", err)
	}
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		_ = database.PruneHistory(30)
	}
}

func (a *App) GetSyncEngines() []*syncpkg.Engine {
	a.engineMu.RLock()
	defer a.engineMu.RUnlock()
	return a.SyncEngines
}
