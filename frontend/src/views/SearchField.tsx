// The search field of the toolbar (board 37): the chips of the search,
// the text typed, the error for a name the library lacks, and while a tag
// term is typed the list of tags under it. Escape empties it and leaves it.

import type { ComponentChildren, JSX } from "preact";
import { useRef } from "preact/hooks";
import * as drag from "../dragging";
import { listsCollection } from "../filter";
import { formatNumber, t } from "../i18n";
import * as outside from "../outside";
import * as field from "../searchfield";
import type { SearchTerm, Suggestion } from "../searchterms";
import { chipVariant, lastToken } from "../searchterms";
import * as s from "../state";
import { Chip, Field, Menu, type MenuEntry } from "../ui";
import { searchDropHandlers } from "./ImageSearch";
import { kindName } from "./kindText";

export interface SearchFieldProps {
  /** The chips of filters picked elsewhere: the missing files, the sidebar's site, batch and tags. */
  children?: ComponentChildren;
}

export interface TermChipProps {
  term: SearchTerm;
}

/** One chip of the search: a tag, crossed out when the files must not have it; a site; a batch. */
function TermChip({ term }: TermChipProps): JSX.Element {
  const name = field.chipName(term);
  return (
    <Chip
      variant={chipVariant(term)}
      onRemove={() => field.removeTerm(term)}
      removeLabel={t("search.chip.remove", { name })}
    >
      {name}
    </Chip>
  );
}

/** What a line of the list stands for: a tag offered, by its place in the list, or the text as it is. */
type Line = number | "text";

/** A line for a tag: as it would be typed, with its kind or the other name that found it, and how many files carry it. */
function suggestionLine(sug: Suggestion, at: number): MenuEntry<Line> {
  const count = formatNumber(sug.tag.count);
  return {
    value: at,
    label: sug.label,
    hint: sug.alias
      ? t("search.suggest.alias", { alias: sug.alias, count })
      : t("tags.kindAndCount", { kind: kindName(sug.tag.type), count }),
  };
}

/** The list under the field: the tags found, then the line that searches the text as typed. */
function lines(found: readonly Suggestion[], text: string): MenuEntry<Line>[] {
  return [
    ...found.map(suggestionLine),
    "-",
    { value: "text", label: t("search.suggest.text", { text: lastToken(text) }), hint: t("search.suggest.enter") },
  ];
}

/** The keys of the field: Enter makes a chip or searches now, Escape empties, Backspace in it empty takes a chip out, Down goes into the list. */
function onKey(event: KeyboardEvent, box: HTMLElement | null): void {
  if (!(event.target instanceof HTMLInputElement)) return;
  if (event.key === "Enter") {
    event.preventDefault();
    field.enter();
  } else if (event.key === "Escape") {
    event.preventDefault();
    field.clearSearch();
    event.target.blur();
  } else if (event.key === "Backspace" && event.target.value === "") {
    field.removeLastTerm();
  } else if (event.key === "ArrowDown") {
    box?.querySelector<HTMLElement>('.ap-menu [tabindex="0"]')?.focus();
  }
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

/** The error under the field, in a library folder, while the search names something the library lacks. */
function errorOf(library: boolean): { error?: string } {
  const error = library ? field.unknownText(s.searched.value.search) : undefined;
  return error === undefined ? {} : { error };
}

/** The field's example text: a collection's, the library's, or the name filter's. */
function placeholderKey(library: boolean): "collection.search" | "search.placeholder" | "toolbar.filter.placeholder" {
  if (listsCollection(s.filter.value)) return "collection.search";
  return library ? "search.placeholder" : "toolbar.filter.placeholder";
}

/** The search field: chips, the text, the error under it, and the list of tags while a tag term is typed. */
export function SearchField({ children }: SearchFieldProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const f = s.filter.value;
  const library = field.inLibrary();
  const found = field.suggestions();
  const input = (): HTMLInputElement | null => box.current?.querySelector("input") ?? null;
  const choose = (line: Line): void => {
    const sug = line === "text" ? undefined : found[line];
    if (sug) field.pickSuggestion(sug);
    else field.enter();
    input()?.focus();
  };
  return (
    <div
      class="search-field"
      ref={box}
      onKeyDown={(e) => onKey(e, box.current)}
      onPaste={onPaste}
      {...drag.searchDropTarget}
      {...searchDropHandlers()}
    >
      <Field
        search
        aria-label={t(library ? "search.label" : "toolbar.filter.label")}
        placeholder={t(placeholderKey(library))}
        keyHint={t("key.filter")}
        spellcheck={false}
        value={f.text}
        {...errorOf(library)}
        onChange={field.typeText}
      >
        {children}
        {f.terms.map((term) => (
          <TermChip key={`${term.negated ? "-" : ""}${term.key}:${term.value}`} term={term} />
        ))}
      </Field>
      {found.length > 0 ? (
        <Menu
          aria-label={t("search.suggest.label")}
          items={lines(found, f.text)}
          onSelect={choose}
          onClose={() => input()?.focus()}
        />
      ) : null}
    </div>
  );
}
