// The tag manager's ignored names (design board 38), on the Table (board
// 68): the built-in names and the owner's, each with "Stop ignoring", not
// asked first, and the
// field that ignores a name by hand; at the right, what ignoring does. The
// only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { IgnoredName } from "../api";
import { t } from "../i18n";
import * as ignoring from "../tagignored";
import { Button, Field, Table, type TableColumn, type TableRow } from "../ui";

/** The name, who ignored it, and its button; nothing sorts, the owner's come first. */
const columns = (): TableColumn<"name" | "by" | "act">[] => [
  { key: "name", label: t("tagman.ignored.head.name"), width: "minmax(0, 1fr)" },
  { key: "by", label: t("tagman.ignored.head.by"), width: "var(--column-short)" },
  { key: "act", label: "", width: "var(--column-word)" },
];

/** An ignored name as a row, its button in the last cell. */
function ignoredRow(n: IgnoredName): TableRow {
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
  return { key: n.key, cells: [n.key, t(n.builtIn ? "tagman.ignored.builtIn" : "tagman.ignored.you"), { text: stop }] };
}

/** The ignored names, then the field that adds one. */
export function IgnoredList(): JSX.Element {
  return (
    <section class="panel tagman__list" aria-label={t("tagman.ignored")}>
      <Table
        aria-label={t("tagman.ignored")}
        columns={columns()}
        rows={ignoring.names.value}
        draw={ignoredRow}
        empty={{ title: t("tagman.ignored.none") }}
      />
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
