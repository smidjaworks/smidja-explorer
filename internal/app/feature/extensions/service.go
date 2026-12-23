package extensions

import (
	"cmp"
	"context"
	"encoding/json"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/conform"

	c "reflib/internal/contracts"
)

// ExtensionService is Settings › Extensions as the UI calls it (boards
// 189 to 201).
type ExtensionService struct {
	x *Extensions
}

var (
	_ api.ExtensionAPI           = (*ExtensionService)(nil)
	_ api.ExtensionCommandAPI    = (*ExtensionService)(nil)
	_ api.ExtensionBackgroundAPI = (*ExtensionService)(nil)
	_ api.ExtensionPreviewAPI    = (*ExtensionService)(nil)
	_ api.ExtensionPlaceAPI      = (*ExtensionService)(nil)
	_ api.ExtensionFoundAPI      = (*ExtensionService)(nil)
	_ api.ExtensionCanvasAPI     = (*ExtensionService)(nil)
)

// NewExtensionService is the service over the extensions.
func NewExtensionService(x *Extensions) *ExtensionService { return &ExtensionService{x: x} }

// List is the switch for all and every extension, by ID.
func (s *ExtensionService) List(ctx context.Context) (api.ExtensionList, error) {
	rev := s.x.revs.Last()
	all, err := s.x.AllOn(ctx)
	if err != nil {
		return api.ExtensionList{}, storeError(err)
	}
	rows, err := s.x.store.Extensions(ctx)
	if err != nil {
		return api.ExtensionList{}, storeError(err)
	}
	least, err := s.x.MinLevel(ctx)
	if err != nil {
		return api.ExtensionList{}, err
	}
	on := s.x.backgroundOn(ctx)
	return api.ExtensionList{
		Rev: rev, On: all, Extensions: conv.Map(rows, func(e c.Extension) api.Extension { return s.x.marketView(ctx, e, s.x.view(e, on)) }),
		Notice:   s.x.Notice(),
		Profile:  conv.Map(extensions.Permissions(), profileRow),
		MinLevel: least,
	}, nil
}

// offered is each default by the word the UI reads.
var offered = map[extensions.Default]string{
	extensions.Always: "always", extensions.Ticked: "ticked", extensions.Unticked: "unticked", extensions.Warned: "warned",
}

// profileRow is a row of the profile's table as the UI reads it. One only a
// later app gives is offered unticked, whatever its default: a tick grants
// nothing yet (extensions.NewGrant).
func profileRow(p extensions.Permission) api.ExtensionPermission {
	if p.Later {
		p.Default = extensions.Unticked
	}
	return api.ExtensionPermission{Name: p.Name, Group: string(p.Group), Offered: offered[p.Default]}
}

// SetMinLevel sets the least level to install.
func (s *ExtensionService) SetMinLevel(ctx context.Context, level string) error {
	return s.x.SetMinLevel(ctx, level)
}

// AddFolder adds the extension in the folder at path.
func (s *ExtensionService) AddFolder(ctx context.Context, path string) (api.Extension, error) {
	return s.viewOf(ctx)(s.x.AddFolder(ctx, path))
}

// AddFile adds the .smidja-extension at path.
func (s *ExtensionService) AddFile(ctx context.Context, path string) (api.Extension, error) {
	return s.viewOf(ctx)(s.x.AddPackage(ctx, path))
}

// AddAddress adds the tool at address.
func (s *ExtensionService) AddAddress(ctx context.Context, address string) (api.Extension, error) {
	return s.viewOf(ctx)(s.x.AddAddress(ctx, address))
}

// Reach makes the handshake now and gives the extension as it then is; a
// handshake that did not match is the error.
func (s *ExtensionService) Reach(ctx context.Context, id string) (api.Extension, error) {
	if err := s.x.Reach(ctx, id); err != nil {
		return api.Extension{}, err
	}
	return s.viewOf(ctx)(s.x.store.Extension(ctx, id))
}

