package app

import (
	"context"
	"encoding/json"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/app/feature/undo"
	"reflib/internal/subtitles"

	c "reflib/internal/contracts"
)

// The settings Change stores, part by part: each part is read and written by
// its one row here, so a setting that is shown is saved too. The settings
// with a save of their own are not here (settings.go).

// settingsPart is one part of the settings: fields that are read and
// stored together.
type settingsPart struct {
	fields []string // their names in api.Settings' JSON
	out    func(ctx context.Context, k *Core, s *api.Settings) error
	// check refuses what the settings do not offer, before anything of the
	// change is stored; nil refuses nothing.
	check func(next api.Settings) error
	in    func(ctx context.Context, k *Core, next api.Settings) error
}

// touched says whether a change carries one of the part's fields.
func (p settingsPart) touched(change map[string]any) bool {
	return slices.ContainsFunc(p.fields, func(f string) bool { _, ok := change[f]; return ok })
}

// plain is a setting that is only kept: no part of the app is told of it.
type plain[T any] struct {
	key   string                 // where it is stored, and its name in api.Settings' JSON
	start T                      // until the owner changes it
	of    func(*api.Settings) *T // its field
	sound func(T) T              // a value the settings offer; nil keeps every value
}

// made is the value made sound.
func (p plain[T]) made(v T) T {
	if p.sound == nil {
		return v
	}
	return p.sound(v)
}

// read is the stored value, or start.
func (p plain[T]) read(ctx context.Context, store c.SettingsStore) (T, error) {
	v, err := readSettingOr(ctx, store, p.key, p.start)
	return p.made(v), err
}

func (p plain[T]) part() settingsPart {
	return settingsPart{
		fields: []string{p.key},
		out: func(ctx context.Context, k *Core, s *api.Settings) (err error) {
			*p.of(s), err = p.read(ctx, k.Lib)
			return err
		},
		in: func(ctx context.Context, k *Core, next api.Settings) error {
			return k.Put(ctx, p.key, p.made(*p.of(&next)))
		},
	}
}

// The plain settings the app itself reads too.
var fetchDropped = plain[bool]{key: keyFetchDropped, start: true, of: func(s *api.Settings) *bool { return &s.FetchDropped }}

// plainParts are the plain settings.
func plainParts() []settingsPart {
	return []settingsPart{
		plain[bool]{key: keyAllowDelete, of: func(s *api.Settings) *bool { return &s.AllowDelete }}.part(),
		plain[string]{key: keyTheme, start: themes[0], of: func(s *api.Settings) *string { return &s.Theme }, sound: themeOf}.part(),
		plain[bool]{key: keyDateGroups, start: true, of: func(s *api.Settings) *bool { return &s.DateGroups }}.part(),
		plain[bool]{key: keyPlayAnims, start: true, of: func(s *api.Settings) *bool { return &s.PlayAnimations }}.part(),
		plain[bool]{key: keyPlayVideos, start: true, of: func(s *api.Settings) *bool { return &s.PlayVideos }}.part(),
		plain[int]{key: keyVideoVolume, start: fullVolume, of: func(s *api.Settings) *int { return &s.VideoVolume }, sound: volumeOf}.part(),
		plain[string]{key: keySubtitleLang, of: func(s *api.Settings) *string { return &s.SubtitleLanguage }, sound: subtitles.LanguageOf}.part(),
		plain[bool]{key: keySubtitlesOff, of: func(s *api.Settings) *bool { return &s.SubtitlesOff }}.part(),
		plain[bool]{key: keySuggestedSeq, of: func(s *api.Settings) *bool { return &s.SuggestedSequences }}.part(),
		plain[string]{key: keySidebarFill, start: api.FillTop, of: func(s *api.Settings) *string { return &s.SidebarTagsFill }, sound: fillOf}.part(),
		fetchDropped.part(),
	}
}

// settingsParts are all the parts, in the order they are stored.
func settingsParts() []settingsPart {
	return slices.Concat(thumbParts(), shownParts(), workParts(), plainParts(), []settingsPart{
		{
			fields: []string{"fileLog"},
			out: func(ctx context.Context, k *Core, s *api.Settings) error {
				level, err := undo.FileLogReads(ctx, k.Lib)
				s.FileLog = string(level)
				return err
			},
			in: func(ctx context.Context, k *Core, next api.Settings) error { return k.PutFileLog(ctx, next.FileLog) },
		},
		{
			fields: []string{"closeAction"},
			out:    func(ctx context.Context, k *Core, s *api.Settings) error { return k.ClosingOut(ctx, s) },
			in: func(ctx context.Context, k *Core, next api.Settings) error {
				return k.PutCloseAction(ctx, next.CloseAction)
			},
		},
		{
			fields: []string{keyTagDisplay},
			out: func(ctx context.Context, k *Core, s *api.Settings) (err error) {
				s.TagDisplay, err = storedTagDisplay(ctx, k.Lib)
				return err
			},
			check: func(next api.Settings) error { _, err := tagDisplayIn(next.TagDisplay); return err },
			in: func(ctx context.Context, k *Core, next api.Settings) error {
				return k.putTagDisplay(ctx, next.TagDisplay)
			},
		},
		{
			fields: []string{keyDefaultOrder},
			out: func(ctx context.Context, k *Core, s *api.Settings) error {
				order, err := readOffered(ctx, k.Lib, keyDefaultOrder, isOrder, browse.OrderOut(c.DefaultOrder))
				s.DefaultOrder = browse.OrderOut(browse.OrderIn(order))
				return err
			},
			in: func(ctx context.Context, k *Core, next api.Settings) error {
				return k.Put(ctx, keyDefaultOrder, browse.OrderOut(browse.OrderIn(next.DefaultOrder)))
			},
		},
	})
}

