// "About this tag" (board 111, D3): a Popover from a tag's menu with its
// picture at 72 px (board 230), its kind, its files, its other names, its description and its links; a link
// opens in the browser on a press, never fetched (D2). The only markup
// written here is layout.

import type { JSX } from "preact";
import type * as api from "../api";
import { formatList, t } from "../i18n";
import { openTags } from "../tabs";
import * as ctx from "../tagcontext";
import { shownTagName } from "../shipped";
import * as tagging from "../tagging";
import { Button, Popover, ReorderList } from "../ui";
import { kindName } from "./kindText";
import { TagPicture } from "./TagPicture";

/** The width the popover takes. */
const WIDTH = 340;

/** The line under the title: the kind, the files, the other names, as one sentence of the catalogue. */
function factsOf(tag: api.Tag): string {
  const kind = kindName(tag.type);
  const others = tag.aliases ?? [];
  return others.length > 0
    ? t("tags.about.factsAlso", { kind, count: tag.count, names: formatList(others) })
    : t("tags.about.facts", { kind, count: tag.count });
}

export interface AboutLinksProps {
  links: readonly api.TagLink[];
}

/** The links, each a press that opens it in the browser, the whole address as its tooltip; none, nothing. */
function AboutLinks({ links }: AboutLinksProps): JSX.Element | null {
  if (links.length === 0) return null;
  return (
    <ReorderList
      aria-label={t("tagman.links")}
      items={links.map(ctx.linkRow)}
      onPress={(at) => void ctx.openLink(links[at]?.url ?? "")}
    />
  );
}

/** About this tag while it is open, or nothing. */
export function TagAbout(): JSX.Element | null {
  const open = ctx.about.value;
  const tag = open ? tagging.tagById(open.tag) : undefined;
  if (!open || !tag) return null;
  const manage = (): void => {
    ctx.closeAbout();
    openTags(tag.id);
  };
  return (
    <Popover
      autoFocus
      title={shownTagName(tag)}
      closeLabel={t("tags.about.close")}
      width={WIDTH}
      at={open.at}
      onClose={ctx.closeAbout}
      footer={
        <Button size="sm" onClick={manage}>
          {t("tags.menu.manage")}
        </Button>
      }
    >
      <div class="tag-about">
        <div class="tag-about__head">
          <TagPicture large tag={tag} />
          <span class="tag-about__facts">{factsOf(tag)}</span>
        </div>
        <p class="tag-about__description">{tag.description.trim() || t("tags.about.noDescription")}</p>
        <AboutLinks links={ctx.linksOf(tag)} />
      </div>
    </Popover>
  );
}
