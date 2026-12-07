// Package setting is the typed read and write of one stored setting: a
// value is kept as JSON under its key in a contracts.SettingsStore, and a
// key never written, or a value that no longer parses, reads as the
// fallback and never as an error. It imports nothing of internal/app
// (ADR 0069 §3).
package setting

import (
	"context"
	"encoding/json"

	c "reflib/internal/contracts"
)

// Read returns one stored setting. A key never written, or a value that
// does not parse, gives the zero value: for a switch, off.
func Read[T any](ctx context.Context, store c.SettingsStore, key string) (T, error) {
	var zero T
	return ReadOr(ctx, store, key, zero)
}

// ReadOr returns one stored setting, or fallback for a key never written
// or a value that does not parse.
func ReadOr[T any](ctx context.Context, store c.SettingsStore, key string, fallback T) (T, error) {
	text, ok, err := store.Setting(ctx, key)
	if err != nil || !ok {
		return fallback, err
	}
	return parsedOr(text, fallback), nil
}

// parsedOr reads a stored value; text that is not one gives fallback.
func parsedOr[T any](text string, fallback T) T {
	var v T
	if json.Unmarshal([]byte(text), &v) != nil {
		return fallback
	}
	return v
}

// ReadOffered returns a stored setting the settings offer, and fallback
// for one never stored or no longer offered.
func ReadOffered[T any](ctx context.Context, store c.SettingsStore, key string, offered func(T) bool, fallback T) (T, error) {
	v, err := Read[T](ctx, store, key)
	if err != nil || !offered(v) {
		return fallback, err
	}
	return v, nil
}

// Write stores one setting as JSON under its key.
func Write[T any](ctx context.Context, store c.SettingsStore, key string, v T) error {
	text, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return store.PutSetting(ctx, key, string(text))
}

// VersionIs says whether the setting at key holds version: what a job
// stores to know whether its work was done with this version.
func VersionIs(ctx context.Context, store c.SettingsStore, key, version string) (bool, error) {
	stored, err := Read[string](ctx, store, key)
	return err == nil && stored == version, err
}

// Names is a stored list of the UI's names, such as the sidebar's folded
// headings; none when nothing is stored.
func Names(ctx context.Context, store c.SettingsStore, key string) ([]string, error) {
	names, err := ReadOr(ctx, store, key, []string{})
	if names == nil {
		names = []string{}
	}
	return names, err
}
