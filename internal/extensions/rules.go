package extensions

import (
	"slices"
	"sort"
	"strconv"
)

// The hook points the profile's checks name.
const (
	HookSourceFind   = "source.find"
	HookFilesCommand = "files.command"
	HookView         = "view"
)

// eventPermission is the permission each event needs (profile §5.3).
var eventPermission = map[string]string{
	"files.added":        PermEventsFiles,
	"files.changed":      PermEventsFiles,
	"files.moved":        PermEventsFiles,
	"files.removed":      PermEventsFiles,
	"tags.changed":       PermEventsTags,
	"vocabulary.changed": PermEventsTags,
}

// hookPermission is the permission a hook point needs, beyond the events.
var hookPermission = map[string]string{
	HookSourceFind:   PermClaim,
	HookFilesCommand: PermCommand,
}

// at is a path into a list: list[i], or list[i].field.
func at(list string, i int, field string) string {
	p := list + "[" + strconv.Itoa(i) + "]"
	if field != "" {
		p += "." + field
	}
	return p
}

// checkHooks: each hook point a command, a place, sourceFind or an event
// needs is served, and each event served is wanted.
func checkHooks(m Manifest) []Finding {
	var out []Finding
	need := func(hook, path string) {
		if !slices.Contains(m.Hooks, hook) {
			out = append(out, Finding{Code: CodeHookNotServed, Path: path, Detail: hook})
		}
	}
	for i, c := range m.Commands {
		if c.Hook != "" {
			need(c.Hook, at("commands", i, "hook"))
		} else {
			need(HookFilesCommand, at("commands", i, ""))
		}
	}
	for i := range m.Places {
		need(HookView, at("places", i, ""))
	}
	if m.SourceFind != nil {
		need(HookSourceFind, "sourceFind")
	}
	for i, e := range m.Events {
		need(e, at("events", i, ""))
	}
	for i, h := range m.Hooks {
		if _, isEvent := eventPermission[h]; isEvent && !slices.Contains(m.Events, h) {
			out = append(out, Finding{Code: CodeEventNotWanted, Path: at("hooks", i, ""), Detail: h})
		}
	}
	return out
}

// checkPermissions: each permission a hook point, a command or a place
// needs is asked; one only a later app gives is a warning.
func checkPermissions(m Manifest) []Finding {
	var out []Finding
	need := func(perm, path string, warn bool) {
		if !slices.Contains(m.Permissions, perm) {
			out = append(out, Finding{Code: CodeNotAsked, Path: path, Detail: perm, Warning: warn})
		}
	}
	for i, h := range m.Hooks {
		if p, ok := hookPermission[h]; ok {
			need(p, at("hooks", i, ""), false)
		}
		if p, ok := eventPermission[h]; ok {
			need(p, at("hooks", i, ""), false)
		}
	}
	if len(m.Commands) > 0 {
		need(PermCommand, "commands", false)
	}
	if m.DeclaresSourceHosts {
		need(PermSources, "declaresSourceHosts", false)
	}
	for i, p := range m.Places {
		need("ui."+p.In, at("places", i, "in"), false)
		if p.WantsPreview {
			need(PermPreview, at("places", i, "wantsPreview"), true)
		}
	}
	for i, name := range m.Permissions {
		if p, ok := PermissionOf(name); ok && p.Later {
			out = append(out, Finding{Code: CodeLater, Path: at("permissions", i, ""), Detail: name, Warning: true})
		}
	}
	return out
}

// checkEntries: run's entries and every component's entry are in files.
func checkEntries(m Manifest, files Files) []Finding {
	var out []Finding
	need := func(name, path string) {
		if !has(files, name) {
			out = append(out, Finding{Code: CodeFileMissing, Path: path, Detail: name})
		}
	}
	if m.Run != nil && m.Run.Entry != nil {
		if m.Run.Entry.Path != "" {
			need(m.Run.Entry.Path, "run.entry")
		}
		platforms := make([]string, 0, len(m.Run.Entry.ByPlatform))
		for p := range m.Run.Entry.ByPlatform {
			platforms = append(platforms, p)
		}
		sort.Strings(platforms)
		for _, p := range platforms {
			need(m.Run.Entry.ByPlatform[p], "run.entry."+p)
		}
	}
	for i, c := range m.Components {
		need(c.Entry, at("components", i, "entry"))
	}
	return out
}

// checkLocales reads the locales and checks the %key% texts against them;
// a key needs locales/en.json.
func checkLocales(m Manifest, files Files) (Locales, []Finding) {
	locales, out := ReadLocales(files)
	if !usesKeys(m) {
		return locales, out
	}
	if _, ok := locales[English]; !ok {
		return locales, append(out, Finding{Code: CodeLocalesMissing, Detail: localesPath(English)})
	}
	return locales, append(out, checkKeys(m, locales)...)
}
