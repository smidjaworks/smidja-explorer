// The part of the folder settings that says what is left out of the
// library (design board 19): the excluded folders, the excluded names, and
// the .ignore file. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { ExcludedDir } from "../api";
import * as ex from "../exclusions";
import { errorText, t } from "../i18n";
import { Banner, Button, Chip, Field } from "../ui";

/** The excluded folders and names, with what was refused last. */
export function Exclusions(): JSX.Element {
  const refused = ex.refused.value;
  return (
    <section class="settings__section settings__section--wide">
      <div class="settings__head">
        <h2 class="settings__heading">{t("settings.excluded.title")}</h2>
        <Button onClick={() => void ex.excludeDir(t("settings.excluded.pick"))}>{t("settings.excluded.add")}</Button>
      </div>
      <p class="hint">{t("settings.excluded.hint")}</p>
      {refused ? (
        <Banner
          tone="warn"
          title={t("settings.excluded.refused")}
          action={t("settings.library.dismiss")}
          onAction={ex.dismiss}
        >
          {errorText(refused)}
        </Banner>
      ) : null}
      {ex.current.value.dirs.map((dir) => (
        <ExcludedRow key={dir.path} dir={dir} />
      ))}
      <ExcludedNames />
      <p class="hint">{t("settings.excluded.ignore", { file: ".ignore" })}</p>
    </section>
  );
}

export interface ExcludedRowProps {
  dir: ExcludedDir;
}

/** One excluded folder: its path, why, and the way back. A folder with a .ignore file comes back when the file goes. */
function ExcludedRow({ dir }: ExcludedRowProps): JSX.Element {
  const chosen = dir.why === "setting";
  return (
    <div class="settings__row">
      <span class="settings__path">{dir.path}</span>
      <span class="settings__why">{t(chosen ? "settings.excluded.chosen" : "settings.excluded.byIgnore")}</span>
      {chosen ? (
        <Button variant="quiet" size="sm" onClick={() => void ex.includeDir(dir.path)}>
          {t("settings.excluded.include")}
        </Button>
      ) : (
        <Button variant="quiet" size="sm" onClick={() => void ex.showIgnoreFile(dir.path)}>
          {t("settings.excluded.showFile")}
        </Button>
      )}
    </div>
  );
}

/** The excluded names as chips, and the field that adds one with Enter. */
function ExcludedNames(): JSX.Element {
  const [text, setText] = useState<string>("");
  const submit = (e: SubmitEvent): void => {
    e.preventDefault();
    void ex.addPattern(text).then(() => setText(""));
  };
  return (
    <div class="settings__names">
      <h3 class="settings__subheading">{t("settings.excluded.names")}</h3>
      <form class="settings__chips" onSubmit={submit}>
        {ex.current.value.patterns.map((name) => (
          <Chip
            key={name}
            onRemove={() => void ex.removePattern(name)}
            removeLabel={t("settings.excluded.removeName", { name })}
          >
            {name}
          </Chip>
        ))}
        <Field
          aria-label={t("settings.excluded.addName")}
          placeholder={t("settings.excluded.addName")}
          spellcheck={false}
          value={text}
          onChange={setText}
        />
      </form>
      <p class="hint">{t("settings.excluded.namesHint")}</p>
    </div>
  );
}