// Test runs the conformance checks against the tool.
func (s *ExtensionService) Test(ctx context.Context, id string) ([]api.ExtensionCheck, error) {
	results, err := s.x.Test(ctx, id)
	if err != nil {
		return nil, err
	}
	return conv.Map(results, func(r conform.Result) api.ExtensionCheck {
		return api.ExtensionCheck{
			Check: string(r.Check), Hook: r.Hook, Status: string(r.Status), Kind: string(r.Kind), Code: string(r.Code), Detail: r.Detail,
		}
	}), nil
}

// Switch switches one extension on or off.
func (s *ExtensionService) Switch(ctx context.Context, id string, on bool) error {
	return s.x.Switch(ctx, id, on)
}

// SwitchAll is the switch for all extensions.
func (s *ExtensionService) SwitchAll(on bool) error {
	return s.x.SwitchAll(context.Background(), on)
}

// Grant grants the permissions ticked among those agreed to, from the page.
func (s *ExtensionService) Grant(id string, permissions []string) error {
	return s.x.Grant(context.Background(), id, permissions)
}

// Agree is the review's: grants the permissions ticked and agrees to the
// manifest and the command as they are now.
func (s *ExtensionService) Agree(ctx context.Context, id string, permissions []string, agreeing string) error {
	return s.x.Agree(ctx, id, permissions, agreeing)
}

// Scope sets the library folders the extension may see; none is all.
func (s *ExtensionService) Scope(id string, folders []int64) error {
	return s.x.SetScope(context.Background(), id, conv.Typed[c.DirID](folders))
}

// Remove removes the extension, and with dropResults what it found.
func (s *ExtensionService) Remove(ctx context.Context, id string, dropResults bool) error {
	return s.x.Remove(ctx, id, dropResults)
}

// Calls are the extension's latest calls, newest first.
func (s *ExtensionService) Calls(id string) ([]api.ExtensionCall, error) {
	return conv.Map(s.x.Calls(id), callView), nil
}

// ReviewNow is the extension as it is now, its manifest and the command
// it would start with, for Agree to agree to.
func (s *ExtensionService) ReviewNow(ctx context.Context, id string) (api.ExtensionNow, error) {
	return s.x.ReviewNow(ctx, id)
}

// Commands are the extensions' commands the owner may run now.
func (s *ExtensionService) Commands() ([]api.ExtensionCommandEntry, error) {
	return s.x.Commands(context.Background())
}

// RunCommand starts a command's run and gives its ID; the run outlives
// ctx (RunCommand).
func (s *ExtensionService) RunCommand(ctx context.Context, req api.ExtensionCommandRun) (string, error) {
	return s.x.RunCommand(ctx, req)
}

// CancelCommand stops the run of an extension's command.
func (s *ExtensionService) CancelCommand(extension, command string) error {
	return s.x.CancelCommand(extension, command)
}

// SetBackground switches the extension's background line of source.find
// on or off (step 3.4).
func (s *ExtensionService) SetBackground(ctx context.Context, id string, on bool) error {
	return s.x.SetBackground(ctx, id, on)
}

// AskAgain asks the extension where the file came from again (board 196's
// Found by chip): how many claims were kept.
func (s *ExtensionService) AskAgain(ctx context.Context, id string, file int64) (int, error) {
	return s.x.AskAgain(ctx, id, c.FileID(file))
}

// ForgetFound drops what the extension found for the file.
func (s *ExtensionService) ForgetFound(ctx context.Context, id string, file int64) error {
	return s.x.ForgetFound(ctx, id, c.FileID(file))
}

// DismissNotice keeps the extensions on after the notice of a crash.
func (s *ExtensionService) DismissNotice() error {
	s.x.DismissNotice()
	return nil
}

// viewOf gives the extension e as the UI gets it, or err.
func (s *ExtensionService) viewOf(ctx context.Context) func(e c.Extension, err error) (api.Extension, error) {
	return func(e c.Extension, err error) (api.Extension, error) {
		if err != nil {
			return api.Extension{}, err
		}
		return s.x.View(ctx, e), nil
	}
}

// View is the extension e as Settings shows it: its row, and what this run
// knows of it; the manifest its tool served last when there is one, so a
// hook point, command or place gone is gone.
func (x *Extensions) View(ctx context.Context, e c.Extension) api.Extension {
	return x.marketView(ctx, e, x.view(e, x.backgroundOn(ctx)))
}

