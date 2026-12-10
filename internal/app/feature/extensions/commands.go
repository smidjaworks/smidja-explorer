package extensions

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The extensions' commands (step 3.1; smidja-extensions,
// profiles/explorer.md §5.2): what the menus, the key help and the palette
// list, and the checks before a run.

// byFilesCommand says whether a command of m is called through the hook
// point files.command; Find source online is source.find (sourcefind.go).
func byFilesCommand(m extensions.Manifest, cmd extensions.Command) bool {
	return (cmd.Hook == "" || cmd.Hook == extensions.HookFilesCommand) && slices.Contains(m.Hooks, extensions.HookFilesCommand)
}

// Commands are the commands the owner may run now: of the extensions on,
// granted ui.command, while the switch for all is on; by the extensions'
// names, then in their manifests' order.
func (x *Extensions) Commands(ctx context.Context) ([]api.ExtensionCommandEntry, error) {
	out := []api.ExtensionCommandEntry{}
	all, err := x.AllOn(ctx)
	if err != nil || !all {
		return out, storeErrorOrNil(err)
	}
	rows, err := x.store.Extensions(ctx)
	if err != nil {
		return nil, storeError(err)
	}
	for _, e := range rows {
		if e.On && extensions.Allowed(grantOf(e.Granted), extensions.PermCommand) {
			out = append(out, x.entriesOf(e)...)
		}
	}
	slices.SortStableFunc(out, func(a, b api.ExtensionCommandEntry) int {
		return cmp.Compare(strings.ToLower(a.ExtensionName["en"]), strings.ToLower(b.ExtensionName["en"]))
	})
	return out, nil
}

// storeErrorOrNil is storeError of err, or nil.
func storeErrorOrNil(err error) error {
	if err == nil {
		return nil
	}
	return storeError(err)
}

// entriesOf are e's commands the menus list (listed): those called
// through files.command and those of source.find, hookOf telling which.
func (x *Extensions) entriesOf(e c.Extension) []api.ExtensionCommandEntry {
	m := x.manifestOf(e)
	var out []api.ExtensionCommandEntry
	for _, cmd := range m.Commands {
		if !listed(m, cmd) {
			continue
		}
		out = append(out, api.ExtensionCommandEntry{
			Extension: e.ID, ExtensionName: texts(m.Name), Icon: iconName(m.Icon), ID: cmd.ID, Scope: cmd.Scope,
			Label: texts(cmd.Label), Max: extensions.MaxOf(cmd), Asks: len(cmd.Ask) > 0,
			Running: x.runs.running(runKey(e.ID, cmd.ID)), Hook: hookOf(cmd),
		})
	}
	return out
}

// runKey names a command of an extension: one run of it at a time, and its
// line of the Queue.
func runKey(id, command string) string { return id + "/" + command }

// commandOf is the extension id and its command when the owner may run it
// now: the switch for all on, it on, ui.command granted, the command
// served through files.command and not asking first.
func (x *Extensions) commandOf(ctx context.Context, id, command string) (c.Extension, extensions.Manifest, extensions.Command, error) {
	e, err := x.runnable(ctx, id)
	if err != nil {
		return c.Extension{}, extensions.Manifest{}, extensions.Command{}, err
	}
	m := x.manifestOf(e)
	i := slices.IndexFunc(m.Commands, func(cmd extensions.Command) bool { return cmd.ID == command && listed(m, cmd) })
	if i < 0 {
		return c.Extension{}, extensions.Manifest{}, extensions.Command{}, errCommandUnknown(id, command)
	}
	if len(m.Commands[i].Ask) > 0 {
		return c.Extension{}, extensions.Manifest{}, extensions.Command{}, errNeedsNewer(id, command)
	}
	return e, m, m.Commands[i], nil
}

// runnable is the extension id when its commands may run: callable, and
// ui.command granted. Each call of a run checks callable again (ready), so
// a switch turned off stops the run's next call.
func (x *Extensions) runnable(ctx context.Context, id string) (c.Extension, error) {
	e, err := x.callable(ctx, id)
	if err != nil {
		return c.Extension{}, err
	}
	if !extensions.Allowed(grantOf(e.Granted), extensions.PermCommand) {
		return c.Extension{}, errDenied(id, extensions.PermCommand)
	}
	return e, nil
}

// itoa is n in decimal.
func itoa(n int) string { return strconv.Itoa(n) }
