// The viewer's Sequence (board 117): a part of the panel like every other
// (board 88), drawn only for a picture in a sequence. Its heading names the
// sequence; folded, it says which step this is. A suggested sequence says
// so, with how it was found in the tooltip, and offers Confirm and Not a
// sequence; a confirmed one with steps offered to it offers Confirm. The
// steps are a ReorderList in their order, each one's note its role, the
// one shown current: a press shows it, a drag or Ctrl+Shift+Up and Down
// moves it, and its menu opens it, gives its role, moves it or takes it
// out with "Not a step of this". Each change is one step of undo.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import * as api from "../api";
import { formatList, t, textFor } from "../i18n";
import * as meta from "../metadata";
import * as seq from "../sequences";
import { Button, Disclosure, ReorderList, Status, pointOf, type MenuEntry, type Point, type ReorderItem } from "../ui";
import * as v from "../viewer";
import { MenuAt } from "./MenuAt";

export interface ViewerSequenceProps {
  /** The file shown, an image. */
  id: number;
}

export interface SequenceStepsProps {
  sequence: api.Sequence;
  /** The file shown: its step is current. */
  id: number;
}

export interface SequenceAnswersProps {
  sequence: api.Sequence;
}

/** A role in words; "" is none. */
export const roleText = (role: string): string => t(`sequence.role.${seq.roleOf(role) || "none"}`);

/** A step's note: its role, and that it is only suggested. */
function stepNote(step: api.SequenceStep): string {
  const role = seq.roleOf(step.role);
  if (!step.offered) return role === "" ? "" : roleText(role);
  return role === "" ? t("sequence.role.offeredNone") : t("sequence.role.offered", { role: roleText(role) });
}

/** How the sequence was found, for the Status's tooltip. */
export function foundByText(sequence: api.Sequence): string {
  if (sequence.foundBy.includes("owner")) return t("sequence.foundBy.owner");
  const signals = sequence.foundBy.map((s) => textFor(`sequence.signal.${s}`) ?? s);
  return t("sequence.foundBy", { signals: formatList(signals) });
}

/** What a step's menu runs. */
type StepCommand = "open" | "earlier" | "later" | "notStep" | `role.${api.StepRole}`;

const stepItems = (sequence: api.Sequence, file: number): MenuEntry<StepCommand>[] => {
  const at = sequence.steps.findIndex((st) => st.row.id === file);
  const role = seq.roleOf(sequence.steps[at]?.role ?? "");
  return [
    { value: "open", label: t("sequence.menu.open") },
    {
      label: t("sequence.menu.role"),
      items: api.STEP_ROLES.map((r) => ({ value: `role.${r}` as const, label: roleText(r), checked: r === role })),
    },
    "-",
    { value: "earlier", label: t("sequence.menu.earlier"), disabled: at <= 0 },
    { value: "later", label: t("sequence.menu.later"), disabled: at >= sequence.steps.length - 1 },
    "-",
    { value: "notStep", label: t("sequence.menu.notStep"), danger: true },
  ];
};

/** Runs a choice of a step's menu. */
function runStep(command: StepCommand, file: number): void {
  if (command === "open") v.showFileOf(file);
  else if (command === "earlier") void seq.moveBy(file, -1);
  else if (command === "later") void seq.moveBy(file, 1);
  else if (command === "notStep") void seq.notStep(file);
  else void seq.setRole(file, seq.roleOf(command.slice("role.".length)));
}

/** The steps in their order, the one shown current, each with its menu. */
function SequenceSteps({ sequence, id }: SequenceStepsProps): JSX.Element {
  const [menu, setMenu] = useState<{ file: number; at: Point } | null>(null);
  const items: ReorderItem<number>[] = sequence.steps.map((st) => ({
    key: st.row.id,
    label: st.row.name,
    note: stepNote(st),
    current: st.row.id === id,
    muted: st.offered,
  }));
  const named = sequence.steps.find((st) => st.row.id === menu?.file)?.row.name ?? "";
  return (
    <>
      <ReorderList
        items={items}
        aria-label={t("sequence.steps")}
        moveHint={t("sequence.moveHint")}
        onPress={(file) => v.showFileOf(file)}
        onMove={(file, to) => void seq.moveTo(file, to)}
        onContextMenu={(file, e) => setMenu({ file, at: pointOf(e) })}
      />
      {menu ? (
        <MenuAt
          at={menu.at}
          label={t("sequence.menu.label", { name: named })}
          items={stepItems(sequence, menu.file)}
          onSelect={(c) => runStep(c, menu.file)}
          onClose={() => setMenu(null)}
        />
      ) : null}
    </>
  );
}

/** Suggested with how it was found, or the steps offered, with Confirm and Not a sequence; nothing for a confirmed one with none offered. */
function SequenceAnswers({ sequence }: SequenceAnswersProps): JSX.Element | null {
  const suggested = sequence.state === "suggested";
  const offered = sequence.steps.filter((st) => st.offered).length;
  if (!suggested && offered === 0) return null;
  return (
    <>
      <span title={foundByText(sequence)}>
        <Status tone="warn">{suggested ? t("sequence.suggested") : t("sequence.offered", { count: offered })}</Status>
      </span>
      <div class="viewer__actions">
        <Button size="sm" variant="primary" onClick={() => void seq.confirm()}>
          {t("sequence.confirm")}
        </Button>
        {suggested ? (
          <Button size="sm" onClick={() => void seq.notSequence()}>
            {t("sequence.not")}
          </Button>
        ) : null}
      </div>
    </>
  );
}

/** The sequence of the picture shown, a part that folds; nothing for a picture in none. */
export function ViewerSequence({ id }: ViewerSequenceProps): JSX.Element | null {
  const sequence = seq.shown.value;
  const at = sequence?.steps.findIndex((st) => st.row.id === id) ?? -1;
  if (!sequence || at < 0) return null;
  return (
    <Disclosure
      title={t("sequence.title")}
      meta={sequence.name}
      open={meta.isOpen("sequence")}
      onToggle={(open) => meta.setOpen("sequence", open)}
      summary={t("sequence.summary", { name: sequence.name, step: at + 1, steps: sequence.steps.length })}
    >
      <SequenceAnswers sequence={sequence} />
      <SequenceSteps sequence={sequence} id={id} />
    </Disclosure>
  );
}
