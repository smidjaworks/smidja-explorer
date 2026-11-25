// The heading of a group of the sidebar, which folds the group (board 34):
// the smallest icon button with a chevron, and the title. Each fold is kept.

import type { JSX } from "preact";
import * as folds from "../folds";
import { t } from "../i18n";
import { Button } from "../ui";

export interface SidebarHeadingProps {
  heading: folds.Heading;
  title: string;
}

/** The title of a group of the sidebar, with the button that folds it or opens it. */
export function SidebarHeading({ heading, title }: SidebarHeadingProps): JSX.Element {
  const folded = folds.isFolded(heading);
  const action = folded ? t(`sidebar.show.${heading}`) : t(`sidebar.hide.${heading}`);
  return (
    <div class="sidebar__heading">
      <Button
        variant="plain"
        size="xs"
        iconOnly
        icon={folded ? "chevron-right" : "chevron-down"}
        aria-label={action}
        title={action}
        onClick={() => void folds.toggle(heading)}
      />
      <h2 class="section-label">{title}</h2>
    </div>
  );
}
