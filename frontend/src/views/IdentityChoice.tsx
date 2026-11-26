// Over the missing files (design boards 18 and 36): files that came back
// matching more than one missing file wait for the owner. The banner counts
// them; Choose asks about one at a time, with its candidates in a table.

import type { JSX } from "preact";
import type { IdentityChoice, MissingFile } from "../api";
import { formatDate, formatSize, t } from "../i18n";
import * as identity from "../identity";
import { Banner, Button, ListRow, type ListCell } from "../ui";

/** The name, folder and missing since. The header and every row share them. */
const COLUMNS = "minmax(0, 2fr) minmax(0, 3fr) minmax(0, 1.4fr)";

export interface CandidateRowProps {
  file: MissingFile;
  selected: boolean;
}

export interface QuestionProps {
  choice: IdentityChoice;
}

/** One missing file it could be: a click or Space selects it. */
function CandidateRow({ file, selected }: CandidateRowProps): JSX.Element {
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== " " && e.key !== "Enter") return;
    e.preventDefault();
    identity.pick(file.id);
  };
  const cells: ListCell[] = [
    { text: file.name },
    { text: file.dir, mono: true },
    { text: file.seenMs > 0 ? formatDate(file.seenMs) : "" },
  ];
  return (
    <div
      class="missing__row"
      tabIndex={0}
      aria-label={t("identity.pick", { name: file.name, folder: file.dir })}
      onClick={() => identity.pick(file.id)}
      onKeyDown={onKeyDown}
    >
      <ListRow columns={COLUMNS} cells={cells} selected={selected} />
    </div>
  );
}

/** The file that came back, the missing files it could be, and the two answers. */
function Question({ choice }: QuestionProps): JSX.Element {
  const head = [t("identity.col.name"), t("identity.col.folder"), t("identity.col.since")];
  const picked = identity.picked.value;
  const path = `${choice.file.dir}\\${choice.file.name}`.replace(/\\\\+/g, "\\");
  return (
    <section class="identity" aria-label={t("identity.question")}>
      <div class="identity__file">
        <span class="identity__name">{choice.file.name}</span>
        <span class="identity__where">{t("identity.where", { path, size: formatSize(choice.file.size) })}</span>
      </div>
      <span>{t("identity.question")}</span>
      <div role="table" aria-label={t("identity.question")}>
        <ListRow header columns={COLUMNS} cells={head} />
        {choice.candidates.map((c) => (
          <CandidateRow key={c.id} file={c} selected={c.id === picked} />
        ))}
      </div>
      <div class="identity__actions">
        <Button onClick={() => void identity.chooseNone()}>{t("identity.none")}</Button>
        <Button variant="primary" disabled={picked === 0} onClick={() => void identity.chooseSelected()}>
          {t("identity.chosen")}
        </Button>
      </div>
    </section>
  );
}

/** The files waiting for a choice: the banner with Choose, or the question about the first; nothing while none waits. */
export function IdentityChoices(): JSX.Element | null {
  const waiting = identity.choices.value;
  if (waiting.length === 0) return null;
  const now = identity.current.value;
  if (now) return <Question choice={now} />;
  return (
    <Banner action={t("identity.choose")} onAction={identity.ask}>
      {t("identity.banner", { count: waiting.length })}
    </Banner>
  );
}
