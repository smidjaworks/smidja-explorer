// Learn more (board 138, D4 and D5): the one way a screen points into the
// guide, a plain xs Button with the help icon, never a link inside a
// sentence. Under a Settings section's heading, as the action of a tool
// tab's empty state, and at the start of a dialog's foot (Dialog's help);
// each opens the Guide tab at the article guidelinks.ts names.

import type { JSX } from "preact";
import { guideOfSection, guideOfTab } from "../guidelinks";
import { t } from "../i18n";
import type { Section } from "../settings";
import { openGuide, type GuidePlace, type TabKind } from "../tabs";
import { Button } from "../ui";

export interface LearnMoreProps {
  /** The article it opens, and its section. */
  place: GuidePlace;
}

/** Learn more: opens the guide at an article. */
export function LearnMore({ place }: LearnMoreProps): JSX.Element {
  return (
    <Button variant="plain" size="xs" icon="help" onClick={() => openGuide(place)}>
      {t("guide.learnMore")}
    </Button>
  );
}

export interface SectionGuideProps {
  section: Section;
}

/** Learn more under a Settings section's heading: the section's article, or A tour of Settings. */
export function SectionGuide({ section }: SectionGuideProps): JSX.Element {
  return <LearnMore place={guideOfSection(section)} />;
}

/** Learn more as the one action of a tool tab's empty state: the tab's article. */
export function learnMoreOf(kind: TabKind): { action: string; onAction: () => void } {
  return { action: t("guide.learnMore"), onAction: () => openGuide(guideOfTab(kind)) };
}
