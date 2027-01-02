package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"radix.local/api/internal/app"
	"radix.local/api/internal/webassets"
)

var version = "4.1-dev"

func main() {
	os.Exit(run())
}

func run() int {
	config, err := app.ParseConfig(os.Args[1:], os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	level := slog.LevelInfo
	if config.Debug {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err = app.Run(ctx, config, version, webassets.Frontend(), logger, func(ctx context.Context, issueURL func() string) {
		launch(ctx, config.NoBrowser, issueURL, openBrowser, logger)
	})
	if err != nil {
		logger.Error("Radix beendet mit Fehler", "fehler", err)
		return 1
	}
	return 0
}

func launch(ctx context.Context, manual bool, issueURL func() string,
	open func(context.Context, string) error, logger *slog.Logger,
) {
	if ctx.Err() != nil {
		return
	}
	output, _ := os.Stdout.Stat()
	terminal := output != nil && output.Mode()&os.ModeCharDevice != 0
	showLink := func() bool {
		_, err := fmt.Fprintln(os.Stdout, issueURL())
		if err != nil {
			logger.Warn("Einmal-Link konnte nicht ausgegeben werden")
		}
		return err == nil
	}

	if manual {
		if !showLink() {
			return
		}
	} else {
		browserCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		err := open(browserCtx, issueURL())
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			// Opener errors can contain the command line, including the link.
			if !terminal {
				logger.Warn("Standardbrowser konnte nicht geöffnet werden. Starte Radix mit --no-browser in einem privaten Terminal.")
				return
			}
			logger.Warn("Standardbrowser konnte nicht geöffnet werden. Öffne den Einmal-Link im Terminal.")
			if !showLink() {
				return
			}
		}
	}
	if terminal {
		fmt.Fprintln(os.Stderr, "Enter erzeugt einen neuen Einmal-Link. Strg+C beendet Radix.")
	}
	// In manual mode stdin can also come from a private parent process.
	if !manual && !terminal {
		return
	}
	lines := bufio.NewScanner(os.Stdin)
	for lines.Scan() {
		if ctx.Err() != nil {
			return
		}
		if strings.TrimSpace(lines.Text()) == "" && !showLink() {
			return
		}
	}
}
