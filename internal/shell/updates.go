package shell

import (
	"context"
	"os"
	"path/filepath"

	"reflib/internal/app"
	"reflib/internal/app/feature/updates"
	"reflib/internal/contracts"
	"reflib/internal/models/fetch"
	"reflib/internal/update"
)

// useUpdates gives the core the app's updates (ADR 0058, board 120): the
// GitHub Releases address and the key the build names, or off when it
// names none; the installer's place beside the app says whether this copy
// is installed or portable.
func (sh *shell) useUpdates(plat contracts.SystemInfo, core *app.Core) {
	quit := func(agreed func()) {
		core.Leave(func() {
			agreed()
			sh.quit()
		})
	}
	cfg := updates.UpdatesConfig{Version: version, Quit: quit, Emit: sh.emit, Portable: true}
	if exe, err := os.Executable(); err == nil {
		cfg.Portable = !updates.InstalledCopy(filepath.Dir(exe))
	}
	if address, key, ok := update.Built(); ok {
		client := update.Named(fetch.ExternalClient(plat))
		cfg.Source = &update.GitHub{Client: client, Address: address}
		cfg.Key, cfg.Address, cfg.Client = key, address, client
	}
	if err := core.UseUpdates(context.Background(), cfg); err != nil {
		logger.Error("read the settings of the updates", "err", err)
	}
}

// installIfAsked starts the update's installer once the app has stopped,
// when Restart and install was agreed or Install at quit chosen: apart
// from this process, which it waits for (ADR 0058).
func (sh *shell) installIfAsked() {
	program, args, ok := sh.core.Updates.AtEnd()
	if !ok {
		return
	}
	if err := sh.core.Plat.StartApart(program, args...); err != nil {
		logger.Error("start the installer", "err", err)
	}
}
