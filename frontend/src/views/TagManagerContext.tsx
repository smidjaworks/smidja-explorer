// The tag manager's parts of a tag's context (board 111): its links, kept
// in the owner's order and opened in the browser on a press (D1, D2), and
// how it is suggested from the pictures' descriptions (D6 to D9, D13);
// board 134, D5 took "Find descriptions like this tag" away: Review by tag,
// From descriptions, shows what they suggest. The only markup written here
// is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type * as api from "../api";
import { formatList, t } from "../i18n";
import { nameOf } from "../modelnames";
import * as ctx from "../tagcontext";
import * as tm from "../tagmanager";
import { Button, Field, PropertyList, ReorderList } from "../ui";
import { TagFold, suggestedSummary } from "./TagManagerFolds";

export interface TagContextProps {
  tag: api.Tag;
}

/** The tag's links: a press opens one in the browser, a drag or Ctrl+Shift+Up and Down orders them, the cross takes one off; Add a link opens the address and title of a new one. None says "No links" beside it, the longer hint on hover (board 243). */
export function TagLinks({ tag }: TagContextProps): JSX.Element {
  const [adding, setAdding] = useState(false);
  const links = ctx.linksOf(tag);
  const move = (from: number, to: number): void => void tm.setLinks(ctx.moved(links, from, to));
  const room = links.length < ctx.MAX_LINKS;
  return (
    <div class="tagman__links">
      <span class="tagman__note" title={t("tagman.links.hint")}>
        {t("tagman.links")}
      </span>
      {links.length > 0 ? (
        <ReorderList
          aria-label={t("tagman.links")}
          items={links.map(ctx.linkRow)}
          moveHint={t("tagman.links.move")}
          onMove={move}
          onPress={(at) => void ctx.openLink(links[at]?.url ?? "")}
          onRemove={(at) => void tm.setLinks(links.filter((_, i) => i !== at))}
          removeLabel={(name) => t("tagman.links.remove", { name })}
        />
      ) : null}
      {room && adding ? <AddLink links={links} /> : null}
      {room && !adding ? <AddLinkButton none={links.length === 0} onAdd={() => setAdding(true)} /> : null}
    </div>
  );
}

export interface AddLinkButtonProps {
  /** No link yet: "No links" stands before the button, the hint on hover. */
  none: boolean;
  onAdd: () => void;
}

/** Add a link, after "No links" while there is none. */
function AddLinkButton({ none, onAdd }: AddLinkButtonProps): JSX.Element {
  return (
    <div class="tagman__empty">
      {none ? <span title={t("tagman.links.hint")}>{t("tagman.links.none")}</span> : null}
      <Button size="sm" variant="plain" icon="plus" onClick={onAdd}>
        {t("tagman.links.addOne")}
      </Button>
    </div>
  );
}

export interface AddLinkProps {
  links: readonly api.TagLink[];
}

/** The address and the title of a new link, and Add; an address that is not http or https is said under the field. */
function AddLink({ links }: AddLinkProps): JSX.Element {
  const [url, setUrl] = useState("");
  const [title, setTitle] = useState("");
  const typed = url.trim() !== "";
  const wrong = typed && !ctx.webAddress(url);
  const refused = tm.linkProblem.value;
  const add = async (event: Event): Promise<void> => {
    event.preventDefault();
    if (!typed || wrong) return;
    if (await tm.setLinks([...links, { url: url.trim(), title: title.trim() }])) {
      setUrl("");
      setTitle("");
    }
  };
  const error = wrong || refused ? t("tagman.links.notWeb") : undefined;
  return (
    <form class="tagman__link-add" onSubmit={(e) => void add(e)}>
      <Field
        label={t("tagman.links.address")}
        placeholder="https://"
        spellcheck={false}
        value={url}
        {...(error ? { error } : {})}
        onChange={setUrl}
      />
      <Field label={t("tagman.links.title")} value={title} onChange={setTitle} />
      <div class="tagman__row-actions">
        <Button size="sm" type="submit" disabled={!typed || wrong}>
          {t("tagman.links.add")}
        </Button>
      </div>
    </form>
  );
}

/** The rows of How it is suggested: from their descriptions (the text model, or why not), the words found. */
function howRows(how: api.TagSuggestedBy): { label: string; value: string }[] {
  const read =
    how.model === ""
      ? t("tagman.how.noModel")
      : t(how.read ? "tagman.how.read" : "tagman.how.reading", { model: nameOf(how.model) });
  return [
    { label: t("tagman.how.descriptions"), value: read },
    { label: t("tagman.how.words"), value: formatList([...how.phrases]) },
  ];
}

/** How the tag is suggested from the descriptions, for a describing kind; folded with its line (board 243). */
export function HowSuggested({ tag }: TagContextProps): JSX.Element | null {
  useEffect(() => void ctx.loadHow(tag.id), [tag.id, tag.name, tag.description, tag.aliases?.length]);
  const how = ctx.how.value;
  if (!how?.describes) return null;
  return (
    <TagFold part="tagSuggested" title={t("tagman.how")} summary={suggestedSummary(how)}>
      <PropertyList items={howRows(how)} />
    </TagFold>
  );
}
