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
	"strings"
	"time"

	"radix.local/api/internal/storage"
)

const (
	DefaultListen       = "127.0.0.1:0"
	StorageBackendLocal = "local"
	StorageBackendS3    = "s3"
)

type Config struct {
	DataDir        string
	Listen         string
	NoBrowser      bool
	Debug          bool
	StorageBackend string
	S3             storage.S3Config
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

	backend := strings.ToLower(strings.TrimSpace(os.Getenv("RADIX_STORAGE_BACKEND")))
	if backend == "" {
		backend = StorageBackendLocal
	}
	flags.StringVar(&config.StorageBackend, "storage-backend", backend, "Speicher-Backend: local (Standard) oder s3")
	flags.StringVar(&config.S3.Endpoint, "s3-endpoint", os.Getenv("RADIX_S3_ENDPOINT"), "Benutzerdefinierter S3-Endpunkt")
	region := os.Getenv("RADIX_S3_REGION")
	if region == "" {
		region = storage.DefaultS3Region
	}
	flags.StringVar(&config.S3.Region, "s3-region", region, "S3-Region")
	flags.StringVar(&config.S3.Bucket, "s3-bucket", os.Getenv("RADIX_S3_BUCKET"), "Privater S3-Bucket")
	flags.StringVar(&config.S3.Prefix, "s3-prefix", os.Getenv("RADIX_S3_PREFIX"), "Optionaler Objektschlüssel-Präfix im Bucket")
	pathStyleRaw := os.Getenv("RADIX_S3_PATH_STYLE")
	flags.StringVar(&pathStyleRaw, "s3-path-style", pathStyleRaw, "S3-Path-Style erzwingen (true/false; leer = automatisch)")
	insecureDefault, err := parseOptionalBool(os.Getenv("RADIX_S3_ALLOW_INSECURE_HTTP"))
	if err != nil {
		return Config{}, errors.New("RADIX_S3_ALLOW_INSECURE_HTTP muss true oder false sein")
	}
	flags.BoolVar(&config.S3.AllowInsecureHTTP, "s3-allow-insecure-http", insecureDefault, "Nur für lokale/isolierte Entwicklung: http://-S3-Endpunkt zulassen")
	condDefault := os.Getenv("RADIX_S3_CONDITIONAL_WRITES")
	if condDefault == "" {
		condDefault = storage.ConditionalWritesAuto
	}
	flags.StringVar(&config.S3.ConditionalWrites, "s3-conditional-writes", condDefault, "Bedingte S3-Schreibvorgänge: auto, strict (If-None-Match) oder head_guard (experimentell, nicht produktiv freigegeben)")

	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	if flags.NArg() != 0 {
		return Config{}, errors.New("unerwartete Argumente. Hilfe mit --help")
	}
	if err := validateListen(config.Listen); err != nil {
		return Config{}, err
	}
	config.StorageBackend = strings.ToLower(strings.TrimSpace(config.StorageBackend))
	switch config.StorageBackend {
	case StorageBackendLocal:
	case StorageBackendS3:
		if strings.TrimSpace(pathStyleRaw) != "" {
			ps, err := strconv.ParseBool(strings.TrimSpace(pathStyleRaw))
			if err != nil {
				return Config{}, errors.New("s3-path-style muss true oder false sein")
			}
			config.S3.PathStyle = &ps
		}
		if err := loadS3Credentials(&config.S3); err != nil {
			return Config{}, err
		}
		if err := loadS3Timeouts(&config.S3); err != nil {
			return Config{}, err
		}
		norm, err := config.S3.Normalized()
		if err != nil {
			return Config{}, fmt.Errorf("S3-Konfiguration ungültig: %w", err)
		}
		config.S3 = norm
	default:
		return Config{}, errors.New("storage-backend muss local oder s3 sein")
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

func parseOptionalBool(raw string) (bool, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false, nil
	}
	return strconv.ParseBool(trimmed)
}

// loadS3Credentials reads S3 credentials strictly from environment variables or secret files
// (never CLI flags, so secrets are not exposed in process listings).
func loadS3Credentials(cfg *storage.S3Config) error {
	accessKey, err := readEnvOrFile("RADIX_S3_ACCESS_KEY_ID", "RADIX_S3_ACCESS_KEY_ID_FILE")
	if err != nil {
		return err
	}
	secretKey, err := readEnvOrFile("RADIX_S3_SECRET_ACCESS_KEY", "RADIX_S3_SECRET_ACCESS_KEY_FILE")
	if err != nil {
		return err
	}
	sessionToken, err := readEnvOrFile("RADIX_S3_SESSION_TOKEN", "RADIX_S3_SESSION_TOKEN_FILE")
	if err != nil {
		return err
	}
	cfg.AccessKeyID = accessKey
	cfg.SecretAccessKey = secretKey
	cfg.SessionToken = sessionToken
	return nil
}

func readEnvOrFile(envName, fileEnvName string) (string, error) {
	if path := strings.TrimSpace(os.Getenv(fileEnvName)); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("Secret-Datei für %s konnte nicht gelesen werden", envName)
		}
		return strings.TrimSpace(string(data)), nil
	}
	return strings.TrimSpace(os.Getenv(envName)), nil
}

func loadS3Timeouts(cfg *storage.S3Config) error {
	if raw := strings.TrimSpace(os.Getenv("RADIX_S3_REQUEST_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return errors.New("RADIX_S3_REQUEST_TIMEOUT ist keine gültige positive Dauer")
		}
		cfg.RequestTimeout = d
	}
	if raw := strings.TrimSpace(os.Getenv("RADIX_S3_TRANSFER_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return errors.New("RADIX_S3_TRANSFER_TIMEOUT ist keine gültige positive Dauer")
		}
		cfg.TransferTimeout = d
	}
	return nil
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
