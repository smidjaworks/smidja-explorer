// "Show more" under a list of groups read a page at a time (duplicates,
// look-alikes, review): the next page, while some are left.

import type { JSX } from "preact";
import { Button } from "../ui";

export interface ShowMoreProps {
  /** How many are left to show. */
  left: number;
  /** How many a press shows at most. */
  page: number;
  /** The button's text, for the count a press would show. */
  label: (count: number) => string;
  onMore: () => void;
}

/** The button that shows the next page of a list, while some are left; nothing once all are shown. */
export function ShowMore({ left, page, label, onMore }: ShowMoreProps): JSX.Element | null {
  if (left <= 0) return null;
  return (
    <span class="dupes__more">
      <Button variant="plain" size="sm" onClick={onMore}>
        {label(Math.min(left, page))}
      </Button>
    </span>
  );
}
