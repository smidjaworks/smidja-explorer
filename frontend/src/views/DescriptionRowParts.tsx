// What a line and a card of the Descriptions tab have in common (board
// 239): the text with the words searched marked, starting a few words
// before the first one found; why there is none, with the button that asks
// for one; who wrote it, the folder's name and how alike it is.

import type { JSX } from "preact";
import type { DescriptionRow } from "../api";
import * as describing from "../describing";
import * as dv from "../descriptionsview";
import { formatPercent, t, textFor } from "../i18n";
import { nameOf } from "../modelnames";
import { Button, Marked, Status } from "../ui";
import { cx } from "../ui/cx";

export interface RowProps {
  row: DescriptionRow;
}

export interface RowTextProps extends RowProps {
  /** How many lines of the text are drawn before it is cut. */
  lines: 2 | 3;
}

/** The text of a row, the words searched marked, with … where text was left out; an earlier model's in mute. */
export function RowText({ row, lines }: RowTextProps): JSX.Element {
  const text = `${row.cutStart ? "… " : ""}${row.text}${row.cutEnd ? " …" : ""}`;
  const shift = row.cutStart ? 2 : 0;
  const marks = row.marks.map((m) => ({ start: m.start + shift, end: m.end + shift }));
  return (
    <span class={cx("descriptions__text", lines === 2 && "is-two", row.state === "earlier" && "is-earlier")}>
      <Marked text={text} marks={marks} />
    </span>
  );
}

/** Why a picture could not be described, in words. */
export const reasonOf = (row: DescriptionRow): string =>
  textFor(`description.failed.${row.reason}`) ?? t("description.failed.other");

/** Whether a row has no text to draw: not described yet, or it could not be. */
export const hasNone = (row: DescriptionRow): boolean => row.state === "none" || row.state === "failed";

/** Describe, or Try again after a failure: the picture goes first in the description model's line; nothing without a model in use. */
export function DescribeButton({ row }: RowProps): JSX.Element | null {
  if (!describing.inUse()) return null;
  return (
    <Button size="xs" onClick={() => void describing.describeNow([row.file])}>
      {t(row.state === "failed" ? "description.action.again" : "descriptions.describe")}
    </Button>
  );
}

/** In place of the text: not described yet, or that it could not be, with the button that asks for it, and why. */
export function NoText({ row }: RowProps): JSX.Element {
  const failed = row.state === "failed";
  return (
    <div class="descriptions__none">
      <div class="descriptions__state">
        {failed ? (
          <Status tone="danger">{t("description.state.failed")}</Status>
        ) : (
          <span class="hint">{t("description.state.none")}</span>
        )}
        <DescribeButton row={row} />
      </div>
      {failed ? (
        <span class="descriptions__reason" title={reasonOf(row)}>
          {reasonOf(row)}
        </span>
      ) : null}
    </div>
  );
}

/** Who wrote it: you, the model in use, or "Earlier: …"; "" for a picture without a description. */
export function writerOf(row: DescriptionRow): string {
  if (row.edited) return t("descriptions.byYou");
  if (row.model === "") return "";
  return row.current ? nameOf(row.model) : t("descriptions.earlierModel", { name: nameOf(row.model) });
}

/** The name of the folder a path ends in. */
export const folderOf = (path: string): string => path.split("\\").findLast((part) => part !== "") ?? path;

/** A sentence is searched by its meaning: each row has how alike it is. */
export const byMeaning = (): boolean => dv.query.value.by === "meaning" && dv.query.value.text.trim() !== "";

/** How alike a row is, while a sentence is searched by its meaning. */
export const likeness = (row: DescriptionRow): string => (byMeaning() ? formatPercent(row.score) : "");
