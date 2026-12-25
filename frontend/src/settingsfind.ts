// The search over the settings (board 176): a setting is found by its label
// or its hint, in any section, as the key help finds a shortcut. Each line
// here names a row of a section by the catalogue's keys, so the words found
// are the words shown. A hit opens its section, scrolled to the row, the row
// marked for a moment.

import { signal } from "@preact/signals";
import type { PlainKey } from "./commands";
import { t } from "./i18n";
import { goTo, type Section } from "./settings";

/** A row of a section the search can find: its label, and the hint under it when it has one. */
export interface Findable {
  section: Section;
  label: PlainKey;
  hint?: PlainKey;
}

/** The rows the search finds, section by section in the list's order. */
export const findable: readonly Findable[] = [
  { section: "folders", label: "settings.library.title", hint: "settings.library.hint" },
  { section: "folders", label: "settings.showHidden" },
  { section: "folders", label: "settings.showNsfw", hint: "settings.showNsfw.hint" },
  { section: "folders", label: "settings.showAppFiles" },
  { section: "folders", label: "settings.excluded.title", hint: "settings.excluded.hint" },
  { section: "folders", label: "settings.excluded.names", hint: "settings.excluded.namesHint" },
  { section: "folders", label: "settings.notInLibrary.title", hint: "settings.notInLibrary.hint" },
  { section: "files", label: "settings.allowDelete", hint: "settings.allowDelete.how" },
  { section: "files", label: "settings.fileLog" },
  { section: "files", label: "settings.fileLog.reads", hint: "settings.fileLog.readsHint" },
  { section: "files", label: "settings.groups.groupSubtitles", hint: "settings.groups.groupSubtitles.hint" },
  { section: "files", label: "settings.groups.groupSidecars", hint: "settings.groups.groupSidecars.hint" },
  { section: "files", label: "settings.groups.groupRaws", hint: "settings.groups.groupRaws.hint" },
  { section: "tags", label: "settings.tags.kinds.title", hint: "settings.tags.kinds.lead" },
  { section: "tags", label: "tags.shownFirst", hint: "settings.tags.pinned.lead" },
  { section: "tags", label: "settings.tags.out", hint: "settings.tags.out.lead" },
  { section: "browsing", label: "settings.defaultOrder", hint: "settings.defaultOrder.hint" },
  { section: "browsing", label: "toolbar.groups" },
  { section: "browsing", label: "toolbar.size" },
  { section: "sidebar", label: "settings.sidebar.sections", hint: "settings.sidebar.lead" },
  { section: "sidebar", label: "settings.rows.title", hint: "settings.rows.lead" },
  { section: "viewer", label: "settings.viewer.parts", hint: "settings.viewer.parts.lead" },
  { section: "viewer", label: "settings.viewer.navigator", hint: "settings.viewer.navigator.hint" },
  { section: "models", label: "models.card.gpu" },
  { section: "models", label: "models.card.server" },
  { section: "models", label: "models.card.folder" },
  { section: "background", label: "settings.background.fullScreen", hint: "settings.background.hint" },
  { section: "background", label: "settings.background.battery" },
  { section: "background", label: "sequences.learning.label" },
  { section: "background", label: "bg.gpu.pause", hint: "bg.gpu.hint" },
  { section: "background", label: "bg.programs.title", hint: "bg.programs.hint" },
  { section: "background", label: "bg.mode.title" },
  { section: "background", label: "limits.title", hint: "limits.body" },
  { section: "background", label: "limits.label.quietSeconds" },
  { section: "background", label: "limits.label.gpuQuietPct" },
  { section: "background", label: "limits.label.gpuHoldPct" },
  { section: "background", label: "limits.label.gpuHoldEncPct" },
  { section: "background", label: "limits.label.gpuWindowSeconds" },
  { section: "background", label: "limits.label.runNowMinutes" },
  { section: "background", label: "limits.label.modelHeadroomMb" },
  { section: "data", label: "copies.title", hint: "copies.intro" },
  { section: "data", label: "copies.every", hint: "copies.everyHint" },
  { section: "data", label: "copies.keep", hint: "copies.keepHint" },
  { section: "data", label: "copies.folder", hint: "copies.folderHint" },
  { section: "data", label: "copies.restore", hint: "copies.hint" },
  { section: "data", label: "exchange.settings.export.title", hint: "exchange.settings.export.text" },
  { section: "data", label: "exchange.settings.import.title", hint: "exchange.settings.import.text" },
  { section: "data", label: "folderImport.settings.title", hint: "folderImport.settings.text" },
  { section: "data", label: "about.check.title", hint: "about.check.hint" },
  { section: "thumbnails", label: "settings.thumbs.size", hint: "settings.thumbs.sizeHint" },
  { section: "thumbnails", label: "settings.thumbs.quality", hint: "settings.thumbs.qualityHint" },
  { section: "thumbnails", label: "settings.video.title", hint: "settings.video.hint" },
  { section: "thumbnails", label: "settings.animations.play", hint: "settings.animations.hint" },
  { section: "thumbnails", label: "settings.videos.play", hint: "settings.videos.hint" },
  { section: "thumbnails", label: "settings.cleanup.label", hint: "settings.cleanup.hint" },
  { section: "storage", label: "storage.dataFolder", hint: "settings.data.hint" },
  { section: "storage", label: "storage.win", hint: "storage.win.body" },
  { section: "window", label: "settings.window.close" },
  { section: "window", label: "settings.window.startWithWindows" },
  { section: "appearance", label: "settings.theme" },
  { section: "appearance", label: "settings.spacing" },
  { section: "language", label: "settings.language.label", hint: "settings.language.intro" },
  { section: "privacy", label: "privacy.folders" },
  { section: "privacy", label: "privacy.tags" },
  { section: "privacy", label: "privacy.fetch.switch", hint: "privacy.fetch.hint" },
  { section: "privacy", label: "privacy.sent" },
  { section: "privacy", label: "privacy.requests" },
  { section: "assistants", label: "assistants.access", hint: "assistants.lead" },
  { section: "extensions", label: "ext.all", hint: "ext.lead" },
  { section: "extensions", label: "market.reach", hint: "market.reach.hint" },
  { section: "extensions", label: "market.level.field", hint: "market.level.title" },
  { section: "extensions", label: "market.daily", hint: "market.daily.hint" },
  { section: "keyboard", label: "settings.section.keyboard", hint: "settings.keyboard.hint" },
  { section: "updates", label: "updates.every", hint: "updates.every.hint" },
  { section: "about", label: "about.copy" },
];

/** A setting found: its row, its label as shown, and the section's name as the hit's note. */
export interface Hit {
  row: Findable;
  label: string;
  note: string;
}

/** The rows whose label, hint or section name hold the search, ignoring case; none for an empty search. */
export function find(search: string): Hit[] {
  const wanted = search.trim().toLocaleLowerCase();
  if (wanted === "") return [];
  return findable.flatMap((row): Hit[] => {
    const label = t(row.label);
    const note = t(`settings.section.${row.section}`);
    const texts = [label, note, row.hint ? t(row.hint) : ""];
    return texts.some((text) => text.toLocaleLowerCase().includes(wanted)) ? [{ row, label, note }] : [];
  });
}

/** What the search field holds. */
export const search = signal("");
/** Goes up each time Ctrl+F asks for the field. */
export const focus = signal(0);
/** The label of the row to scroll to and mark once its section is drawn; null when none waits. */
export const marking = signal<string | null>(null);

/** Opens a hit: its section, and the row it names marked once drawn. */
export function openHit(hit: Hit): void {
  goTo(hit.row.section);
  marking.value = hit.label;
}

/** Ctrl+F: the cursor into the search field. */
export function askFocus(): void {
  focus.value += 1;
}