// thumbParts are the thumbnails' settings and how often they are cleaned up.
func thumbParts() []settingsPart {
	return []settingsPart{
		{
			fields: []string{"thumbSize", "thumbQuality"},
			out:    func(_ context.Context, k *Core, s *api.Settings) error { k.ThumbSettingsOut(s); return nil },
			in:     func(ctx context.Context, k *Core, next api.Settings) error { return k.PutThumbSettings(ctx, next) },
		},
		{
			fields: []string{"thumbCleanup"},
			out: func(ctx context.Context, k *Core, s *api.Settings) (err error) {
				s.ThumbCleanup, err = thumbwork.StoredCleanupEvery(ctx, k.Lib)
				return err
			},
			check: func(next api.Settings) error { _, err := thumbwork.CleanupEveryIn(next.ThumbCleanup); return err },
			in: func(ctx context.Context, k *Core, next api.Settings) error {
				return k.PutCleanupEvery(ctx, next.ThumbCleanup)
			},
		},
	}
}

// shownParts are what the lists show and how, which the app follows.
func shownParts() []settingsPart {
	return []settingsPart{
		{
			fields: []string{keyShowHidden},
			out: func(ctx context.Context, k *Core, s *api.Settings) (err error) {
				s.ShowHidden, err = readSetting[bool](ctx, k.Lib, keyShowHidden)
				return err
			},
			in: func(ctx context.Context, k *Core, next api.Settings) error {
				return k.putShowHidden(ctx, next.ShowHidden)
			},
		},
		{
			fields: []string{keyShowAppFiles},
			out: func(ctx context.Context, k *Core, s *api.Settings) (err error) {
				s.ShowAppFiles, err = readSetting[bool](ctx, k.Lib, keyShowAppFiles)
				return err
			},
			in: func(ctx context.Context, k *Core, next api.Settings) error {
				return k.putShowAppFiles(ctx, next.ShowAppFiles)
			},
		},
		{
			fields: []string{keyShowNsfw},
			out: func(ctx context.Context, k *Core, s *api.Settings) (err error) {
				s.ShowNsfw, err = storedShowNsfw(ctx, k.Lib)
				return err
			},
			in: func(ctx context.Context, k *Core, next api.Settings) error { return k.putShowNsfw(ctx, next.ShowNsfw) },
		},
		{
			fields: []string{keyFoldSeq},
			out: func(ctx context.Context, k *Core, s *api.Settings) (err error) {
				s.FoldSequences, err = readSetting[bool](ctx, k.Lib, keyFoldSeq)
				return err
			},
			in: func(ctx context.Context, k *Core, next api.Settings) error {
				return k.putFoldSequences(ctx, next.FoldSequences)
			},
		},
		{
			fields: []string{keyFoldGroups, "groupSubtitles", "groupSidecars", "groupRaws"},
			out:    func(ctx context.Context, k *Core, s *api.Settings) error { return k.groupingOut(ctx, s) },
			in:     func(ctx context.Context, k *Core, next api.Settings) error { return k.putGrouping(ctx, next) },
		},
	}
}

// workParts are the pauses of the background work and the heavy work's rules.
func workParts() []settingsPart {
	return []settingsPart{
		{
			fields: []string{"pauseFullScreen", "pauseOnBattery", "pauseGpu"},
			out: func(ctx context.Context, k *Core, s *api.Settings) error {
				p, err := storedPauses(ctx, k.Lib)
				pausesOut(s, p)
				return err
			},
			in: func(ctx context.Context, k *Core, next api.Settings) error { return k.putPauses(ctx, next) },
		},
		{
			fields: []string{"backgroundMode", "backgroundFrom", "backgroundTo", "backgroundPrograms"},
			out: func(ctx context.Context, k *Core, s *api.Settings) error {
				r, err := storedBackgroundRules(ctx, k.Lib)
				rulesOut(s, r)
				return err
			},
			in: func(ctx context.Context, k *Core, next api.Settings) error {
				return k.PutBackgroundRules(ctx, rulesIn(next))
			},
		},
	}
}

// Change stores the settings a change carries, by their names in
// api.Settings' JSON, and leaves every other as it is stored: the caller's
// copy of the rest may be old, as the app changes some itself (the pause of
// the models is a mode kept here). A value the settings do not offer
// refuses the whole call before anything is stored, or is the default,
// as each part says. The settings with a save of their own are left alone.
func (s *SettingsService) Change(change map[string]any) error {
	k, ctx := s.core, context.Background()
	k.edits.Lock()
	defer k.edits.Unlock()
	parts := settingsParts()
	parts = slices.DeleteFunc(parts, func(p settingsPart) bool { return !p.touched(change) })
	next, err := k.changed(ctx, parts, change)
	if err != nil {
		return err
	}
	for _, p := range parts {
		if p.check == nil {
			continue
		}
		if err := p.check(next); err != nil {
			return err
		}
	}
	for _, p := range parts {
		if err := p.in(ctx, k, next); err != nil {
			return err
		}
	}
	return nil
}

// changed is the change over what is stored of its parts. A part of one
// field has nothing stored that the change does not carry, so it is not read.
func (k *Core) changed(ctx context.Context, parts []settingsPart, change map[string]any) (api.Settings, error) {
	var next api.Settings
	for _, p := range parts {
		if len(p.fields) == 1 {
			continue
		}
		if err := p.out(ctx, k, &next); err != nil {
			return next, storeError(err, errNotBuilt())
		}
	}
	text, err := json.Marshal(change)
	if err == nil {
		err = json.Unmarshal(text, &next)
	}
	if err != nil {
		return next, fail(api.APIInvalid, "", "The change of the settings cannot be read", nil)
	}
	return next, nil
}
