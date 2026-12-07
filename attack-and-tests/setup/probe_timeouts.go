package setup

import (
	"os"
	"strings"
	"time"
)

// Для proxy-probe в attack-and-tests; в CI можно укоротить через env (см. scripts/ci-backend-integration.sh).
var (
	proxyProbeTimeout        = durationFromEnv("OKTOPUS_PROBE_TIMEOUT", 5*time.Second)
	connectResponseTimeout   = durationFromEnv("OKTOPUS_PROBE_CONNECT_TIMEOUT", 4*time.Second)
	proxyTLSProbeTimeout     = durationFromEnv("OKTOPUS_PROBE_TLS_TIMEOUT", 2*time.Second)
)

func durationFromEnv(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}