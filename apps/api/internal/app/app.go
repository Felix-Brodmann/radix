package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"net"
	"net/http"
	"syscall"
	"time"

	"radix.local/api/internal/auth"
	"radix.local/api/internal/database"
	"radix.local/api/internal/httpapi"
	"radix.local/api/internal/media"
)

const shutdownTimeout = 5 * time.Second

// Run owns the data-directory lock and the listener for the lifetime of the app.
// ready receives a local launcher after the server has acquired its actual port.
func Run(ctx context.Context, config Config, version string, assets fs.FS, logger *slog.Logger,
	ready func(context.Context, func() string),
) error {
	if err := validateListen(config.Listen); err != nil {
		return err
	}
	directory, err := openDataDir(config.DataDir)
	if err != nil {
		return fmt.Errorf("Datenverzeichnis vorbereiten: %w", err)
	}
	defer directory.Close()

	instance, err := acquireInstance(directory)
	if err != nil {
		return err
	}
	defer instance.Close()

	store, err := database.Open(ctx, directory)
	if err != nil {
		return fmt.Errorf("Datenbank initialisieren: %w", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			logger.Error("SQLite-Verbindungen konnten nicht geordnet geschlossen werden")
		}
	}()

	actorID, err := store.LocalActor(ctx)
	if err != nil {
		return fmt.Errorf("Lokalen Akteur initialisieren: %w", err)
	}

	if config.StorageBackend == "" {
		config.StorageBackend = StorageBackendLocal
	}
	blobs, err := openBlobStore(ctx, directory, store, config, logger)
	if err != nil {
		return err
	}
	defer func() {
		if err := blobs.Close(); err != nil {
			logger.Error("Medienspeicher konnte nicht geordnet geschlossen werden")
		}
	}()

	spool, err := media.OpenSpool(directory, media.DefaultMaxConcurrentUploads, media.DefaultMaxSpoolBytes)
	if err != nil {
		return fmt.Errorf("Upload-Zwischenspeicher initialisieren: %w", err)
	}
	defer func() {
		if err := spool.Close(); err != nil {
			logger.Error("Upload-Zwischenspeicher konnte nicht geordnet geschlossen werden")
		}
	}()

	mediaSvc := media.NewService(store, blobs, spool, logger)
	if err := mediaSvc.StartupRecover(ctx); err != nil {
		logger.Warn("Startup-Wiederherstellung des Dateijournals abgeschlossen mit Hinweisen")
	}
	workerCtx, stopWorker := context.WithCancel(context.Background())
	mediaSvc.StartWorker(workerCtx)
	defer func() {
		stopWorker()
		mediaSvc.Stop()
		mediaSvc.WaitWorker()
	}()

	listener, err := new(net.ListenConfig).Listen(ctx, "tcp4", config.Listen)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			return fmt.Errorf("Port %s ist belegt. Wähle mit --listen 127.0.0.1:0 einen freien Port", config.Listen)
		}
		return fmt.Errorf("Loopback-Server starten: %w", err)
	}
	defer listener.Close()

	address := listener.Addr().String()
	session := auth.NewLocalSession(actorID, time.Now)
	server := &http.Server{
		Handler:           httpapi.LocalHandler(address, session, assets, logger, store, mediaSvc),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      45 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
		// Handler diagnostics are sanitized in the central HTTP middleware.
		ErrorLog: log.New(io.Discard, "", 0),
	}
	logger.Info("Radix gestartet", "version", version, "modus", "lokal",
		"adresse", "http://"+address, "frontend_eingebettet", assets != nil,
		"sqlite_schema", database.SchemaVersion, "storage_backend", config.StorageBackend)

	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()

	launcherCtx, stopLauncher := context.WithCancel(ctx)
	defer stopLauncher()
	go ready(launcherCtx, func() string {
		return "http://" + address + "/auth/local?token=" + session.IssueLaunch()
	})

	var serveErr error
	select {
	case <-ctx.Done():
	case serveErr = <-stopped:
	}
	stopLauncher()
	logger.Info("Radix wird beendet")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("HTTP-Server konnte nicht geordnet beendet werden: %w", err)
	}
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return fmt.Errorf("HTTP-Server: %w", serveErr)
	}
	logger.Info("Radix beendet")
	return nil
}
