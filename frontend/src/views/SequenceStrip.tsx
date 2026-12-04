// The sequence's strip (board 117, D9): over the folder's strip, its name
// (Suggested beside it until confirmed), then the steps of the sequence of
// the file shown in their order, each tile's caption its
// role, the step shown selected, a step only suggested dashed. A click
// shows that step; Up and Down step through them. Not in the look-only
// viewer, nor in full screen.

import type { JSX } from "preact";
import type * as api from "../api";
import { t } from "../i18n";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import * as seq from "../sequences";
import * as si from "../standin";
import { asTurn } from "../transform";
import { GridTile, Heading } from "../ui";
import { cx } from "../ui/cx";
import * as v from "../viewer";
import { plainTitle, tileType } from "./kind";
import { tileTurn } from "./look";
import { roleText } from "./ViewerSequence";

const STRIP = 72; // height of a tile of the strip, as the folder's

export interface SequenceStripProps {
  /** The file shown. */
  id: number;
}

export interface StepTileProps {
  step: api.SequenceStep;
  current: boolean;
}

/** A step's picture, its role under it. */
function StepPicture({ step, current }: StepTileProps): JSX.Element {
  const r = step.row;
  const state = current ? "selected" : "default";
  const role = seq.roleOf(step.role);
  const label = role === "" ? {} : { label: roleText(role) };
  const src = si.hasNoPreview(r) ? undefined : pictureUrl(r, failedPictures.value);
  if (src === undefined) {
    return <GridTile kind={tileType(r)} state={state} height={STRIP} title={plainTitle(r)} {...label} />;
  }
  return (
    <GridTile
      src={src}
      state={state}
      height={STRIP}
      title={r.name}
      onPictureError={() => pictureFailed(src)}
      {...label}
      {...tileTurn(asTurn(r.turn))}
    />
  );
}

/** One step of the strip. A click shows it in the stage. */
function StepTile({ step, current }: StepTileProps): JSX.Element {
  return (
    <button
      type="button"
      class={cx("viewer__thumb", step.offered && "is-offered")}
      aria-current={current}
      onClick={() => v.showFileOf(step.row.id)}
    >
      <StepPicture step={step} current={current} />
    </button>
  );
}

/** The steps of the sequence of the file shown; nothing for a file in none, or in the look-only viewer. */
export function SequenceStrip({ id }: SequenceStripProps): JSX.Element | null {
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
