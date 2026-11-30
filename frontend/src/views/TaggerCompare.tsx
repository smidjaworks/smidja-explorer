// The comparison of the taggers (board 47), a tab of its own from "Compare
// taggers" in Models. The report waits for the owner's answers; until then
// the screen says there is none yet, or that too few files have answers
// to make one. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import { formatNumber, t } from "../i18n";
import * as models from "../models";
import { closeModelTool, compareShown, openModels } from "../tabs";
import * as compare from "../taggercompare";
import { answered, MIN_ANSWERED, pairOf, stateOf } from "../taggercompare";
import { EmptyState, Heading } from "../ui";
import { escapeCloses, useTakesKeys } from "./takesKeys";

/** Escape goes back. */
const onKey = escapeCloses(() => closeModelTool("compare"));

/** The comparison over the browser while its tab is shown, or nothing. */
export function TaggerCompare(): JSX.Element | null {
  return compareShown() ? <OpenCompare /> : null;
}

/** The open screen: the two taggers, then the report or why there is none. */
function OpenCompare(): JSX.Element {
  const root = useTakesKeys(onKey);
  useEffect(() => void compare.load(), []);
  const { active, other } = pairOf(models.list());
  const title = active && other ? t("compare.title", { active: active.name, other: other.name }) : t("compare.tab");
  return (
    <div class="tagman models" ref={root} tabIndex={-1}>
      <section class="panel models__panel" aria-label={t("compare.tab")}>
        <Heading title={title}>{t("compare.lead")}</Heading>
        <Report />
      </section>
    </div>
  );
}

/** No report yet, or too few answers for one, with how many there are of those needed. */
function Report(): JSX.Element {
  const st = stateOf(answered.value);
  if (st.kind === "few") {
    const needed = formatNumber(MIN_ANSWERED);
    return (
      <EmptyState icon="tag" title={t("compare.few.title")} plain>
        <span class="models__dialog">
          <span>{t("compare.few.count", { count: formatNumber(st.answered), needed })}</span>
          <span>{t("compare.few.body", { needed })}</span>
        </span>
      </EmptyState>
    );
  }
  return (
    <EmptyState
      icon="tag"
      title={t("compare.none.title")}
      plain
      action={t("models.settings.open")}
      onAction={openModels}
    >
      {t("compare.none.body")}
    </EmptyState>
  );
}
