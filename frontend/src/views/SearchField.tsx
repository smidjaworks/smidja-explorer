// The search field of the toolbar (board 37): the chips of the search,
// the text typed, the error for a name the library lacks, and while a tag
// term or plain text is typed the list under it: the tags, the text, and
// the text as a sentence (board 73), also Shift+Enter (board 182); while color: is typed, the recent
// colours and the way to the picker (board 78); while a size key is
// typed, its values and the way to the popover (board 114); last, while words are
// typed, "Search in the descriptions" (board 96). Escape empties it and
// leaves it.

import type { ComponentChildren, JSX, RefObject } from "preact";
import { useRef, useState } from "preact/hooks";
import { listsCollection } from "../filter";
import { formatNumber, t } from "../i18n";
import { enabled, run } from "../commands";
import { hintOf } from "../commandtext";
import { commandFor } from "../keymap";
import * as outside from "../outside";
import * as field from "../searchfield";
import { personHint } from "../personsearch";
import type { SearchTerm, SizeTyping, Suggestion } from "../searchterms";
import { isPixelKey, readSize } from "../sizes";
import { asSentence, chipVariant, lastToken } from "../searchterms";
import * as ask from "../describeask";
import * as s from "../state";
import * as filtering from "../filtering";
import { openDescriptions } from "../tabs";
import { Chip, Field, Floating, Menu, useDrop, type MenuEntry } from "../ui";
import { cx } from "../ui/cx";
import { useFoot } from "./fieldFoot";
import { outsideDrop, searchDrop } from "./ImageSearch";
import { kindName } from "./kindText";
import { takeFocus } from "../ui/focus";
import { keepComposing } from "../ui/keys";

export interface SearchFieldProps {
  /** The chips of filters picked elsewhere: the missing files, the sidebar's site, batch and tags. */
  children?: ComponentChildren;
}

export interface TermChipProps {
  term: SearchTerm;
}

/** What a person's chip adds (board 159): its kind, and while the person is found by face, the tooltip that says so. */
function personChip(term: SearchTerm, name: string): { kind?: string; title?: string } {
  if (term.key !== "person") return {};
  const byFace = field.searchedByFace(term);
  return { kind: kindName("person"), ...(byFace ? { title: t("person.chip.title", { name }) } : {}) };
}

/** One chip of the search: a tag, crossed out when the files must not have it; a person with its kind; a site; a batch; a colour with its swatch. */
function TermChip({ term }: TermChipProps): JSX.Element {
  const name = field.chipName(term);
  return (
    <Chip
      variant={chipVariant(term)}
      {...personChip(term, name)}
      {...(term.key === "color" ? { swatch: term.value } : {})}
      onRemove={() => field.removeTerm(term)}
      removeLabel={t("search.chip.remove", { name })}
    >
      {name}
    </Chip>
  );
}

/** What a line of the list stands for: a tag offered, by its place in the list, the text as it is, the text as a sentence, a recent colour, the picker, a size's value, or the size popover. */
type Line = number | "text" | "sentence" | "descriptions" | "pick" | "pickSize" | `#${string}` | `size:${string}`;

/** A line for a tag: as it would be typed, with its kind or the other name that found it, and how many files carry it; a person, how many are tagged and how many more were found by face (board 159). */
function suggestionLine(sug: Suggestion, at: number): MenuEntry<Line> {
  const count = formatNumber(sug.tag.count);
  const kind = kindName(sug.tag.type);
  return {
    value: at,
    label: sug.label,
    hint: sug.alias
      ? t("search.suggest.alias", { alias: sug.alias, count })
      : (personHint(sug.tag, kind) ?? t("tags.kindAndCount", { kind, count })),
  };
}

/** The line that searches by what the pictures show: disabled, with the reason, while no model reads a sentence. */
function sentenceLine(text: string): MenuEntry<Line> {
  if (!field.sentenceReady()) {
    return {
      value: "sentence",
      label: t("search.suggest.sentenceOff"),
      reason: t("search.suggest.needsModel"),
      disabled: true,
    };
  }
  return {
    value: "sentence",
    label: t("search.suggest.sentence", { text: asSentence(text) }),
    hint: hintOf("searchField", "sentence") ?? "",
  };
}

/** "Search in the descriptions" (board 96), while a description model is in use. */
const descriptionsLine = (): MenuEntry<Line>[] =>
  ask.inUse() ? [{ value: "descriptions", label: t("search.suggest.descriptions") }] : [];

/** The list under the field: the tags found, the line that searches the text as typed, the descriptions' tab, and last the text as a sentence. */
function lines(found: readonly Suggestion[], text: string, sentence: boolean): MenuEntry<Line>[] {
  return [
    ...found.map(suggestionLine),
    ...(found.length > 0 ? ["-" as const] : []),
    { value: "text", label: t("search.suggest.text", { text: lastToken(text) }), hint: t("search.suggest.enter") },
    ...(sentence ? [...descriptionsLine(), sentenceLine(text)] : []),
  ];
}

