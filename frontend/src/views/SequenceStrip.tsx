// The sequence's strip (board 117, D9): over the folder's strip, its name
// (Suggested beside it until confirmed), then the steps of the sequence of
// the file shown in their order, each tile's caption its
// role, the step shown selected, a step only suggested dashed. A click
// shows that step; Up and Down step through them. Not in the look-only
// viewer, nor in full screen. In the film (board 124), the sequence alone
// in the viewer, it takes the folder's strip's place and asks the
// question: Confirm sequence, Not a sequence, Add a picture… and Not a
// step of this for the step shown.

import type { JSX } from "preact";
import type * as api from "../api";
import { t } from "../i18n";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import * as seq from "../sequences";
import * as si from "../standin";
import { asTurn } from "../transform";
import { Button, GridTile, Heading, Status, Strip, type TileTick } from "../ui";
import * as v from "../viewer";
import { plainTitle, tileType } from "./kind";
import { tileTurn } from "./look";
import { foundByText, roleText, waits } from "./ViewerSequence";

const STRIP = 72; // height of a tile of the strip, as the folder's

export interface SequenceStripProps {
  /** The file shown. */
  id: number;
}

export interface StepTileProps {
  step: api.SequenceStep;
  current: boolean;
}

export interface RowPictureProps {
  row: api.FileRow;
  /** Selected: the step shown, or a picture picked. */
  current: boolean;
  height: number;
  /** The caption under it: a step's role. */
  label?: string;
  /** Only suggested: a sequence's offered step, dashed (board 117). */
  suggested?: boolean;
  /** A tick at its top left, where the picture is picked (board 128). */
  tick?: TileTick;
}

export interface FilmProps {
  sequence: api.Sequence;
  /** The file shown. */
  id: number;
}

/** A file's picture as a tile of a strip, or its kind when it has none to show. */
export function RowPicture({ row, current, height, label, suggested = false, tick }: RowPictureProps): JSX.Element {
  const state = current ? "selected" : "default";
  const caption = { ...(label === undefined || label === "" ? {} : { label }), ...(tick ? { tick } : {}) };
  const src = si.hasNoPreview(row) ? undefined : pictureUrl(row, failedPictures.value);
  if (src === undefined) {
    return (
      <GridTile
        kind={tileType(row)}
        state={state}
        suggested={suggested}
        height={height}
        title={plainTitle(row)}
        {...caption}
      />
    );
  }
  return (
    <GridTile
      src={src}
      state={state}
      suggested={suggested}
      height={height}
      title={row.name}
      onPictureError={() => pictureFailed(src)}
      {...caption}
      {...tileTurn(asTurn(row.turn))}
    />
  );
}

/** A step's picture, its role under it. */
function StepPicture({ step, current }: StepTileProps): JSX.Element {
  const role = seq.roleOf(step.role);
  return (
    <RowPicture
      row={step.row}
      current={current}
      height={STRIP}
      label={role === "" ? "" : roleText(role)}
      suggested={step.offered}
    />
  );
}

export interface StepsProps {
  sequence: api.Sequence;
  /** The file shown. */
  id: number;
}

/** The steps of a sequence on a Strip, each with its role under it; a click, or Left and Right, shows one. */
function Steps({ sequence, id }: StepsProps): JSX.Element {
  return (
    <Strip
      items={sequence.steps}
      itemKey={(st) => st.row.id}
      itemName={(st) => st.row.name}
      isCurrent={(st) => st.row.id === id}
      renderTile={(st, current) => <StepPicture step={st} current={current} />}
      onShow={(st) => v.showFileOf(st.row.id)}
      aria-label={t("sequence.steps")}
    />
  );
}

/** The film's answers (board 124): Confirm sequence and Not a sequence while it waits, Add a picture…, and Not a step of this for the step shown. */
function FilmAnswers({ sequence, id }: FilmProps): JSX.Element {
  const waiting = waits(sequence);
  return (
    <div class="viewer__actions">
      {waiting ? (
        <Button size="sm" variant="primary" onClick={() => void seq.confirmOf(sequence.id)}>
          {t("sequence.film.confirm")}
        </Button>
      ) : null}
      {sequence.state === "suggested" ? (
        <Button size="sm" onClick={() => void seq.notSequenceOf(sequence.id)}>
          {t("sequence.not")}
        </Button>
      ) : null}
      <Button size="sm" icon="plus" onClick={() => seq.askPick(sequence.id, sequence.name)}>
        {t("sequence.add")}
      </Button>
      <Button size="sm" onClick={() => void seq.notStepOf(sequence.id, id)}>
        {t("sequence.menu.notStep")}
      </Button>
    </div>
  );
}

/** The film (board 124): the sequence alone, its question and answers over its steps, how it was found under them while suggested. */
function Film({ sequence, id }: FilmProps): JSX.Element {
  const suggested = sequence.state === "suggested";
  return (
    <div class="panel viewer__sequence" role="group" aria-label={t("sequence.strip.label", { name: sequence.name })}>
      <div class="viewer__film-head">
        <Heading
          level={4}
          title={t(suggested ? "sequence.film.title" : "sequence.strip.title", { name: sequence.name })}
          note={t("sequence.film.note")}
          action={t("sequences.rename.action")}
          onAction={() => seq.askRename(sequence.id, sequence.name)}
        />
        <FilmAnswers sequence={sequence} id={id} />
      </div>
      <Steps sequence={sequence} id={id} />
      {suggested ? <Status detail={foundByText(sequence)}>{t("sequence.suggested")}</Status> : null}
    </div>
  );
}

/** The steps of the sequence of the file shown, or the film; nothing for a file in none, or in the look-only viewer. */
export function SequenceStrip({ id }: SequenceStripProps): JSX.Element | null {
  const filmed = seq.film.value;
  if (filmed && v.filming()) return <Film sequence={filmed} id={id} />;
  const sequence = seq.shown.value;
  if (!sequence || v.looking() || !sequence.steps.some((st) => st.row.id === id)) return null;
  return (
    <div class="panel viewer__sequence" role="group" aria-label={t("sequence.strip.label", { name: sequence.name })}>
      <Heading
        level={4}
        title={t("sequence.strip.title", { name: sequence.name })}
        {...(sequence.state === "suggested" ? { meta: t("sequence.suggested") } : {})}
        note={t("sequence.strip.note")}
      />
      <Steps sequence={sequence} id={id} />
    </div>
  );
}
