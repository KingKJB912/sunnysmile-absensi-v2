// Package config membaca environment variable (dan .env lokal bila ada).
package config

import (
	"bufio"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	_ "time/tzdata" // zona waktu WIB tetap tersedia di Windows & container minimal
)

type Config struct {
	Port            string
	DatabaseURL     string
	DeviceKey       string
	DeviceKeyLegacy string // secret firmware lama (X-Device-Secret), opsional
	SessionTTL      time.Duration
	Loc             *time.Location
}

func Load() Config {
	loadDotEnv(".env")

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		slog.Warn("zona Asia/Jakarta tidak tersedia, memakai UTC", "err", err)
		loc = time.UTC
	}

	ttlHours, _ := strconv.Atoi(getenv("SESSION_TTL_HOURS", "8"))
	if ttlHours <= 0 {
		ttlHours = 8
	}

	deviceKey := getenv("DEVICE_KEY", "")
	if deviceKey == "" {
		deviceKey = "dev-device-key"
		slog.Warn("DEVICE_KEY belum diset, memakai nilai dev")
	}

	return Config{
		Port:            getenv("PORT", "8080"),
		DatabaseURL:     getenv("DATABASE_URL", ""),
		DeviceKey:       deviceKey,
		DeviceKeyLegacy: getenv("DEVICE_KEY_LEGACY", ""),
		SessionTTL:      time.Duration(ttlHours) * time.Hour,
		Loc:             loc,
	}
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// loadDotEnv hanya mengisi variabel yang belum ada di environment proses.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, exists := os.LookupEnv(k); !exists {
			os.Setenv(k, v)
		}
	}
}
