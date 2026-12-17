// What the parts of a file group are called (board 257): a subtitle by the
// language its name says, with what follows it.

import type { GroupFile } from "./api";
import { formatLanguageName, t } from "./i18n";

/** A language as file names write it; "sdh" says they are for the deaf. */
const LANGUAGE = /^(?!sdh$)[a-z]{2,3}(-[a-z0-9]{2,8})*$/i;

/** The language a label starts with, "en" of "en.forced"; "" for none. "eng" is "en". */
export function languageOf(label: string): string {
  const [first = ""] = label.split(".");
  if (!LANGUAGE.test(first)) return "";
  try {
    return (Intl.getCanonicalLocales(first)[0] ?? first).toLowerCase();
  } catch {
    return "";
  }
}

/** A part's label: a language by its name, with what follows it as the file's name spells it. */
export function partName(label: string): string {
  const [first = "", ...rest] = label.split(".");
  return [languageOf(label) === "" ? first : formatLanguageName(first), ...rest].join(" ");
}

/** What a file of a group is, as short as a row has room for: "Shown", "English", "Metadata". */
export const partShort = (f: GroupFile): string =>
  f.role === "subtitle" && f.label !== "" ? partName(f.label) : t(`group.role.${f.role}`);

/** What a file of a group is, in words: "Shown", "Subtitles, English". */
export function partText(f: GroupFile): string {
  if (f.role !== "subtitle" || f.label === "") return t(`group.role.${f.role}`);
  return t("group.role.subtitleOf", { label: partName(f.label) });
}
