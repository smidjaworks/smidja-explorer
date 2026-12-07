// Around the files of a search (board 37): the strip under the toolbar
// that chooses where the search looks, the banner while the index is
// filled, and the empty state when nothing matches.

import type { JSX } from "preact";
import type { Sentence } from "../api";
import { listsCollection } from "../filter";
import { t } from "../i18n";
import * as views from "../savedviews";
import * as scope from "../scope";
import { partlyText } from "../palettes";
import * as person from "../personsearch";
import * as field from "../searchfield";
import { coverText, index, libraryCount } from "../searching";
import * as sizes from "../sizesearch";
import * as s from "../state";
import * as filtering from "../filtering";
import { openModels } from "../tabs";
import { Banner, Button, EmptyState, SegmentedControl, type SegmentOption } from "../ui";

/** The strip's choices, named. */
const scopeOptions = (): SegmentOption<scope.Scope>[] =>
  scope.scopes.map((value) => ({ value, label: t(`search.scope.${value}`) }));

/** The place of the open folder, for the scope rules. */
const place = (): scope.Place => ({ inLibrary: field.inLibrary(), expanded: s.isExpanded() });

/** "Search the whole library: N", while the search looks narrower and the whole library finds more. */
function WholeLibraryButton(): JSX.Element | null {
  const found = libraryCount.value;
  if (found === null || found <= s.ids.value.length || s.searched.value.search.scope === "library") return null;
  return (
    <Button variant="plain" size="sm" onClick={field.searchWholeLibrary}>
      {t("search.wholeLibrary", { found })}
    </Button>
  );
}

/** "Save as a view", or, while the open view was changed, "Save changes" and "Save as a new view" (board 40). */
function SaveButtons(): JSX.Element | null {
  if (!views.canSave()) return null;
  if (!views.changed()) {
    return (
      <Button variant="plain" size="sm" onClick={views.askSave}>
        {t("views.saveAs")}
      </Button>
    );
  }
  return (
    <>
      <Button size="sm" onClick={() => void views.saveChanges()}>
        {t("views.saveChanges")}
      </Button>
      <Button variant="plain" size="sm" onClick={views.askSave}>
        {t("views.saveAsNew")}
      </Button>
    </>
  );
}

/** Where the search looks, how many files match there, the way to the whole library, and saving it as a view. Only while a library folder is searched, never in a collection. */
export function ScopeStrip(): JSX.Element | null {
  const { search } = s.searched.value;
  if (listsCollection(filtering.filter.value) || !scope.stripShown(search, place())) return null;
  return (
    <div class="panel search-strip">
      <SegmentedControl
        aria-label={t("search.scope.label")}
        options={scopeOptions()}
        value={scope.shownScope(filtering.filter.value)}
        onChange={filtering.setScope}
      />
      <span class="search-strip__found">
        {field.foundText(search, s.ids.value.length, field.folderName())}
        <LeftOut />
        <Unsure />
      </span>
      <span class="search-strip__more">
        <PersonButtons />
        <WholeLibraryButton />
        <SaveButtons />
      </span>
    </div>
  );
}

/** After the strip's count while a size is searched: how many files with no known size were left out (board 114). */
function LeftOut(): JSX.Element | null {
  const text = field.leftOutText(s.searched.value.search);
  return text === undefined ? null : <span class="search-strip__left-out">{text}</span>;
}

/** After the strip's count while a person is found by face: how many more are Not sure (board 159). */
function Unsure(): JSX.Element | null {
  const text = person.unsureText(s.searched.value.search);
  return text === undefined ? null : <span class="search-strip__left-out">{text}</span>;
}

/** "Only by face: N" and "Review N" while a person is found by face (board 159): the pictures recognised and not tagged yet, and the Not sure ones in Review. */
function PersonButtons(): JSX.Element | null {
  const p = person.stripPerson(s.searched.value.search);
  if (!p) return null;
  return (
    <>
      {p.byFace > 0 ? (
        <Button variant="plain" size="sm" onClick={() => person.onlyByFace(p)}>
          {t("person.onlyByFace", { count: p.byFace })}
        </Button>
      ) : null}
      {p.unsure > 0 ? (
        <Button variant="plain" size="sm" onClick={() => person.reviewUnsure(p)}>
          {t("person.review", { count: p.unsure })}
        </Button>
      ) : null}
    </>
  );
}

