// A section of the tag manager's rail (board 101, Q1): a level 3
// Disclosure, as the sidebar's sections, so a heading in the rail stands
// where a sidebar's does.

import type { ComponentChildren, JSX } from "preact";
import { t } from "../i18n";
import { Disclosure } from "../ui";

export interface RailSectionProps {
  part: RailPart;
  children: ComponentChildren;
}

/** A section of the rail, as the sidebar's: a level 3 Disclosure, open at first (board 101, Q1). */
export function RailSection({ part, children }: RailSectionProps): JSX.Element {
  return (
    <Disclosure
      level={3}
      defaultOpen
      title={t(`tagman.${part}`)}
      toggleLabel={t("tagman.rail.fold", { name: t(`tagman.${part}`) })}
    >
      {children}
    </Disclosure>
  );
}

/** The parts of the rail. */
export type RailPart = "kinds" | "attention" | "taggers";
