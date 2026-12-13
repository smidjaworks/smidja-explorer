// Settings › Language (board 119): the language of the app's own words,
// Same as Windows until the owner chooses English or Čeština, each named in
// its own language. What is translated and what never is, beside it. The
// only markup written here is layout.

import type { JSX } from "preact";
import {
  formatDate,
  formatLanguageName,
  formatNumber,
  formatSize,
  languageChoices,
  languageOf,
  t,
  type LanguageChoice,
} from "../i18n";
import { Heading, PropertyList, SegmentedControl, SettingRow, type PropertyItem } from "../ui";
import * as uiLanguage from "../uilanguage";
import { RefusedBanner } from "./RefusedBanner";
import { SectionGuide } from "./LearnMore";

/** The examples of the formats: a number and a size as the board writes them. */
const EXAMPLE_NUMBER = 150_000;
const EXAMPLE_SIZE = 1_288_490_189; // 1.2 GB

/** What the line under the label says: why the app is in the language it is. */
function why(choice: LanguageChoice, windows: string): string {
  if (choice !== "system") return t(`settings.language.chosen.${choice}`);
  if (windows === "") return t("settings.language.windows.unknown");
  const name = formatLanguageName(windows);
  const has = windows.toLowerCase().startsWith(languageOf("system", windows));
  return has ? t("settings.language.windows.same", { name }) : t("settings.language.windows.other", { name });
}

/** What changes with the language. */
const translated = (): readonly PropertyItem[] => [
  { label: t("settings.language.translated.app"), value: t("settings.language.translated.appWhat") },
  { label: t("settings.language.translated.shipped"), value: t("settings.language.translated.shippedWhat") },
  { label: t("settings.language.translated.formats"), value: t("settings.language.translated.formatsWhat") },
];

/** What stays as it was written in every language. */
const kept = (): readonly PropertyItem[] => [
  { label: t("settings.language.kept.yours"), value: t("settings.language.kept.yoursWhat") },
  { label: t("settings.language.kept.models"), value: t("settings.language.kept.modelsWhat") },
  { label: t("settings.language.kept.keys"), value: t("settings.language.kept.keysWhat") },
];

/** The choice: Same as Windows, English, Čeština. */
function LanguageRow(): JSX.Element {
  const choice = uiLanguage.choice.value;
  return (
    <SettingRow
      title={t("settings.language.label")}
      hint={why(choice, uiLanguage.windows.value)}
      control={
        <SegmentedControl
          aria-label={t("settings.language.label")}
          options={languageChoices.map((value) => ({ value, label: t(`settings.language.choice.${value}`) }))}
          value={choice}
          onChange={(next) => void uiLanguage.choose(next)}
        />
      }
    />
  );
}

/** Settings › Language. */
export function LanguageSection(): JSX.Element {
  const when = t("settings.language.when", {
    date: formatDate(Date.now()),
    number: formatNumber(EXAMPLE_NUMBER),
    size: formatSize(EXAMPLE_SIZE),
  });
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.language")}>
        {t("settings.language.intro")}
      </Heading>
      <SectionGuide section="language" />
      <RefusedBanner error={uiLanguage.failed.value} onDismiss={uiLanguage.dismiss} />
      <LanguageRow />
      <p class="hint">{when}</p>
      <Heading level={3} flush title={t("settings.language.translated")} />
      <PropertyList items={translated()} />
      <Heading level={3} flush title={t("settings.language.kept")} />
      <PropertyList items={kept()} />
    </section>
  );
}
