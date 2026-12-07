// The viewer's Sequence (board 117): a part of the panel like every other
// (board 88), drawn only for a picture in a sequence; folded, it says which
// step this is. A suggested sequence says so, with how it was found after
// it, and offers Confirm and Not a
// sequence; a confirmed one with steps offered to it offers Confirm; any
// offers Add a picture… (board 124). The
// steps are a ReorderList in their order, each one's note its role, the
// one shown current: a press shows it, a drag or Ctrl+Shift+Up and Down
// moves it, and its menu opens it, gives its role, moves it or takes it
// out with "Not a step of this". Each change is one step of undo.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import * as api from "../api";
import { handle, run, type CommandId } from "../commands";
import { formatList, t, textFor } from "../i18n";
import * as meta from "../metadata";
import * as mf from "../metafiles";
import * as seq from "../sequences";
import { Button, Disclosure, ReorderList, Status, pointOf, type MenuEntry, type Point, type ReorderItem } from "../ui";
import * as v from "../viewer";
import { commandItem } from "./commandLines";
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

/** How the sequence was found, after its Status. */
export function foundByText(sequence: api.Sequence): string {
  if (sequence.foundBy.includes("owner")) return t("sequence.foundBy.owner");
  const signals = sequence.foundBy.map((s) => textFor(`sequence.signal.${s}`) ?? s);
  return t("sequence.foundBy", { signals: formatList(signals) });
}

/** What a step's menu runs: a command of the registry, or a role. */
type StepCommand = CommandId<"sequenceStep"> | `role.${api.StepRole}`;

/** Where the step of a file is in its sequence. */
const placeOf = (file: number): number => seq.shown.value?.steps.findIndex((st) => st.row.id === file) ?? -1;

handle("sequenceStep", {
  open: (file) => v.showFileOf(file),
  earlier: { run: (file) => void seq.moveBy(file, -1), enabled: (file) => placeOf(file) > 0 },
  later: {
    run: (file) => void seq.moveBy(file, 1),
    enabled: (file) => placeOf(file) < (seq.shown.value?.steps.length ?? 0) - 1,
  },
  notStep: (file) => void seq.notStep(file),
});

const stepItems = (sequence: api.Sequence, file: number): MenuEntry<StepCommand>[] => {
  const role = seq.roleOf(sequence.steps.find((st) => st.row.id === file)?.role ?? "");
  return [
    commandItem("sequenceStep", "open", {}, file),
    {
      label: t("sequence.menu.role"),
      items: api.STEP_ROLES.map((r) => ({ value: `role.${r}` as const, label: roleText(r), checked: r === role })),
    },
    "-",
    commandItem("sequenceStep", "earlier", {}, file),
    commandItem("sequenceStep", "later", {}, file),
    "-",
    commandItem("sequenceStep", "notStep", { danger: true }, file),
  ];
};

/** Whether a choice of a step's menu is one of its roles. */
const isRole = (command: StepCommand): command is `role.${api.StepRole}` => command.startsWith("role.");

/** Runs a choice of a step's menu. */
function runStep(command: StepCommand, file: number): void {
  if (isRole(command)) void seq.setRole(file, seq.roleOf(command.slice("role.".length)));
  else run("sequenceStep", command, file);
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

/** Whether the sequence waits for an answer: suggested, or with steps offered to it. */
const offeredOf = (sequence: api.Sequence): number => sequence.steps.filter((st) => st.offered).length;
export const waits = (sequence: api.Sequence): boolean => sequence.state === "suggested" || offeredOf(sequence) > 0;

/** Suggested, or how many steps are offered, with how it was found; nothing for a confirmed one with none offered. */
function SequenceState({ sequence }: SequenceAnswersProps): JSX.Element | null {
  if (!waits(sequence)) return null;
  const said =
    sequence.state === "suggested" ? t("sequence.suggested") : t("sequence.offered", { count: offeredOf(sequence) });
  return (
    <Status tone="idle" detail={foundByText(sequence)}>
      {said}
    </Status>
  );
}

/** Confirm, and Not a sequence for a suggested one, while it waits for an answer; then Add a picture… (board 124). */
function SequenceAnswers({ sequence }: SequenceAnswersProps): JSX.Element {
  const waiting = waits(sequence);
  return (
    <div class="viewer__actions">
      {waiting ? (
        <Button size="sm" variant="primary" onClick={() => void seq.confirm()}>
          {t("sequence.confirm")}
        </Button>
      ) : null}
      {waiting && sequence.state === "suggested" ? (
        <Button size="sm" onClick={() => void seq.notSequence()}>
          {t("sequence.not")}
        </Button>
      ) : null}
      <Button size="sm" icon="plus" onClick={() => seq.askPick(sequence.id, sequence.name)}>
        {t("sequence.add")}
      </Button>
    </div>
  );
}

/** "Write metadata files…" for a confirmed sequence (board 118, panel 1). */
function SequenceFiles({ sequence }: SequenceAnswersProps): JSX.Element | null {
  if (sequence.state !== "confirmed") return null;
  return (
    <div class="viewer__actions">
      <Button size="sm" onClick={() => mf.openSequence(sequence.id)}>
        {t("metafiles.menu")}
      </Button>
    </div>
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
      open={meta.isOpen("sequence")}
      onToggle={(open) => meta.setOpen("sequence", open)}
      summary={t("sequence.summary", { step: at + 1, steps: sequence.steps.length })}
    >
      <SequenceState sequence={sequence} />
      <SequenceSteps sequence={sequence} id={id} />
      <SequenceAnswers sequence={sequence} />
      <SequenceFiles sequence={sequence} />
    </Disclosure>
  );
}
