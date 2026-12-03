// A section of the sidebar (boards 34, 65 and 103): a level 3 Disclosure
// whose heading folds it, its rows indented under the heading's words, and
// whose heading has a menu of its own (a right click, the menu key). Each
// fold is kept. With `drop` the whole section takes a drop and opens under the
// drag (the pins).

import type { ComponentChildren, JSX } from "preact";
import * as folds from "../folds";
import { t } from "../i18n";
import { Disclosure, type DropProps } from "../ui";
import { onHeadingMenu } from "./SidebarSectionMenu";

/** The fold's tooltip: Hide or Show the section. */
const toggleLabel = (heading: folds.Heading, folded: boolean): string =>
  folded ? t(`sidebar.show.${heading}`) : t(`sidebar.hide.${heading}`);

export interface SidebarSectionProps {
  heading: folds.Heading;
  title: string;
  /** Makes the whole section a drop target. */
  drop?: DropProps;
  /** At the heading's right, formatted, such as how many tags are here. */
  count?: string | undefined;
  /** At the heading's far right, such as the section's menu. */
  end?: ComponentChildren;
  children: ComponentChildren;
}

/** One section of the sidebar: its folding heading with its menu and, while open, its rows. */
export function SidebarSection({ heading, title, drop, count, end, children }: SidebarSectionProps): JSX.Element {
  const folded = folds.isFolded(heading);
  return (
    <div class="sidebar__section" data-section={heading} onContextMenu={(e) => onHeadingMenu(heading, e)}>
      <Disclosure
        level={3}
        title={title}
        open={!folded}
        onToggle={() => void folds.toggle(heading)}
        toggleLabel={toggleLabel(heading, folded)}
        {...(count === undefined ? {} : { count })}
        {...(end === undefined ? {} : { end })}
        {...(drop ? { drop } : {})}
      >
        {children}
      </Disclosure>
    </div>
  );
}
