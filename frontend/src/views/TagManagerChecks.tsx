// "Other names to check" in the tag manager (board 38, ADR 0049 §7): the
// other names the merge holds under suspicion, as a table of the other
// name, its tag and why; the row chosen is answered under it with "This is
// a different tag…" (the split dialog) or "It is the same". The only markup
// written here is layout.

import { signal } from "@preact/signals";
import type { JSX } from "preact";
import type { AliasCheck } from "../api";
import { t } from "../i18n";
import * as tm from "../tagmanager";
import { Button, EmptyState, ListRow } from "../ui";
import { kindA, kindWord } from "./kindText";

/** The other name, its tag, why. */
const COLUMNS = "minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1.4fr)";

/** The row chosen, by tag and text; "" for the first. */
const chosen = signal("");

const keyOf = (c: AliasCheck): string => `${c.tag}:${c.text}`;

/** The row chosen, or the first. */
const current = (): AliasCheck | undefined =>
  tm.checks.value.find((c) => keyOf(c) === chosen.value) ?? tm.checks.value[0];

/** Why the other name is listed, in words. */
export function whyText(c: AliasCheck): string {
  if (c.reason === "stated_kind") return t("tagman.checks.why.stated_kind", { kind: kindA(c.kind), count: c.count });
  if (c.reason === "other_kind_name") {
    return t("tagman.checks.why.other_kind_name", { kind: kindWord(c.kind), name: tm.tagById(c.other)?.name ?? "" });
  }
  if (c.reason === "legacy") return t("tagman.checks.why.legacy", { count: c.count });
  const site = tm.tagById(c.tag)?.otherNames?.find((a) => a.text === c.text)?.site ?? "";
  return site === "" ? t("tagman.checks.why.site_accountPlain") : t("tagman.checks.why.site_account", { site });
}

/** A row's cells: the other name, its tag with its kind, why. */
function cells(c: AliasCheck): string[] {
  const tag = tm.tagById(c.tag);
  return [c.text, t("tagman.checks.tag", { name: tag?.name ?? "", kind: kindWord(tag?.type ?? "") }), whyText(c)];
}

/** The table and the answers to the row chosen; or that none waits. */
export function CheckList(): JSX.Element {
  const list = tm.checks.value;
  const at = current();
  return (
    <section class="panel tagman__list" aria-label={t("tagman.checks")}>
      {list.length === 0 ? (
        <EmptyState plain icon="tag" title={t("tagman.checks.none")}>
          {t("tagman.checks.noneBody")}
        </EmptyState>
      ) : (
        <div class="tagman__table" role="table">
          <ListRow
            header
            columns={COLUMNS}
            cells={[t("tagman.checks.head.name"), t("tagman.checks.head.tag"), t("tagman.checks.head.why")]}
          />
          {list.map((c) => (
            <div key={keyOf(c)} role="none" class="tagman__row" onClick={() => (chosen.value = keyOf(c))}>
              <ListRow columns={COLUMNS} cells={cells(c)} selected={at !== undefined && keyOf(at) === keyOf(c)} />
            </div>
          ))}
        </div>
      )}
      {at ? <Answers check={at} /> : null}
    </section>
  );
}

export interface AnswersProps {
  check: AliasCheck;
}

/** "This is a different tag…" opens the split dialog, preset to the kind the check names; "It is the same" keeps it. */
function Answers({ check }: AnswersProps): JSX.Element {
  const tag = tm.tagById(check.tag);
  return (
    <div class="tagman__actions">
      <Button size="sm" variant="primary" disabled={!tag} onClick={() => tag && tm.askSplit(tag, check.text)}>
        {t("tagman.checks.split")}
      </Button>
      <Button size="sm" onClick={() => void tm.keepAlias(check)}>
        {t("tagman.checks.keep")}
      </Button>
    </div>
  );
}

/** The right: what the list is. */
export function CheckAbout(): JSX.Element {
  return (
    <section class="panel tagman__panel" aria-label={t("tagman.checks")}>
      <span class="tagman__note">{t("tagman.checks.about")}</span>
    </section>
  );
}
