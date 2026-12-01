import type { JSX } from "preact";
import { Button } from "./Button";
import { has } from "./cx";

/** A related tag: its name, the files it shares with the tag, and an optional word in mute such as a kind. */
export interface RelationItem {
  name: string;
  count?: string | number;
  detail?: string;
}

export interface RelationListProps {
  /** The relation, as a label: Drawn by, Cosplayed by, Appears with. */
  title?: string;
  /** The related tags, the most files first. */
  items: readonly RelationItem[];
  /** A row is a button: it opens the files that have both tags. */
  onOpen?: (index: number) => void;
  /** The last line when there are more than the rows shown, such as "and 14 more". */
  moreLabel?: string;
  /** Shows the rest. */
  onMore?: () => void;
  /** Shown when there are no rows. */
  empty?: string;
}

export interface RelationRowProps {
  item: RelationItem;
  onOpen: (() => void) | undefined;
}

/** One related tag: its name, its word, its count. */
function RelationRow({ item, onOpen }: RelationRowProps): JSX.Element {
  return (
    <li>
      <button type="button" class="ap-rel__row" onClick={onOpen}>
        <span class="ap-rel__name">{item.name}</span>
        {has(item.detail) ? <span class="ap-rel__detail">{item.detail}</span> : null}
        {has(item.count) ? <span class="ap-rel__count">{item.count}</span> : null}
      </button>
    </li>
  );
}

/** What a tag goes with on the files: a label, a row per related tag with the files they share, and "and N more". */
export function RelationList({ title, items, onOpen, moreLabel, onMore, empty }: RelationListProps): JSX.Element {
  return (
    <div class="ap-rel">
      {has(title) ? <span class="ap-rel__title">{title}</span> : null}
      {items.length > 0 ? (
        <ul class="ap-rel__list">
          {items.map((item, i) => (
            <RelationRow key={i} item={item} onOpen={onOpen ? () => onOpen(i) : undefined} />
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