// marketView is out with what the marketplace says of e: the name of the
// source it came from, its level and whether it is below the least, and
// what a source revoked of it, if anything.
func (x *Extensions) marketView(ctx context.Context, e c.Extension, out api.Extension) api.Extension {
	out.Level = levelOf(e)
	least, err := x.MinLevel(ctx)
	if err != nil {
		logger.Error("read the least level to install", "err", err)
	}
	out.BelowLevel = below(out.Level, least)
	out.SourceName = x.sourceName(ctx, e.Source)
	m, ok, err := x.revokedBy(ctx, e)
	if err != nil {
		logger.Error("read what the sources revoked", "err", err)
	}
	if ok {
		out.Revoked, out.RevokedKey = m.Reason, m.Key != ""
		out.RevokedBy = cmp.Or(x.sourceName(ctx, m.Source), m.Source)
		if !e.On {
			out.Off = api.ExtensionOffRevoked
		}
	}
	return out
}

// view is e as View shows it, bg the extensions whose background line is
// on.
func (x *Extensions) view(e c.Extension, bg []string) api.Extension {
	var h held
	x.with(e.ID, func(held *held) { h = *held })
	return x.viewAs(e, servedOr(h.served, e), h, bg)
}

// viewAs is e as view shows it by the manifest m and what is held, h.
func (x *Extensions) viewAs(e c.Extension, m extensions.Manifest, h held, bg []string) api.Extension {
	out := api.Extension{
		ID: e.ID, Name: texts(m.Name), About: texts(m.About), Version: e.Version, Form: string(e.Form),
		Path: e.Path, Address: e.Address, Icon: iconName(m.Icon), IconSrc: iconSrc(e, m), Homepage: m.Homepage,
		On: e.On, Off: offReason(e.On, h), Reach: h.reach, Failure: h.failure, FailureCode: h.code,
		Needs: conv.Map(h.needs, func(n extensions.Need) api.ExtensionNeed { return api.ExtensionNeed{What: n.What, How: n.How} }),
		Asked: conv.NotNil(m.Permissions), Granted: conv.NotNil(grantOf(e.Granted)), AsksMore: conv.NotNil(h.asksMore),
		Scope: conv.Plain(ScopeOf(e.Scope).Folders), Hooks: conv.NotNil(m.Hooks), Events: conv.NotNil(m.Events),
		Commands: conv.Map(m.Commands, command), Places: conv.Map(m.Places, place), DeclaresHosts: conv.NotNil(m.DeclaresHosts),
		DeclaresSourceHosts: m.DeclaresSourceHosts, Tags: declaredTags(m.Tags), Publisher: publisherOf(m.Publisher),
		Key: e.CallKey, Signer: e.Signer, Source: e.Source, AddedMs: base.Ms(e.Added), SeenMs: base.Ms(e.Seen), LastCall: x.lastCall(e.ID),
		Warnings: conv.NotNil(h.warnings),
		Run:      x.runOfView(e, h), Background: backgroundView(e, m, bg), Formats: drawsOf(m),
	}
	out.Previous, out.Waiting = x.versionsOf(e, h)
	return out
}

// runOfView is how the app starts e's tool, the zero value for a tool the
// owner runs.
func (x *Extensions) runOfView(e c.Extension, h held) api.ExtensionRun {
	run, ok := runOf(e)
	if !ok {
		return api.ExtensionRun{}
	}
	return x.runView(e, run, h)
}

// offReason is why an extension is off; "" while it is on.
func offReason(on bool, h held) string {
	switch {
	case on:
		return ""
	case h.changed:
		return api.ExtensionOffChanged
	case h.failedOff:
		return api.ExtensionOffFailures
	}
	return api.ExtensionOffByOwner
}

func command(cmd extensions.Command) api.ExtensionCommand {
	return api.ExtensionCommand{ID: cmd.ID, Scope: cmd.Scope, Label: texts(cmd.Label), Max: cmd.Max, Hook: cmd.Hook}
}

func place(p extensions.Place) api.ExtensionPlace {
	return api.ExtensionPlace{ID: p.ID, In: p.In, Title: texts(p.Title), Kinds: conv.NotNil(p.Kinds)}
}

