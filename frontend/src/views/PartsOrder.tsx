// The parts of something in the owner's order, as Settings › Viewer and
// Settings › Sidebar set them (boards 102 and 103): one ReorderList, each
// row's fold at its end as a small menu, its cross hiding it; under it the
// hidden ones, each ticked back to the end of the list. The only markup
// written here is layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import { Checkbox, Heading, MenuButton, ReorderList, type ReorderItem } from "../ui";

/** One part as the list shows it. */
export interface Part<K extends string> {
  readonly key: K;
  readonly label: string;
  /** When it shows only at times, in mute: Images; While a library folder is open. */
  readonly note?: string;
}

/** A part shown, with its fold. */
export interface ShownPart<K extends string> extends Part<K> {
  readonly open: boolean;
}

/** The two words of a fold's menu. */
export interface FoldWords {
  open: string;
  folded: string;
}

export interface PartsOrderProps<K extends string> {
  /** Names the list. */
  label: string;
  shown: readonly ShownPart<K>[];
  hidden: readonly Part<K>[];
  /** The menu's two choices: Open at first and Folded at first, or Open and Folded. */
  foldWords: FoldWords;
  /** Under the hidden ones, in mute: what ticking one does. */
  hiddenHint: string;
  /** A hidden part's own line, in mute after its box, such as what hiding To sort out costs. */
  hiddenNote?: (key: K) => string | undefined;
  /** A drag or Ctrl+Shift+Up and Down: the part goes to position `to` among those shown. */
  onMove: (key: K, to: number) => void;
  onFold: (key: K, open: boolean) => void;
  onHide: (key: K) => void;
  onShow: (key: K) => void;
}

type Fold = "open" | "folded";

export interface FoldMenuProps {
  name: string;
  open: boolean;
  words: FoldWords;
  onFold: (open: boolean) => void;
}

/** A row's fold at its end: the word now, a menu of the two, the current one ticked. */
function FoldMenu({ name, open, words, onFold }: FoldMenuProps): JSX.Element {
  return (
    <MenuButton<Fold>
      size="xs"
      variant="plain"
      label={open ? t("settings.fold.open") : t("settings.fold.folded")}
      aria-label={t("settings.fold.label", { name })}
      items={[
        { value: "open", label: words.open, checked: open },
        { value: "folded", label: words.folded, checked: !open },
      ]}
      onSelect={(v) => onFold(v === "open")}
    />
  );
}

export interface HiddenPartsProps<K extends string> {
  hidden: readonly Part<K>[];
  hint: string;
  note: ((key: K) => string | undefined) | undefined;
  onShow: (key: K) => void;
}

/** The hidden parts, each a box to tick it back; "None" while every part shows. */
function HiddenParts<K extends string>({ hidden, hint, note, onShow }: HiddenPartsProps<K>): JSX.Element {
  return (
    <>
      <Heading level={3} flush title={t("settings.parts.hidden")} />
      {hidden.length === 0 ? <span class="hint">{t("settings.parts.noneHidden")}</span> : null}
      {hidden.map((p) => (
        <span key={p.key} class="settings__hidden">
          <Checkbox checked={false} label={p.label} onChange={(on) => on && onShow(p.key)} />
          {note?.(p.key) ? <span class="hint">{note(p.key)}</span> : null}
        </span>
      ))}
      {hidden.length > 0 ? <span class="hint">{hint}</span> : null}
    </>
  );
}

/** The parts in order with their folds and crosses, then those hidden. */
export function PartsOrder<K extends string>(props: PartsOrderProps<K>): JSX.Element {
  const { label, shown, hidden, foldWords, hiddenHint, hiddenNote, onMove, onFold, onHide, onShow } = props;
  const items: ReorderItem<K>[] = shown.map((p) => ({
    key: p.key,
    label: p.label,
    ...(p.note ? { note: p.note } : {}),
    end: <FoldMenu name={p.label} open={p.open} words={foldWords} onFold={(open) => onFold(p.key, open)} />,
  }));
  return (
    <>
      <ReorderList
        aria-label={label}
        items={items}
        onMove={onMove}
        onRemove={onHide}
        removeLabel={(name) => t("settings.parts.hide", { name })}
        moveHint={t("settings.parts.move")}
      />
      <HiddenParts hidden={hidden} hint={hiddenHint} note={hiddenNote} onShow={onShow} />
    </>
  );
}
