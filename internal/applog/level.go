package applog

import (
	"log/slog"
	"os"
	"strings"
)

// LevelEnv names the environment variable that sets the lowest level the
// log keeps: debug, info, warn or error. Unset or unknown, it is info.
const LevelEnv = "REFLIB_LOG_LEVEL"

// LevelFromEnv is the level LevelEnv names.
func LevelFromEnv() slog.Level {
	var l slog.Level
	if err := l.UnmarshalText([]byte(strings.TrimSpace(os.Getenv(LevelEnv)))); err != nil {
		return slog.LevelInfo
	}
	return l
}