// texts are a resolved text's words by language; never nil.
func texts(l extensions.Localised) map[string]string {
	out := map[string]string{}
	for lang, s := range l.Text {
		out[lang] = s
	}
	return out
}

// iconName is the system's icon an extension names, or its own icon's
// fallback; "" for none.
func iconName(i *extensions.Icon) string {
	if i == nil {
		return ""
	}
	if i.Name != "" {
		return i.Name
	}
	return i.Fallback
}

// grantOf reads a stored grant; one that does not parse grants nothing.
func grantOf(raw json.RawMessage) extensions.Grant {
	var g extensions.Grant
	_ = json.Unmarshal(raw, &g)
	return g
}

// declaredTags are the tags m may make, each with its kind ("general" when
// it names none).
func declaredTags(tags []extensions.DeclaredTag) []api.ExtensionTag {
	return conv.Map(tags, func(t extensions.DeclaredTag) api.ExtensionTag {
		kind := t.Kind
		if kind == "" {
			kind = "general"
		}
		return api.ExtensionTag{Name: t.Name, Kind: kind}
	})
}

// publisherOf is m's publisher, the zero value for none.
func publisherOf(p *extensions.Publisher) api.ExtensionPublisher {
	if p == nil {
		return api.ExtensionPublisher{}
	}
	return api.ExtensionPublisher{ID: p.ID, Name: p.Name}
}

// Dialog is the dialog a run's last reply opened (step 4.6).
func (s *ExtensionService) Dialog(dialog string) (api.ExtensionDialog, error) {
	return s.x.Dialog(dialog)
}

// ShowPlace asks the tool for a place's view (step 4.7): a part of the
// viewer, a tool tab, the extension's settings.
func (s *ExtensionService) ShowPlace(ctx context.Context, ask api.ExtensionShowPlace) (api.ExtensionShown, error) {
	return s.x.ShowPlace(ctx, ask)
}

// Act sends a press of a dialog's or a place's view to its tool and gives
// how it changes; the reply's writes are made first.
func (s *ExtensionService) Act(ctx context.Context, act api.ExtensionAct) (api.ExtensionActReply, error) {
	return s.x.Act(ctx, act)
}

// ChooseIn opens the chooser of a folder or file field of a view Go keeps
// (board 205): the field's folder, with its first page.
func (s *ExtensionService) ChooseIn(ctx context.Context, ask api.ExtensionChooseIn) (api.ExtensionChooserPage, error) {
	return s.x.ChooseIn(ctx, ask)
}

// ChooserList is a page of a chooser's rows: a folder's, or those found
// by name below it.
func (s *ExtensionService) ChooserList(ctx context.Context, ask api.ExtensionChooserList) (api.ExtensionChooserPage, error) {
	return s.x.ChooserList(ctx, ask)
}

// CloseDialog forgets the dialog, or the place shown; an action waiting is
// dropped.
func (s *ExtensionService) CloseDialog(dialog string) error {
	s.x.CloseDialog(dialog)
	return nil
}

// Bridge runs one of the bridge's operations for a canvas component of a
// place's view (stage 6), checked against the grant and logged.
func (s *ExtensionService) Bridge(ctx context.Context, call api.ExtensionBridge) (api.ExtensionBridgeReply, error) {
	return s.x.Bridge(ctx, call)
}

// CanvasCall asks the extension's own tool for a canvas component
// (canvas.call) and hands its reply back.
func (s *ExtensionService) CanvasCall(ctx context.Context, call api.ExtensionCanvasCall) (api.ExtensionBridgeReply, error) {
	return s.x.CanvasCall(ctx, call)
}

// CanvasOpens says whether a canvas component of a place's view may open
// the file in the viewer.
func (s *ExtensionService) CanvasOpens(ctx context.Context, shown string, ref int64) (bool, error) {
	return s.x.CanvasOpens(ctx, shown, ref)
}

// CanvasGrew is told that a canvas component of a place's view asked for
// more height than its place gives; logged once for the view.
func (s *ExtensionService) CanvasGrew(ctx context.Context, shown string, height int) error {
	return s.x.CanvasGrew(ctx, shown, height)
}
