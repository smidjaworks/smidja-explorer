// Search by colour (board 78): the plain palette button after the search
// with an image, pressed while a colour is in the line, and its popover: 24
// fixed swatches (arrow keys move, Space or a press picks or unpicks at
// once), a hex code, the recent colours, the note and "Clear the colours".

import type { JSX } from "preact";
import { useRef, useState } from "preact/hooks";
import * as colours from "../colours";
import { t } from "../i18n";
import * as field from "../searchfield";
import { hexCode } from "../searchterms";
import { Button, COLUMN_LG, Field, Heading, Popover, Swatch, type Point } from "../ui";
import { takeFocus } from "../ui/focus";
import { keepComposing } from "../ui/keys";

/** What a press on a swatch does, in words. */
const pressText = (hex: string, on: boolean): string => t(on ? "colour.unpick" : "colour.pick", { hex });

export interface PresetGridProps {
  /** The colours in the line, ticked. */
  picked: readonly string[];
}

/** The 24 swatches, eight to a row; one of them takes Tab, the arrows move between them. */
function PresetGrid({ picked }: PresetGridProps): JSX.Element {
  const grid = useRef<HTMLDivElement>(null);
  const [at, setAt] = useState<number>(0);
  const move = (event: KeyboardEvent, from: number): void => {
    const next = colours.moveIn(from, event.key, colours.PRESETS.length);
    if (next === undefined) return;
    event.preventDefault();
    setAt(next);
    takeFocus(grid.current?.querySelectorAll<HTMLElement>(".ap-swatch")[next]);
  };
  return (
    <div class="colour-search__grid" role="group" aria-label={t("colour.grid")} ref={grid}>
      {colours.PRESETS.map((hex, i) => {
        const on = picked.includes(hex);
        return (
          <Swatch
            key={hex}
            color={hex}
            size="lg"
            selected={on}
            aria-label={hex}
            title={pressText(hex, on)}
            tabIndex={i === at ? 0 : -1}
            onClick={() => {
              setAt(i);
              colours.toggle(hex);
            }}
            onKeyDown={(e) => move(e, i)}
          />
        );
      })}
    </div>
  );
}

/** The hex code field: the small swatch shows the code as typed; Enter or Add puts it in the line. */
function HexField(): JSX.Element {
  const [text, setText] = useState<string>("");
  const hex = hexCode(text);
  const add = (): void => {
    if (colours.addTyped(text)) setText("");
  };
  return (
    <div class="colour-search__hex" onKeyDown={(e) => !keepComposing(e) && e.key === "Enter" && add()}>
      <Field label={t("colour.hex")} value={text} spellcheck={false} onChange={setText}>
        <Swatch {...(hex === undefined ? {} : { color: hex })} size="sm" />
      </Field>
      <Button disabled={hex === undefined} onClick={add}>
        {t("colour.hex.add")}
      </Button>
    </div>
  );
}

/** The recent colours, newest first, each a press that searches by it. */
function Recent(): JSX.Element | null {
  const recent = colours.recent();
  if (recent.length === 0) return null;
  const picked = colours.picked();
  return (
    <div class="colour-search__recent">
      <Heading level={4} title={t("colour.recent")} />
      <div class="colour-search__row">
        {recent.map((hex) => (
          <Swatch
            key={hex}
            color={hex}
            size="sm"
            label={hex}
            selected={picked.includes(hex)}
            title={pressText(hex, picked.includes(hex))}
            onClick={() => colours.toggle(hex)}
          />
        ))}
      </div>
    </div>
  );
}

export interface ColourPopoverProps {
  at: Point;
}

/** The picker: what the button opens; it stays open until Escape or a press outside. */
function ColourPopover({ at }: ColourPopoverProps): JSX.Element {
  const picked = colours.picked();
  return (
    <Popover
      at={at}
      width={COLUMN_LG}
      title={t("colour.popover.title")}
      closeLabel={t("colour.popover.close")}
      autoFocus
      onClose={() => (colours.popover.value = null)}
    >
      <div class="colour-search">
        <PresetGrid picked={picked} />
        <HexField />
        <Recent />
        <span class="colour-search__note">{t("colour.note")}</span>
        <div>
          <Button size="sm" variant="plain" disabled={!colours.any()} onClick={colours.clear}>
            {t("colour.clear")}
          </Button>
        </div>
      </div>
    </Popover>
  );
}

/** The button after the search with an image: opens the picker; disabled outside the library, with the reason. */
export function ColourSearchButton(): JSX.Element {
  const library = field.inLibrary();
  const at = colours.popover.value;
  const toggle = (): void => {
    if (at) colours.popover.value = null;
    else colours.open();
  };
  return (
    <span class="toolbar__image" ref={colours.setAnchor}>
      <Button
        variant="plain"
        icon="palette"
        iconOnly
        pressed={library && colours.picked().length > 0}
        disabled={!library}
        reason={t("colour.libraryOnly")}
        aria-label={t("colour.button")}
        title={t("colour.button")}
        onClick={toggle}
      />
      {at && library ? <ColourPopover at={at} /> : null}
    </span>
  );
}