/** Above the results of a person (board 159): why the person is found by the tag alone, with the way to the switch or the models, or that faces are still looked for. */
export function PersonBanner(): JSX.Element | null {
  const banner = person.bannerOf(s.searched.value.search, field.inLibrary());
  if (!banner) return null;
  const { action } = banner;
  return action ? (
    <Banner action={action.label} onAction={action.run}>
      {banner.text}
    </Banner>
  ) : (
    <Banner>{banner.text}</Banner>
  );
}

/** Above the results while the index does not cover every library file yet. */
export function IndexBanner(): JSX.Element | null {
  if (!s.searched.value.search.active) return null;
  const text = coverText(index.value);
  return text === null ? null : <Banner>{text}</Banner>;
}

/** What the sources of a sentence leave out (board 86): searched by one alone, or the images not described yet; null when both read every image. */
function sourcesText(sentence: Sentence): string | null {
  const [only, other] = sentence.sources;
  if (other === undefined)
    return only === "caption" ? t("search.sentence.captionOnly") : t("search.sentence.imageOnly");
  if (sentence.described >= sentence.images) return null;
  return t("search.sentence.described", { described: sentence.described, count: sentence.images });
}

/** Above the results of a sentence (boards 73, 86): the way to Models while no model reads it, how many images the model has not read yet, or what the sources leave out. */
export function SentenceBanner(): JSX.Element | null {
  const { sentence } = s.searched.value.search;
  if (!sentence.asked) return null;
  if (sentence.reason !== "") {
    return (
      <Banner action={t("search.sentence.openModels")} onAction={openModels}>
        {t("search.sentence.banner")}
      </Banner>
    );
  }
  const pictures = sentence.sources.length === 0 || sentence.sources.includes("image");
  if (pictures && sentence.read < sentence.images)
    return <Banner tone="warn">{t("search.sentence.unread", { read: sentence.read, count: sentence.images })}</Banner>;
  const text = sentence.sources.length > 0 ? sourcesText(sentence) : null;
  return text === null ? null : <Banner>{text}</Banner>;
}

/** Above the results of a colour search while the palette job has images left (board 78). */
export function ColourBanner(): JSX.Element | null {
  const text = partlyText();
  return text === null ? null : <Banner>{text}</Banner>;
}

/** Above the results of a size search while the worker has files of the scope left to read (board 114). */
export function SizeBanner(): JSX.Element | null {
  const { size } = s.searched.value.search;
  return size.asked && size.unread > 0 ? <Banner>{t("size.unread", { count: size.unread })}</Banner> : null;
}

/** A size search that found nothing (board 114): how many files the other terms allow, and "Clear the sizes". */
function SizeEmpty(): JSX.Element {
  const { search } = s.searched.value;
  const others = search.size.others;
  return (
    <div class="state">
      <EmptyState
        plain
        icon="dimensions"
        title={field.emptyTitle(search, field.folderName())}
        action={t("size.clear")}
        onAction={sizes.clear}
      >
        {others > 0 ? t("size.empty.hint", { count: others }) : t("size.empty.none")}
      </EmptyState>
    </div>
  );
}

/** A search that found nothing: where it looked, a hint, and the way to the whole library unless it looked there; of a colour search, with the palette icon (board 78); of a size search, its own (board 114). */
export function SearchEmpty(): JSX.Element {
  const { search } = s.searched.value;
  if (search.size.asked && !search.colours && field.unknownText(search) === undefined) return <SizeEmpty />;
  const narrower = search.scope !== "library";
  return (
    <div class="state">
      <EmptyState
        plain
        icon={search.colours ? "palette" : "search"}
        title={field.emptyTitle(search, field.folderName())}
        {...(narrower ? { action: t("search.empty.wholeLibrary"), onAction: field.searchWholeLibrary } : {})}
      >
        {t(search.colours ? "colour.empty.hint" : "search.empty.hint")}
      </EmptyState>
    </div>
  );
}
