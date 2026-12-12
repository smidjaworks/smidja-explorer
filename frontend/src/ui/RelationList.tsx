import type { JSX } from "preact";
import { Button } from "./Button";
import { cx, has } from "./cx";
import { FaceCutout, type CutoutPlace, type CutoutTurn } from "./FaceCutout";
import type { IconName } from "./Icon";

/** A row's 40px cut-out before the name, a face of the picture: the picture's address and where it goes in the frame (FaceCutout), or a flat colour for a mockup. */
export interface RelationPicture {
  src?: string;
  place?: CutoutPlace;
  turn?: CutoutTurn;
  tone?: string;
  /** Without a picture: an icon in the frame's middle, such as a tag's kind. */
  icon?: IconName;
}

/** A related tag: its name, the files it shares with the tag, and an optional word in mute such as a kind. */
export interface RelationItem {
  name: string;
  count?: string;
  detail?: string;
  /** A cut-out before the name (a face of the picture, board 147): the row grows to it, `detail` a note under the name. */
  picture?: RelationPicture;
  /** The label of one small button at the row's end, such as Confirm. */
  action?: string;
  /** The label of a second, plain button after `action`, its no, such as Not Kei Arima (board 213): yes and no side by side. */
  decline?: string;
}

export interface RelationListProps {
  /** The relation, as a label: Drawn by, Cosplayed by, Appears with. */
  title?: string;
  /** The related tags, the most files first. */
  items: readonly RelationItem[];
  /** A row is a button: it opens the files that have both tags; a face's row opens its menu. */
  onOpen?: (index: number) => void;
  /** A press on a row's `action` button. */
  onAction?: (index: number) => void;
  /** A press on a row's `decline` button. */
  onDecline?: (index: number) => void;
  /** The row drawn as under the pointer: the face whose box on the picture the pointer or the focus is on. */
  active?: number;
  /** The pointer or the focus came onto a row, or left the rows (`null`). */
  onActive?: (index: number | null) => void;
  /** The last line when there are more than the rows shown, such as "and 14 more". */
  moreLabel?: string;
  /** Shows the rest. */
  onMore?: () => void;
  /** Shown when there are no rows. */
  empty?: string;
}

export interface RelationRowProps {
  item: RelationItem;
  active: boolean;
  onOpen: (() => void) | undefined;
  onAction: (() => void) | undefined;
  onDecline: (() => void) | undefined;
  onActive: (() => void) | undefined;
}

export interface RelationWordsProps {
  item: RelationItem;
}

/** A row's name and its word: side by side, or the word under the name beside a picture. */
function RelationWords({ item }: RelationWordsProps): JSX.Element {
  const words = (
    <>
      <span class="ap-rel__name">{item.name}</span>
      {has(item.detail) ? <span class="ap-rel__detail">{item.detail}</span> : null}
    </>
  );
  if (!item.picture) return words;
  return (
    <>
      <FaceCutout {...item.picture} />
      <span class="ap-rel__text">{words}</span>
    </>
  );
}

export interface RelationPressProps {
  item: RelationItem;
  onOpen: (() => void) | undefined;
}

/** A row's words and count: a button that opens the files with both, or plain words where nothing opens. */
function RelationPress({ item, onOpen }: RelationPressProps): JSX.Element {
  const classes = cx("ap-rel__row", item.picture && "ap-rel__row--picture", !onOpen && "is-static");
  const inner = (
    <>
      <RelationWords item={item} />
      {has(item.count) ? <span class="ap-rel__count">{item.count}</span> : null}
    </>
  );
  if (!onOpen) return <span class={classes}>{inner}</span>;
  return (
    <button type="button" class={classes} onClick={onOpen}>
      {inner}
    </button>
  );
}

/** One related tag: its name, its word, its count; with a picture and buttons of its own for a face, its yes and its no. */
function RelationRow({ item, active, onOpen, onAction, onDecline, onActive }: RelationRowProps): JSX.Element {
  const buttons = has(item.action) || has(item.decline);
  const classes = cx("ap-rel__item", buttons && "ap-rel__item--action", active && "is-active");
  return (
    <li class={classes} onMouseEnter={onActive} onFocusIn={onActive}>
      <RelationPress item={item} onOpen={onOpen} />
      {has(item.action) ? (
        <Button size="sm" {...(onAction ? { onClick: onAction } : {})}>
          {item.action}
        </Button>
      ) : null}
      {has(item.decline) ? (
        <Button size="sm" variant="plain" {...(onDecline ? { onClick: onDecline } : {})}>
          {item.decline}
        </Button>
      ) : null}
    </li>
  );
}

/** Calls a handler of one row with its place, when there is one. */
const at = <T,>(handler: ((index: T) => void) | undefined, index: T): (() => void) | undefined =>
  handler ? () => handler(index) : undefined;

/** What a tag goes with on the files: a label, a row per related tag with the files they share, and "and N more". */
export function RelationList({
  title,
  items,
  onOpen,
  onAction,
  onDecline,
  active,
  onActive,
  moreLabel,
  onMore,
  empty,
}: RelationListProps): JSX.Element {
  const left = at(onActive, null);
  return (
    <div class="ap-rel">
      {has(title) ? <span class="ap-rel__title">{title}</span> : null}
      {items.length > 0 ? (
        <ul class="ap-rel__list" onMouseLeave={left} onFocusOut={left}>
          {items.map((item, i) => (
            <RelationRow
              key={i}
              item={item}
              active={active === i}
              onOpen={at(onOpen, i)}
              onAction={at(onAction, i)}
              onDecline={at(onDecline, i)}
              onActive={at(onActive, i)}
            />
          ))}
        </ul>
      ) : has(empty) ? (
        <span class="ap-rel__empty">{empty}</span>
      ) : null}
      {moreLabel ? (
        <Button size="xs" variant="plain" {...(onMore ? { onClick: onMore } : {})}>
          {moreLabel}
        </Button>
      ) : null}
    </div>
  );
}
