// The sources after a suggestion (board 60): a SourceChip each, three at
// most, the rest behind "N more", which opens Why as a chip does. Where
// nothing opens Why, every chip shows. The only markup written here is
// layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import { Button, SourceChip } from "../ui";
import type { SourceItem } from "./sourceText";

/** The chips shown before "N more". */
export const CHIPS_SHOWN = 3;

export interface SourceChipsProps {
  items: readonly SourceItem[];
  /** Opens Why for the suggestion; makes each chip and "N more" a button. */
  onWhy?: () => void;
  /** What the sources are of, for the group's label. */
  "aria-label": string;
}

/** The sources of a suggestion in a line; nothing when it has none. */
export function SourceChips({ items, onWhy, "aria-label": ariaLabel }: SourceChipsProps): JSX.Element | null {
  if (items.length === 0) return null;
  const shown = onWhy ? items.slice(0, CHIPS_SHOWN) : items;
  const more = items.length - shown.length;
  return (
    <span class="sources" role="group" aria-label={ariaLabel}>
      {shown.map((s) => (
        <SourceChip
          key={`${s.source}:${s.label}:${s.detail}`}
          source={s.source}
          label={s.label}
          detail={s.detail}
          score={s.score}
          title={s.title}
          {...(onWhy ? { onClick: onWhy } : {})}
        />
      ))}
      {more > 0 && onWhy ? (
        <Button size="xs" variant="plain" onClick={onWhy}>
          {t("source.more", { count: more })}
        </Button>
      ) : null}
    </span>
  );
}
