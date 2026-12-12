// The suggestion chosen on the Sequences tab (design board 125): the
// question as its heading, the facts (the folder, what found it, how sure),
// the steps as tiles in their order with each one's role, the × in a
// tile's corner being "Not a step of this", and at the foot the answers,
// Open as film, Not a sequence, Confirm sequence, and the keys. A click on a step puts
// the keys on it; a double click opens the film there. The steps are a
// listbox: Tab reaches the step under the keys, the arrows move it, and
// the focus follows while it is among the steps.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type * as api from "../api";
import { formatList, t, textFor } from "../i18n";
import type { CommandId } from "../commands";
import { hintPartsOf, titleOf } from "../commandtext";
import { pictureProps } from "../picture";
import * as sl from "../seqlist";
import * as sq from "../sequences";
import * as tiles from "../tilesize";
import { Button, GridTile, Heading, KeyHints, PropertyList, type PropertyItem } from "../ui";
import * as v from "../viewer";
import { roleText } from "./ViewerSequence";
import { nameAlone } from "../gridspacing";
import { takeFocus } from "../ui/focus";

export interface ChosenPanelProps {
  suggestion: api.SuggestedSequence;
}

/** How sure, in a word. */
export const sureText = (sure: api.Sure): string => t(`sequences.sure.${sure}`);

/** Opens the film of the suggestion shown, on the step under the keys (board 124). */
export function openFilmAt(): void {
  const g = sl.current();
  if (g) void v.openFilm(sl.keyOf(g), sl.cursorStep(g));
}

/** The suggestion chosen: the question, its facts and steps, which alone scroll, and at the foot the answers and the keys. */
export function ChosenPanel({ suggestion }: ChosenPanelProps): JSX.Element {
  const seq = suggestion.sequence;
  const title = t("sequences.chosen.title", { name: seq.name });
  return (
    <section class="panel tool__main dupes__group" aria-label={title}>
      <Heading title={title} action={t("sequences.rename.action")} onAction={() => sq.askRename(seq.id, seq.name)}>
        {t(suggestion.sure === "maybe" ? "sequences.chosen.bodyMaybe" : "sequences.chosen.body", {
          count: seq.steps.length,
        })}
      </Heading>
      <div class="dupes__scroll">
        <PropertyList items={facts(suggestion)} />
        <div
          class="seqs__steps"
          style={`--tile: ${tiles.size.value}px`}
          role="listbox"
          aria-label={t("sequence.steps")}
        >
          {seq.steps.map((st) => (
            <StepTile key={st.row.id} suggestion={suggestion} step={st} />
          ))}
        </div>
      </div>
      <Answers count={seq.steps.length} files={seq.steps.map((st) => st.row.id)} />
      <StepKeys />
    </section>
  );
}

/** The folder, what found it, how sure. */
function facts(g: api.SuggestedSequence): PropertyItem[] {
  const signals = g.sequence.foundBy.map((s) => textFor(`sequence.signal.${s}`) ?? s);
  return [
    { label: t("sequences.fact.folder"), value: g.folder, mono: true },
    { label: t("sequences.fact.foundBy"), value: formatList(signals) },
    { label: t("sequences.fact.sure"), value: sureText(g.sure) },
  ];
}

export interface StepTileProps {
  suggestion: api.SuggestedSequence;
  step: api.SequenceStep;
}

/** A step's box, which takes the focus when the keys come to it while the focus is on another step. */
function useFollowedFocus(under: boolean) {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = box.current;
    const list = el?.parentElement;
    if (under && el && list?.contains(document.activeElement) === true && document.activeElement !== el) takeFocus(el);
  }, [under]);
  return box;
}

/** A step's lines under its picture: the name and its role, or in Compact the name alone with the role in the tooltip (tile-lines, board 154). */
function stepLines(name: string, role: string): { name: string; label?: string; title: string } {
  if (role === "") return { name, title: name };
  return nameAlone() ? { name, title: t("sequence.step.tip", { name, role }) } : { name, label: role, title: name };
}

/** One step: its picture, name and role; the keys' ring when under them; the × in its corner takes it out. */
function StepTile({ suggestion, step }: StepTileProps): JSX.Element {
  const id = step.row.id;
  const under = id === sl.cursorStep(suggestion);
  const height = tiles.size.value;
  const remove = (
    <Button
      variant="plain"
      size="xs"
      icon="close"
      iconOnly
      aria-label={t("sequence.menu.notStep")}
      title={titleOf("sequences", "notStep")}
      onClick={() => void sl.notStep(id)}
    />
  );
  const box = useFollowedFocus(under);
  return (
    <div
      ref={box}
      class={`seqs__step ap-ring-inset${under ? " is-focus" : ""}`}
      role="option"
      aria-selected={under}
      aria-label={step.row.name}
      tabIndex={under ? 0 : -1}
      onFocus={() => (sl.cursor.value = id)}
      onClick={() => (sl.cursor.value = id)}
    >
      <GridTile
        height={height}
        {...pictureProps(step.row, tiles.wantsLargeAt(height))}
        {...stepLines(step.row.name, sq.roleOf(step.role) === "" ? "" : roleText(step.role))}
        corner={remove}
        cornerShown={under}
        onDblClick={() => void v.openFilm(sl.keyOf(suggestion), id)}
      />
    </div>
  );
}

/** The key of a command of the tab, as the strip draws it. */
const key = (id: CommandId<"sequences">): string[] => hintPartsOf("sequences", id);

/** The keys of the tab (board 125), from the bindings of its commands. */
function StepKeys(): JSX.Element {
  const items = [
    { keys: [...key("previous"), ...key("next")], text: t("sequences.keys.choose") },
    { keys: [...key("previousStep"), ...key("nextStep")], text: t("sequences.keys.step") },
    { keys: key("confirm"), text: t("sequences.keys.confirm") },
    { keys: key("reject"), text: t("sequences.keys.reject") },
    { keys: key("notStep"), text: t("sequences.keys.notStep") },
    { keys: key("open"), text: t("sequences.keys.film") },
    { keys: hintPartsOf("tabs", "edit.undo"), text: t("sequences.keys.undo") },
  ];
  return <KeyHints items={items} aria-label={t("sequences.keys.label")} />;
}

export interface AnswersProps {
  /** How many steps the suggestion has. */
  count: number;
  /** Its steps' files in order, for Why this? (board 127). */
  files: readonly number[];
}

/** What the answers do, then Why this?, Open as film, Not a sequence and Confirm sequence. */
function Answers({ count, files }: AnswersProps): JSX.Element {
  return (
    <div class="dupes__actions">
      <span class="hint dupes__footer">{t("sequences.footer", { count })}</span>
      <Button onClick={() => sq.explain(files)}>{t("sequences.explain.why")}</Button>
      <Button icon="film" onClick={openFilmAt}>
        {t("sequences.openFilm")}
      </Button>
      <Button onClick={() => void sl.reject()}>{t("sequence.not")}</Button>
      <Button variant="primary" onClick={() => void sl.confirm()}>
        {t("sequence.film.confirm")}
      </Button>
    </div>
  );
}
