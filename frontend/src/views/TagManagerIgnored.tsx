// The tag manager's ignored names (design board 38): the built-in names
// and the owner's, each with "Stop ignoring", not asked first, and the
// field that ignores a name by hand; at the right, what ignoring does. The
// only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { IgnoredName } from "../api";
import { t } from "../i18n";
import * as ignoring from "../tagignored";
import { Button, EmptyState, Field, ListRow, type ListCell } from "../ui";

/** The name, who ignored it, and its button. */
const COLUMNS = "minmax(0, 1fr) 72px 120px";

/** An ignored name as a row. */
function cells(n: IgnoredName): ListCell[] {
  const stop = (
    <Button
      size="xs"
      variant="plain"
      aria-label={t("tagman.ignored.stopName", { name: n.key })}
      onClick={() => void ignoring.stop(n.key)}
    >
      {t("tagman.ignored.stop")}
    </Button>
  );
  return [{ text: n.key }, { text: t(n.builtIn ? "tagman.ignored.builtIn" : "tagman.ignored.you") }, { text: stop }];
}

/** The ignored names, then the field that adds one. */
export function IgnoredList(): JSX.Element {
  const list = ignoring.names.value;
  const head: ListCell[] = [
    { text: t("tagman.ignored.head.name") },
    { text: t("tagman.ignored.head.by") },
    { text: "" },
  ];
  return (
    <section class="panel tagman__list" aria-label={t("tagman.ignored")}>
      {list.length === 0 ? (
        <EmptyState plain icon="tag" title={t("tagman.ignored.none")} />
      ) : (
        <div class="tagman__table" role="table">
          <ListRow header columns={COLUMNS} cells={head} />
          {list.map((n) => (
            <ListRow key={n.key} columns={COLUMNS} cells={cells(n)} />
          ))}
        </div>
      )}
      <AddIgnored />
    </section>
  );
}

/** The field that ignores a name by hand, as "Not a tag" does. */
function AddIgnored(): JSX.Element {
  const [text, setText] = useState("");
  const submit = (event: Event): void => {
    event.preventDefault();
    void ignoring.add(text).then((done) => done && setText(""));
  };
  return (
    <form onSubmit={submit}>
      <Field
        icon="plus"
        aria-label={t("tagman.ignored.add")}
        placeholder={t("tagman.ignored.add")}
        spellcheck={false}
        value={text}
        onChange={setText}
      />
    </form>
  );
}

/** What ignoring a name does, at the right. */
export function IgnoredAbout(): JSX.Element {
  return (
    <section class="panel tagman__panel" aria-label={t("tagman.ignored")}>
      <span class="tagman__note">{t("tagman.ignored.about")}</span>
    </section>
  );
}