/** The list while color: is typed: the recent colours that fit, each a swatch with its code, then the way to the picker. */
function colourLines(recent: readonly string[]): MenuEntry<Line>[] {
  const hexLine = (hex: string): MenuEntry<Line> => ({
    value: `#${hex.slice(1)}`,
    label: hex,
    swatch: hex,
    hint: t("colour.suggest.recent"),
  });
  return [
    ...recent.map(hexLine),
    ...(recent.length > 0 ? ["-" as const] : []),
    { value: "pick", label: t("colour.suggest.pick") },
  ];
}

/** What a value offered after a size key means, in words: "At least 1,920", "Wider than tall"; none for most ratios. */
function sizeHint(typing: SizeTyping, value: string): string | undefined {
  if (typing.key === "orientation") {
    if (value === "landscape" || value === "portrait" || value === "square") return t(`size.hint.${value}`);
    return undefined;
  }
  if (typing.key === "ratio") return value === "1:1" ? t("size.hint.ratioSquare") : undefined;
  const read = readSize(typing.key, value);
  if (read?.form === "atLeast") return t("size.hint.atLeast", { n: Number(read.from) });
  return read?.form === "under" ? t("size.hint.under", { n: Number(read.from) }) : undefined;
}

/** The list while a size key is typed (board 114): its values as they would be typed; then "Pick a size…" after a key of pixels, the text as typed after the others. */
function sizeLines(typing: SizeTyping, text: string): MenuEntry<Line>[] {
  const valueLine = (value: string): MenuEntry<Line> => {
    const hint = sizeHint(typing, value);
    const label = `${typing.negated ? "-" : ""}${typing.key}:${value}`;
    return { value: `size:${value}`, label, ...(hint === undefined ? {} : { hint }) };
  };
  const last: MenuEntry<Line> = isPixelKey(typing.key)
    ? { value: "pickSize", label: t("size.suggest.pick") }
    : { value: "text", label: t("search.suggest.text", { text: lastToken(text) }), hint: t("search.suggest.enter") };
  return [...typing.choices.map(valueLine), ...(typing.choices.length > 0 ? ["-" as const] : []), last];
}

/** A line of the list picked: a tag, a sentence, a recent colour, the picker, a size's value or its popover, or the text as typed. */
function chooseLine(line: Line, found: readonly Suggestion[], typing: SizeTyping | undefined): void {
  const sug = typeof line === "number" ? found[line] : undefined;
  if (typeof line === "string" && line.startsWith("size:") && typing) field.pickSize(typing, line.slice(5));
  else if (line === "pickSize") field.openSizePicker();
  else if (sug) field.pickSuggestion(sug);
  else if (line === "sentence") field.pickSentence();
  else if (line === "descriptions") openDescriptions(filtering.filter.value.text.trim());
  else if (line === "pick") field.openColourPicker();
  else if (typeof line === "string" && line.startsWith("#")) field.pickRecentColour(line);
  else field.enter();
}

/** The keys of the field: Enter makes a chip or searches now; Shift+Enter searches by what the pictures show (board 182); Escape empties the text, and leaves the field when it is empty, the chips kept; Backspace in it empty takes a chip out, once a press; Down goes into the list. */
function onKey(event: KeyboardEvent, box: HTMLElement | null): void {
  if (!(event.target instanceof HTMLInputElement)) return;
  if (commandFor("searchField", event) === "sentence") {
    event.preventDefault();
    run("searchField", "sentence");
  } else if (event.key === "Enter") {
    event.preventDefault();
    field.enter();
  } else if (event.key === "Escape") {
    event.preventDefault();
    if (event.target.value === "") event.target.blur();
    else field.clearText();
  } else if (event.key === "Backspace" && event.target.value === "" && !event.repeat) {
    field.removeLastTerm();
  } else if (event.key === "ArrowDown") {
    takeFocus(box?.querySelector<HTMLElement>('.ap-menu [tabindex="0"]'));
  }
}

/** Whether a key leaves the list: Enter and Escape; Shift+Enter only when it searches, so with no model the list stays open on its greyed line. */
function endsTyping(event: KeyboardEvent): boolean {
  if (commandFor("searchField", event) === "sentence") return enabled("searchField", "sentence");
  return event.key === "Enter" || event.key === "Escape";
}

/** A paste in the field: a picture searches with it (board 72); text is typed as text. */
function onPaste(event: ClipboardEvent): void {
  const data = event.clipboardData;
  if (!data || data.types.includes("text/plain")) return;
  const picture = Array.from(data.items).some((item) => item.kind === "file" && item.type.startsWith("image/"));
  if (!picture) return;
  event.preventDefault();
  void outside.paste();
}

