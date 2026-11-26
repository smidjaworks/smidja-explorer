// The heading of a group of the sidebar, which folds the group (board 34):
// the design system's SectionLabel with its fold. Each fold is kept.

import type { JSX } from "preact";
import * as folds from "../folds";
import { t } from "../i18n";
import { SectionLabel } from "../ui";

export interface SidebarHeadingProps {
  heading: folds.Heading;
  title: string;
}

/** The title of a group of the sidebar, with the button that folds it or opens it. */
export function SidebarHeading({ heading, title }: SidebarHeadingProps): JSX.Element {
  const folded = folds.isFolded(heading);
  return (
    <SectionLabel
      title={title}
      open={!folded}
      onToggle={() => void folds.toggle(heading)}
      toggleLabel={folded ? t(`sidebar.show.${heading}`) : t(`sidebar.hide.${heading}`)}
    />
  );
}
