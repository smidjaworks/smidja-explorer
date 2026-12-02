// A section of the sidebar (boards 34 and 65): a level 3 Disclosure whose
// heading folds it, its rows indented under the heading's words. Each fold
// is kept. SidebarHeading is the heading alone, for a section that draws
// itself (the pins, a drop target as a whole).

import type { ComponentChildren, JSX } from "preact";
import * as folds from "../folds";
import { t } from "../i18n";
import { Disclosure, Heading } from "../ui";

export interface SidebarHeadingProps {
  heading: folds.Heading;
  title: string;
}

/** The fold's tooltip: Hide or Show the section. */
const toggleLabel = (heading: folds.Heading, folded: boolean): string =>
  folded ? t(`sidebar.show.${heading}`) : t(`sidebar.hide.${heading}`);

/** The title of a group of the sidebar, with the button that folds it or opens it. */
export function SidebarHeading({ heading, title }: SidebarHeadingProps): JSX.Element {
  const folded = folds.isFolded(heading);
  return (
    <Heading
      level={3}
      title={title}
      open={!folded}
      onToggle={() => void folds.toggle(heading)}
      toggleLabel={toggleLabel(heading, folded)}
    />
  );
}

export interface SidebarSectionProps {
  heading: folds.Heading;
  title: string;
  children: ComponentChildren;
}

/** One section of the sidebar: its folding heading and, while open, its rows. */
export function SidebarSection({ heading, title, children }: SidebarSectionProps): JSX.Element {
  const folded = folds.isFolded(heading);
  return (
    <Disclosure
      level={3}
      title={title}
      open={!folded}
      onToggle={() => void folds.toggle(heading)}
      toggleLabel={toggleLabel(heading, folded)}
    >
      {children}
    </Disclosure>
  );
}
