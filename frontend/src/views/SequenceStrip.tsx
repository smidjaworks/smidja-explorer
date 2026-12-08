// The sequence's strip (board 117, D9): over the folder's strip, its name
// (Suggested beside it until confirmed), then the steps of the sequence of
// the file shown in their order, each tile's caption its
// role, the step shown selected, a step only suggested dashed. A click
// shows that step; Up and Down step through them. Not in the look-only
// viewer, nor in full screen. In the film (board 124), the sequence alone
// in the viewer, it takes the folder's strip's place and asks the
// question: Confirm sequence, Not a sequence, Add a picture… and Not a
// step of this for the step shown.

import type { ComponentChildren, JSX } from "preact";
import type * as api from "../api";
import { t } from "../i18n";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import * as seq from "../sequences";
import * as si from "../standin";
import { asTurn } from "../transform";
import { Button, GridTile, Heading, Status } from "../ui";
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
}

export interface FilmProps {
  sequence: api.Sequence;
  /** The file shown. */
  id: number;
}

/** A file's picture as a tile of a strip, or its kind when it has none to show. */
export function RowPicture({ row, current, height, label, suggested = false }: RowPictureProps): JSX.Element {
  const state = current ? "selected" : "default";
  const caption = label === undefined || label === "" ? {} : { label };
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

export interface StripThumbProps {
  /** The file's name, which names the button; undefined while its row is on its way. */
  name: string | undefined;
  /** The file shown in the stage. */
  current: boolean;
  onClick: () => void;
  children: ComponentChildren;
}

/** A tile of a strip under the stage (the folder's, a sequence's): one button, named by its file, that shows it. */
export function StripThumb({ name, current, onClick, children }: StripThumbProps): JSX.Element {
  return (
    <button type="button" class="viewer__thumb" aria-label={name} aria-current={current} onClick={onClick}>
      {children}
    </button>
  );
}

/** One step of the strip. A click shows it in the stage. */
function StepTile({ step, current }: StepTileProps): JSX.Element {
  return (
    <StripThumb name={step.row.name} current={current} onClick={() => v.showFileOf(step.row.id)}>
      <StepPicture step={step} current={current} />
    </StripThumb>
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
      <div class="viewer__steps">
        {sequence.steps.map((st) => (
          <StepTile key={st.row.id} step={st} current={st.row.id === id} />
        ))}
      </div>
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
      <div class="viewer__steps">
        {sequence.steps.map((st) => (
          <StepTile key={st.row.id} step={st} current={st.row.id === id} />
        ))}
      </div>
    </div>
  );
}
