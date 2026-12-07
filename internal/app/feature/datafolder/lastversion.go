package datafolder

import (
	"context"

	"reflib/internal/app/setting"

	c "reflib/internal/contracts"
)

// keyLastVersion is the setting that holds the version of the app that last
// opened the library (ADR 0046 §6): another version at start is an update,
// and library.db is checked before it opens.
const keyLastVersion = "app.lastVersion"

// LastVersion is the version that last opened the library; empty when none
// was recorded.
func LastVersion(ctx context.Context, store c.SettingsStore) (string, error) {
	return setting.Read[string](ctx, store, keyLastVersion)
}

// RecordVersion records version as the one that opened the library, when
// another one is recorded.
func RecordVersion(ctx context.Context, store c.SettingsStore, version string) error {
	last, err := LastVersion(ctx, store)
	if err != nil || last == version {
		return err
	}
	return setting.Write(ctx, store, keyLastVersion, version)
}
