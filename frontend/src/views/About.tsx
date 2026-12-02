// The section "About and diagnostics" of the settings (board UiAbout):
// versions, the worker, the data folder, the library's counts, "Check the
// library" (board 44) and the recent problems, with "Copy details", "Open the log folder" and the way
// to Settings › Storage (board 70, rule 1), then the
// licences of what the app is built from (Licences.tsx). The rows
// come from about.ts; the only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as about from "../about";
import * as set from "../settings";
import type { AboutRow, AboutSection } from "../about";
import type { Problem } from "../api";
import { errorText, t } from "../i18n";
import { Banner, Button, ListRow, Status, Heading } from "../ui";
import { LibraryCheckCard } from "./LibraryCheck";
import { LicencesCard } from "./Licences";

/** The columns of the recent problems: when, what kind, what happened. */
const PROBLEM_COLUMNS = "160px 140px minmax(0, 1fr)";

/** The page: its buttons, the four sections and the recent problems. */
export function AboutPage(): JSX.Element {
  useEffect(() => void about.load(), []);
  const info = about.info.value;
  const failed = about.failed.value;
  const now = Date.now();
  return (
    <section class="settings__section settings__section--wide about">
      <div class="settings__head">
        <Heading level={1} title={t("settings.section.about")} />
        <Button variant="primary" disabled={!info} onClick={() => void about.copyDetails()}>
          {t("about.copy")}
        </Button>
        <Button onClick={() => void about.openLogFolder()}>{t("action.openLogFolder")}</Button>
        <Button variant="quiet" onClick={() => (set.section.value = "storage")}>
          {t("about.storage")}
        </Button>
      </div>
      <p class="hint">{t("about.hint")}</p>
      {failed ? <Banner tone="warn">{errorText(failed)}</Banner> : null}
      {info ? (
        <>
          <div class="about__grid">
            {about.sections(info, now).map((s) => (
              <AboutCard key={s.title} section={s} />
            ))}
          </div>
          <LibraryCheckCard />
          <Problems problems={info.problems ?? []} />
          <LicencesCard />
        </>
      ) : (
        <p class="hint">{t("about.loading")}</p>
      )}
    </section>
  );
}

export interface AboutCardProps {
  section: AboutSection;
}

/** One section: its title and its rows of a label and a value. */
function AboutCard({ section }: AboutCardProps): JSX.Element {
  return (
    <div class="about__card">
      <Heading title={section.title} />
      {section.rows.map((r) => (
        <AboutLine key={r.label} line={r} />
      ))}
    </div>
  );
}

export interface AboutLineProps {
  line: AboutRow;
}

/** A label and its value: plain, in the count type, or as a status. */
function AboutLine({ line }: AboutLineProps): JSX.Element {
  return (
    <div class="about__row">
      <span class="about__label">{line.label}</span>
      {line.tone ? (
        <Status tone={line.tone}>{line.value}</Status>
      ) : (
        <span class={line.mono ? "about__value about__value--mono" : "about__value"}>{line.value}</span>
      )}
    </div>
  );
}

export interface ProblemsProps {
  problems: readonly Problem[];
}

/** The recent problems, newest first, or a line saying there were none. */
function Problems({ problems }: ProblemsProps): JSX.Element {
  return (
    <div class="about__card">
      <Heading title={t("about.problems")} />
      {problems.length === 0 ? (
        <p class="hint">{t("about.problems.none")}</p>
      ) : (
        <div role="table" aria-label={t("about.problems")}>
          {problems.map((p, i) => {
            const [when, kind, text] = about.problemLine(p);
            return <ListRow key={i} columns={PROBLEM_COLUMNS} cells={[{ text: when, mono: true }, kind, text]} />;
          })}
        </div>
      )}
    </div>
  );
}
