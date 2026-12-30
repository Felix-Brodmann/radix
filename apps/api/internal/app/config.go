package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

const DefaultListen = "127.0.0.1:0"

type Config struct {
	DataDir   string
	Listen    string
	NoBrowser bool
	Debug     bool
}

func ParseConfig(args []string, output io.Writer) (Config, error) {
	flags := flag.NewFlagSet("radix", flag.ContinueOnError)
	flags.SetOutput(output)
	config := Config{}
	flags.StringVar(&config.DataDir, "data-dir", os.Getenv("RADIX_DATA_DIR"), "Privates Anwendungsdatenverzeichnis")
	listen := os.Getenv("RADIX_LISTEN")
	if listen == "" {
		listen = DefaultListen
	}
	flags.StringVar(&config.Listen, "listen", listen, "IPv4-Loopback-Adresse und Port (0 = automatisch)")
	flags.BoolVar(&config.NoBrowser, "no-browser", false, "Einmal-Link zur manuellen Nutzung auf stdout ausgeben")
	flags.BoolVar(&config.Debug, "debug", false, "HTTP-Diagnosen anzeigen")
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	if flags.NArg() != 0 {
		return Config{}, errors.New("unerwartete Argumente. Hilfe mit --help")
	}
	if err := validateListen(config.Listen); err != nil {
		return Config{}, err
	}
	if config.DataDir == "" {
		path, err := defaultDataDir()
		if err != nil {
			return Config{}, fmt.Errorf("Standard-Datenverzeichnis bestimmen: %w", err)
		}
		config.DataDir = path
	}
	return config, nil
}

func validateListen(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host != "127.0.0.1" {
		return errors.New("Adresse muss 127.0.0.1:<Port> sein")
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || port != strconv.FormatUint(number, 10) {
		return errors.New("Port muss eine Dezimalzahl von 0 bis 65535 sein")
	}
	if number == 80 {
		return errors.New("HTTP-Standardport 80 ist wegen der exakten Host-Prüfung nicht verfügbar")
	}
	return nil
}

func defaultDataDir() (string, error) {
	switch runtime.GOOS {
	case "linux":
		if data := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(data) {
			return filepath.Join(data, "radix"), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share", "radix"), nil
	case "windows":
		localAppData, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(localAppData, "Radix"), nil
	default:
		userConfig, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(userConfig, "Radix"), nil
	}
}
