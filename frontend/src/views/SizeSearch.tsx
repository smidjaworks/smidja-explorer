// Search by a picture's size (board 114): the plain dimensions button after
// the colour search, pressed while a size term is in the line, and its
// popover: the orientation, at least and at most for the width, the height
// and the longer side, the ratio from a menu, the note and "Clear the
// sizes". Each control writes one term into the line at once; the popover
// reads the line back.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import { t } from "../i18n";
import * as field from "../searchfield";
import * as sz from "../sizes";
import * as sizes from "../sizesearch";
import {
  Button,
  COLUMN_LG,
  Field,
  Heading,
  MenuButton,
  Popover,
  SegmentedControl,
  type MenuEntry,
  type Point,
} from "../ui";
import { keepComposing } from "../ui/keys";

/** The orientation's choices: Any, then the three. */
type OrientationChoice = sz.Orientation | "any";

/** The segmented control's options, named. */
const orientationOptions = (): { value: OrientationChoice; label: string }[] => [
  { value: "any", label: t("size.orientation.any") },
  ...sz.ORIENTATIONS.map((o) => ({ value: o, label: t(`size.orientation.${o}`) })),
];

/** The orientation the line asks for, picked in the segmented control. */
function OrientationPart(): JSX.Element {
  const now = sizes.orientation() ?? "any";
  return (
    <div class="size-search__part">
      <Heading level={4} title={t("size.orientation")} />
      <SegmentedControl
        aria-label={t("size.orientation")}
        options={orientationOptions()}
        value={now}
        fill
        onChange={(v) => sizes.setOrientation(v === "any" ? undefined : v)}
      />
    </div>
  );
}

export interface PixelRowProps {
  sizeKey: sz.PixelKey;
}

/** One key of pixels: its name and the at least and at most fields; a field searches when it is left or on Enter. */
function PixelRow({ sizeKey }: PixelRowProps): JSX.Element {
  const line = sizes.range(sizeKey);
  const [typed, setTyped] = useState<sz.PixelRange>(line);
  useEffect(() => setTyped({ min: line.min, max: line.max }), [line.min, line.max]);
  const commit = (): void => {
    if (typed.min !== line.min || typed.max !== line.max) sizes.setRange(sizeKey, typed);
  };
  return (
    <div
      class="size-search__row"
      onFocusOut={commit}
      onKeyDown={(e) => {
        if (!keepComposing(e) && e.key === "Enter") commit();
      }}
    >
      <span>{t(`size.row.${sizeKey}`)}</span>
      <Field
        aria-label={t(`size.min.${sizeKey}`)}
        placeholder={t("size.atLeast")}
        value={typed.min}
        spellcheck={false}
        onChange={(min) => setTyped({ ...typed, min })}
      />
      <Field
        aria-label={t(`size.max.${sizeKey}`)}
        placeholder={t("size.atMost")}
        value={typed.max}
        spellcheck={false}
        onChange={(max) => setTyped({ ...typed, max })}
      />
    </div>
  );
}

/** What the ratio's menu holds: Any, the wide ratios, the tall ones, and Another ratio…. */
type RatioChoice = string;
const ANY = "any";
const OTHER = "other";

/** The ratio's menu, the one in the line ticked. */
function ratioItems(now: string | undefined): MenuEntry<RatioChoice>[] {
  const line = (r: string): MenuEntry<RatioChoice> => ({
    value: r,
    label: r,
    checked: now === r,
    ...(r === "1:1" ? { hint: t("size.hint.ratioSquare") } : {}),
  });
  const [square, ...rest] = sz.RATIOS;
  const wide = rest.slice(0, 4);
  const tall = rest.slice(4);
  return [
    { value: ANY, label: t("size.ratio.any"), checked: now === undefined },
    "-",
    ...(square === undefined ? [] : [line(square)]),
    ...wide.map(line),
    "-",
    ...tall.map(line),
    "-",
    { value: OTHER, label: t("size.ratio.other") },
  ];
}

/** The ratio, from the menu of the usual ones; "Another ratio…" puts ratio: in the field to type one. */
function RatioPart(): JSX.Element {
  const now = sizes.ratio();
  const pick = (v: RatioChoice): void => {
    if (v === OTHER) sizes.typeRatio();
    else sizes.setRatio(v === ANY ? undefined : v);
  };
  return (
    <div class="size-search__part">
      <Heading level={4} title={t("size.ratio")} />
      <div>
        <MenuButton
          label={t("size.ratio")}
          value={now ?? t("size.ratio.any")}
          items={ratioItems(now)}
          aria-label={t("size.ratio")}
          onSelect={pick}
        />
      </div>
    </div>
  );
}

export interface SizePopoverProps {
  at: Point;
}

/** The popover: what the button opens; it stays open until Escape or a press outside. */
function SizePopover({ at }: SizePopoverProps): JSX.Element {
  return (
    <Popover
      at={at}
      width={COLUMN_LG}
      title={t("size.popover.title")}
      closeLabel={t("size.popover.close")}
      autoFocus
      onClose={() => (sizes.popover.value = null)}
    >
      <div class="size-search">
        <OrientationPart />
        <div class="size-search__part">
          <Heading level={4} title={t("size.pixels")} />
          <div class="size-search__rows">
            {sz.PIXEL_KEYS.map((k) => (
              <PixelRow key={k} sizeKey={k} />
            ))}
          </div>
        </div>
        <RatioPart />
        <span class="size-search__note">{t("size.note")}</span>
        <div>
          <Button size="sm" variant="plain" disabled={!sizes.any()} onClick={sizes.clear}>
            {t("size.clear")}
          </Button>
        </div>
      </div>
    </Popover>
  );
}

/** The button after the colour search: opens the popover; disabled outside the library, with the reason. */
export function SizeSearchButton(): JSX.Element {
  const library = field.inLibrary();
  const at = sizes.popover.value;
  const toggle = (): void => {
    if (at) sizes.popover.value = null;
    else sizes.open();
  };
  return (
    <span class="toolbar__image" ref={sizes.setAnchor}>
      <Button
        variant="plain"
        icon="dimensions"
        iconOnly
        pressed={library && sizes.any()}
        disabled={!library}
        reason={t("size.libraryOnly")}
        aria-label={t("size.button")}
        title={t("size.button")}
        onClick={toggle}
      />
      {at && library ? <SizePopover at={at} /> : null}
    </span>
  );
}
