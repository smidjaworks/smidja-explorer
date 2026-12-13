// The Guide tab's right column (board 139, D4): On this page, the article's
// sections, the one in view current as it scrolls; This article, the version
// it was written for and its language. Open on the web joins it once the
// site has an address.

import type { JSX } from "preact";
import * as g from "../guide";
import { t } from "../i18n";
import { Heading, PropertyList, SidebarRow } from "../ui";
import { sectionId } from "./GuideBlocks";

/** The sections and the article's facts. */
export function GuideSide(): JSX.Element {
  const a = g.article.value;
  const sections = a?.sections ?? [];
  return (
    <aside class="panel guide__side">
      {sections.length > 0 ? <Heading level={3} flush title={t("guide.onPage")} /> : null}
      <div class="guide__sections">
        {sections.map((s) => (
          <SidebarRow
            key={s.id}
            label={s.id === "related" ? t("guide.related") : s.title}
            current={s.id === g.inView.value}
            onClick={() => scrollToSection(s.id)}
          />
        ))}
      </div>
      {a ? <Heading level={3} flush title={t("guide.thisArticle")} /> : null}
      {a ? (
        <PropertyList
          items={[
            { label: t("guide.writtenFor"), value: a.version },
            { label: t("guide.language"), value: t("guide.languageName") },
          ]}
        />
      ) : null}
    </aside>
  );
}

/** Brings a section to the top of the article. */
export function scrollToSection(id: string): void {
  document.getElementById(sectionId(id))?.scrollIntoView({ block: "start" });
}
