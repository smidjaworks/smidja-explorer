// The subtitles of the film the viewer plays (ADR 0083 §5, board 258): the
// subtitle files of its group, which of them shows and the words of the
// moment. The language chosen is kept, so the next film starts with it when
// it has it; the first time it is the app's own. C turns them off and on.

import { computed, signal } from "@preact/signals";
import type { GroupFile } from "./api";
import * as boot from "./boot";
import * as groups from "./filegroups";
import { languageOf, partName } from "./grouptext";
import { language, t } from "./i18n";
import { say } from "./notice";
import { updateSettings } from "./settings";

/** A subtitle file to choose: its words for the owner, and its language as its name says it. */
export interface Subtitle {
  id: number;
  label: string;
  /** "en"; "" for a name that says none. */
  lang: string;
}

/** The files read as subtitles; one grouped with a film by hand counts too. */
const READ = /\.(srt|vtt|ass|ssa)$/i;

const subtitleOf = (f: GroupFile): Subtitle => {
  const lang = languageOf(f.label);
  return { id: f.id, label: lang === "" ? f.name : partName(f.label), lang };
};

/** The subtitles of the file shown, by name; two that would read the same are called by their file names. */
export const list = computed<readonly Subtitle[]>(() => {
  const group = groups.shown.value?.data;
  if (!group || groups.shown.value?.file !== group.lead) return [];
  const files = group.files.filter((f) => f.id !== group.lead && READ.test(f.name));
  const all = files.map(subtitleOf);
  return all.map((s, i) =>
    all.filter((x) => x.label === s.label).length > 1 ? { ...s, label: files[i]?.name ?? "" } : s,
  );
});

/** What was chosen for the film shown, 0 for Off; by its file, so the next film starts anew. */
const chosen = signal<{ film: number; id: number } | null>(null);

/** The first in a language: the same tag, then the same language of another country. */
function inLanguage(lang: string): Subtitle | undefined {
  if (lang === "") return undefined;
  const [base] = lang.split("-");
  return list.value.find((s) => s.lang === lang) ?? list.value.find((s) => s.lang.split("-")[0] === base);
}

/** The one to start with: in the language chosen last, else none; before any was chosen, in the app's. */
const preferred = (): Subtitle | undefined => inLanguage(boot.info.value?.settings?.subtitleLanguage || language.value);

/** The subtitles shown now; undefined for Off. */
export const current = computed<Subtitle | undefined>(() => {
  const now = chosen.value;
  if (now !== null && now.film === groups.shown.value?.file) return list.value.find((s) => s.id === now.id);
  return boot.info.value?.settings?.subtitlesOff ? undefined : preferred();
});

/** Shows one, or none with 0, and keeps the choice: its language, or that they are off. */
export function choose(id: number): void {
  const film = groups.shown.value?.file;
  if (film === undefined) return;
  chosen.value = { film, id };
  const lang = list.value.find((s) => s.id === id)?.lang;
  void updateSettings({ subtitlesOff: id === 0, ...(lang ? { subtitleLanguage: lang } : {}) });
}

/** The last one shown of the film, for C to bring back. */
let last = 0;

/** C: off, or on again: the last one shown, the preferred one or the first. */
export function toggle(): void {
  const now = current.value;
  if (now) {
    last = now.id;
    choose(0);
    return;
  }
  const back = list.value.find((s) => s.id === last) ?? preferred() ?? list.value[0];
  if (back) choose(back.id);
}

/** Where the words come from: the file as WebVTT, read in the app's language where its name says none. */
export const url = (id: number): string => `/subtitle/${id}?lang=${language.value}`;

// ---- the words of the moment ----

/** The words shown now, one entry per subtitle on at the same time. */
export const words = signal<readonly string[]>([]);

/** The player's bar lies over the picture's foot, in full screen: the words stand above it. */
export const lifted = signal(false);

/** A cue's words; its markup, if any, is dropped. */
const cueText = (cue: TextTrackCue): string => (cue instanceof VTTCue ? (cue.getCueAsHTML().textContent ?? "") : "");

/** The track moved on. */
export function moved(track: TextTrack): void {
  words.value = Array.from(track.activeCues ?? [], cueText);
}

/** The file cannot be read: they go off for this film, and a toast says it. */
export function failed(id: number): void {
  const film = groups.shown.value?.file;
  const name = list.value.find((s) => s.id === id)?.label;
  if (film === undefined || name === undefined) return;
  chosen.value = { film, id: 0 };
  say({ kind: "subtitlesFailed", name });
}

/** The lines of the button's menu. */
export const choices = (): { value: number; label: string; checked: boolean }[] => [
  { value: 0, label: t("subtitles.off"), checked: current.value === undefined },
  ...list.value.map((s) => ({ value: s.id, label: s.label, checked: s.id === current.value?.id })),
];
