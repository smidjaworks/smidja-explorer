// What the parts of a file group are called (board 257): a subtitle by the
// language its name says, with what follows it.

import type { GroupFile } from "./api";
import { formatLanguageName, t } from "./i18n";

/** A language as file names write it; "sdh" says they are for the deaf. */
const LANGUAGE = /^(?!sdh$)[a-z]{2,3}(-[a-z0-9]{2,8})*$/i;

/** A country's letters some files name its language with; none is a language of its own. */
const COUNTRIES: Readonly<Record<string, string>> = {
  cz: "cs",
  ua: "uk",
  gr: "el",
  jp: "ja",
  kr: "ko",
  cn: "zh",
  chs: "zh-Hans",
  cht: "zh-Hant",
  pob: "pt-BR",
};

/** The language a label starts with, "en" of "en.forced"; "" for none. "eng" is "en", "cz" is "cs". */
export function languageOf(label: string): string {
  const [first = ""] = label.split(".");
  if (!LANGUAGE.test(first)) return "";
  const country = COUNTRIES[first.toLowerCase()];
  if (country !== undefined) return country.toLowerCase();
  try {
    return (Intl.getCanonicalLocales(first)[0] ?? first).toLowerCase();
  } catch {
    return "";
  }
}

/** A part's label: a language by its name, with what follows it as the file's name spells it. */
export function partName(label: string): string {
  const [first = "", ...rest] = label.split(".");
  return [languageOf(label) === "" ? first : formatLanguageName(languageOf(label)), ...rest].join(" ");
}

/** What a file of a group is, as short as a row has room for: "Shown", "English", "Metadata". */
export const partShort = (f: GroupFile): string =>
  f.role === "subtitle" && f.label !== "" ? partName(f.label) : t(`group.role.${f.role}`);

/** What a file of a group is, in words: "Shown", "Subtitles, English". */
export function partText(f: GroupFile): string {
  if (f.role !== "subtitle" || f.label === "") return t(`group.role.${f.role}`);
  return t("group.role.subtitleOf", { label: partName(f.label) });
}