/** The error under the field, in a library folder, while the search names something the library lacks or a sentence no model reads; else the hint of a long sentence. Outside the library, a color: typed is an error: palettes are kept for library files only. */
function belowOf(library: boolean): { error?: string; hint?: string } {
  if (!library) {
    const error = field.libraryOnlyError();
    return error === undefined ? {} : { error };
  }
  const error = field.unknownText(s.searched.value.search);
  if (error !== undefined) return { error };
  const hint = field.sentenceHint(s.searched.value.search);
  return hint === undefined ? {} : { hint };
}

/** The field's example text: a collection's, the library's, or the name filter's. */
function placeholderKey(library: boolean): "collection.search" | "search.placeholder" | "toolbar.filter.placeholder" {
  if (listsCollection(filtering.filter.value)) return "collection.search";
  return library ? "search.placeholder" : "toolbar.filter.placeholder";
}

export interface SuggestMenuProps {
  box: RefObject<HTMLDivElement | null>;
  /** Something is typed in the field now: the recent colours and the sentence line are offered only then. */
  typing: boolean;
  /** A line was chosen, or the list was left: typing is over. */
  onDone: () => void;
}

/** The list's name and lines: the size's while a size key is typed, the colours' while color: is, else the tags' and the text's. */
function listOf(
  sizing: SizeTyping | undefined,
  recent: readonly string[] | undefined,
  found: readonly Suggestion[],
  sentence: boolean,
): { label: string; items: MenuEntry<Line>[] } {
  const text = filtering.filter.value.text;
  if (sizing) {
    const label = t(sizing.key === "orientation" ? "size.suggest.orientations" : "size.suggest.label");
    return { label, items: sizeLines(sizing, text) };
  }
  if (recent !== undefined) return { label: t("colour.suggest.label"), items: colourLines(recent) };
  return { label: t("search.suggest.label"), items: lines(found, text, sentence) };
}

/** The list under the field while a tag term, plain text, a colour or a size key is typed; a line chosen goes back to the field, the pickers aside. */
function SuggestMenu({ box, typing, onDone }: SuggestMenuProps): JSX.Element | null {
  const foot = useFoot(box);
  const found = field.suggestions();
  const sizing = typing ? field.sizeSuggestions() : undefined;
  const recent = typing ? field.colourSuggestions() : undefined;
  const sentence = typing && field.offersSentence();
  const input = (): HTMLInputElement | null => box.current?.querySelector("input") ?? null;
  if (sizing === undefined && recent === undefined && found.length === 0 && !sentence) return null;
  const choose = (line: Line): void => {
    chooseLine(line, found, sizing);
    onDone();
    if (line !== "pick" && line !== "pickSize") takeFocus(input());
  };
  const list = listOf(sizing, recent, found, sentence);
  return (
    <Floating at={foot.at} width={foot.width} onClose={onDone} passThrough>
      <Menu aria-label={list.label} items={list.items} onSelect={choose} onClose={() => takeFocus(input())} />
    </Floating>
  );
}

/**
 * The search field: chips, the text, the error or hint under it, and the list while a tag term or plain text is
 * typed. While files are held over it the error or hint is left out (board 101, Q10): the label by the pointer says
 * what the drop does, and the outline runs where the message would float.
 */
export function SearchField({ children }: SearchFieldProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const drop = useDrop<HTMLDivElement>(searchDrop());
  const [typing, setTyping] = useState<boolean>(false);
  const f = filtering.filter.value;
  const library = field.inLibrary();
  const type = (text: string): void => {
    setTyping(true);
    field.typeText(text);
  };
  const leave = (event: FocusEvent): void => {
    if (!(event.relatedTarget instanceof Node && box.current?.contains(event.relatedTarget))) setTyping(false);
  };
  return (
    <div
      class={outsideDrop(cx("search-field", drop.classes))}
      ref={(el: HTMLDivElement | null) => {
        box.current = el;
        drop.ref.current = el;
      }}
      onFocusOut={leave}
      onKeyDown={(e) => {
        if (keepComposing(e)) return;
        if (endsTyping(e)) setTyping(false);
        onKey(e, box.current);
      }}
      onPaste={onPaste}
      {...drop.attributes}
      {...drop.handlers}
    >
      <Field
        search
        aria-label={t(library ? "search.label" : "toolbar.filter.label")}
        placeholder={t(placeholderKey(library))}
        keyHint={hintOf("browser", "filter") ?? ""}
        spellcheck={false}
        value={f.text}
        below="float"
        {...(drop.over ? {} : belowOf(library))}
        onChange={type}
      >
        {children}
        {f.terms.map((term) => (
          <TermChip key={`${term.negated ? "-" : ""}${term.key}:${term.value}`} term={term} />
        ))}
      </Field>
      <SuggestMenu box={box} typing={typing} onDone={() => setTyping(false)} />
    </div>
  );
}
