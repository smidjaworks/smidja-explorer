// A new name on the review screen (board 4, ADR 0045 §4, ADR 0049 §3, §9):
// found on files, but no tag has it. The kind line says the kind stated and
// who stated it, or the guess and why, beside the picker. "Create the tag"
// makes a tag of the name and kind settled on, keeping the name as found as
// another name when ticked, a character with its series; a name a tag of
// that kind has turns it into "Another name for Shenhe (character)?".
// "Another name for…" lists the name's kind first and never crosses a
// stated kind: the refusal offers "Create xyz as an artist". For an artist
// name, the characters its files show, as context. With several names
// picked: create them as their kinds, or "Not tags". When the description
// model read the name as a tag on some of its files, a Banner offers it as
// another name for that tag (board 92).

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import * as api from "../api";
import type { ReviewGroup, Tag, TagKind } from "../api";
import { formatNumber, t } from "../i18n";
import { KINDS, kindOf } from "../kinds";
import { keepAllowed, mapRefused, pairOffer, proposedSeries, takenBy } from "../newname";
import * as review from "../review";
import * as answers from "../reviewAnswers";
import { tagById, vocabulary } from "../tagging";
import { Banner, Button, Checkbox, Chip, Field, Heading, RelationList, type MenuEntry, MenuButton } from "../ui";
import { kindA, kindName, kindWord } from "./kindText";
import { fromWhere, kindSaid, nameMeta, statedSays } from "./newNameText";
import { JoinHelp } from "./JoinHelp";
import { TagField, type NewRow } from "./TagField";

export interface ReviewNameProps {
  group: ReviewGroup;
}

/** One new name, or the names picked together; the translated pair offered after an answer above. */
export function ReviewName({ group }: ReviewNameProps): JSX.Element {
  const picked = review.pickedGroups();
  return (
    <>
      <PairBanner />
      {picked.length > 1 ? <Picked count={picked.length} /> : <OneName key={group.key} group={group} />}
    </>
  );
}

/** "申鶴 came with it on 41 files": its answer is one click, never made without it. */
function PairBanner(): JSX.Element | null {
  const offer = pairOffer.value;
  if (!offer) return null;
  const values = { name: offer.name, tag: offer.tag.name, kind: kindWord(offer.tag.type) };
  return (
    <Banner
      title={t("review.pair.title", { name: offer.name, count: offer.files })}
      action={t("review.pair.action")}
      onAction={() => void answers.answerPair()}
    >
      {t("review.pair.body", { ...values, pair: offer.translation })}
    </Banner>
  );
}

export interface PickedProps {
  count: number;
}

/** Several names picked: create them as their kinds, or ignore them all. */
function Picked({ count }: PickedProps): JSX.Element {
  return (
    <div class="review__name">
      <Heading title={t("review.names.picked", { count })}>{t("review.names.pickedBody")}</Heading>
      <div class="review__actions">
        <Button size="sm" variant="primary" onClick={() => void answers.createPicked(kindOf)}>
          {t("review.names.create", { count })}
        </Button>
        <Button size="sm" variant="quiet" onClick={() => void answers.notATag()}>
          {t("review.names.not")}
        </Button>
      </div>
    </div>
  );
}

/** The draft of the panel: the name and kind settled on, the key kept, the series. */
interface Draft {
  name: string;
  kind: TagKind;
  keep: boolean;
  series: readonly string[];
  /** "Another name for…" is open. */
  mapping: boolean;
}

/** The panel's draft, at first the name as found, its kind, the key kept when allowed, the series proposed. */
function useDraft(group: ReviewGroup): [Draft, (change: Partial<Draft>) => void] {
  const [draft, setDraft] = useState<Draft>(() => ({
    name: group.name,
    kind: kindOf(group.type),
    keep: true,
    series: proposedSeries(group),
    mapping: false,
  }));
  return [draft, (change) => setDraft((d) => ({ ...d, ...change }))];
}

/** One name: where it came from, its kind, the tag it would make, and the answers. */
function OneName({ group }: ReviewNameProps): JSX.Element {
  const [draft, change] = useDraft(group);
  const taken = takenBy(draft.name, draft.kind, vocabulary.value);
  return (
    <div class="review__name">
      <Heading title={group.name} meta={nameMeta(group)} count={t("review.name.files", { count: group.files })}>
        {t("review.name.fromBody", { where: fromWhere(group) })}
      </Heading>
      <NameRead group={group} />
      <KindLine group={group} kind={draft.kind} onSelect={(kind) => change({ kind })} />
      {group.type === "artist" ? <Shows /> : null}
      <span class="review__field">
        <Field
          label={t("review.name.tag")}
          value={draft.name}
          spellcheck={false}
          onChange={(name) => change({ name })}
          {...(taken ? { hint: t("review.name.takenHint", { name: taken.name, kind: kindWord(taken.type) }) } : {})}
        />
      </span>
      {!taken && keepAllowed(group, draft.name, draft.kind) ? (
        <Checkbox
          checked={draft.keep}
          label={t("review.name.keep", { key: group.key })}
          onChange={(keep) => change({ keep })}
        />
      ) : null}
      {!taken && draft.kind === "character" ? (
        <SeriesChips series={draft.series} onChange={(series) => change({ series })} />
      ) : null}
      <Answers group={group} draft={draft} taken={taken} onMapping={() => change({ mapping: !draft.mapping })} />
      <JoinHelp hint={t("review.name.joinHint")} />
      {draft.mapping ? <MapTo group={group} /> : null}
    </div>
  );
}

export interface AnswersProps {
  group: ReviewGroup;
  draft: Draft;
  taken: Tag | undefined;
  onMapping: () => void;
}

/** Create the tag (or Another name for the tag that has the name), Another name for…, Not a tag, Later. */
function Answers({ group, draft, taken, onMapping }: AnswersProps): JSX.Element {
  const create = (): void => {
    const keepKey = draft.keep && keepAllowed(group, draft.name, draft.kind);
    void answers.createTag({ name: draft.name.trim(), kind: draft.kind, keepKey, series: draft.series });
  };
  return (
    <div class="review__actions">
      {taken ? (
        <Button size="sm" variant="primary" onClick={() => void answers.mapTo(taken)}>
          {t("review.name.mapTaken", { name: taken.name, kind: kindWord(taken.type) })}
        </Button>
      ) : (
        <Button size="sm" variant="primary" disabled={draft.name.trim() === ""} onClick={create}>
          {t("review.name.create")}
        </Button>
      )}
      <Button size="sm" onClick={onMapping}>
        {t("review.name.same")}
      </Button>
      <Button size="sm" variant="quiet" onClick={() => void answers.notATag()}>
        {t("review.name.not")}
      </Button>
      <Button size="sm" variant="plain" onClick={() => void review.step(1)}>
        {t("review.later")}
      </Button>
    </div>
  );
}

export interface KindLineProps {
  group: ReviewGroup;
  kind: TagKind;
  onSelect: (kind: TagKind) => void;
}

/** "Artist — stated by the sidecar" beside the picker; "The sidecar says artist" under it when another kind is picked. */
function KindLine({ group, kind, onSelect }: KindLineProps): JSX.Element {
  const said = kindSaid(group);
  const changed = group.kindSource === "stated" && kind !== kindOf(group.type);
  return (
    <div class="review__kindline">
      <span class="review__kindname">{kindName(group.type)}</span>
      {said !== "" ? <span class="hint">{said}</span> : null}
      <KindChoice kind={kind} onSelect={onSelect} />
      {changed ? <span class="hint review__says">{statedSays(group)}</span> : null}
    </div>
  );
}

export interface KindChoiceProps {
  kind: TagKind;
  onSelect: (kind: TagKind) => void;
}

/** The kind of the tag to make: a picker whose list opens under it, in the kind order. */
function KindChoice({ kind, onSelect }: KindChoiceProps): JSX.Element {
  const items = KINDS.map((k): MenuEntry<TagKind> => ({ value: k, label: kindName(k), checked: k === kind }));
  return (
    <span class="review__kind">
      <MenuButton label={t("review.name.kind")} value={kindName(kind)} items={items} onSelect={onSelect} />
    </span>
  );
}

export interface SeriesChipsProps {
  series: readonly string[];
  onChange: (series: readonly string[]) => void;
}

/** A character's series as chips, each taken off by its cross, and "Add a series" with a field of the series. */
function SeriesChips({ series, onChange }: SeriesChipsProps): JSX.Element {
  const [adding, setAdding] = useState(false);
  const add = (tag: Tag | string): void => {
    const name = typeof tag === "string" ? tag : tag.name;
    setAdding(false);
    if (!series.includes(name)) onChange([...series, name]);
  };
  return (
    <div class="review__series" role="group" aria-label={t("review.name.series.label")}>
      <span class="review__kindname">{t("review.name.series.label")}</span>
      {series.map((name) => (
        <Chip
          key={name}
          removeLabel={t("review.name.series.remove", { name })}
          onRemove={() => onChange(series.filter((s) => s !== name))}
        >
          {name}
        </Chip>
      ))}
      {adding ? (
        <TagField
          autoFocus
          allowNew={false}
          only="series"
          on={new Set()}
          label={t("review.name.series.field")}
          onAdd={add}
        />
      ) : (
        <Button size="xs" variant="plain" icon="plus" onClick={() => setAdding(true)}>
          {t("review.name.series.add")}
        </Button>
      )}
    </div>
  );
}

export interface MapToProps {
  group: ReviewGroup;
}

/** The last row of "Another name for…" (board 49): a new tag of the name's kind, while no tag of that kind has the very name. */
const newTagRow =
  (kind: TagKind) =>
  (name: string): NewRow | null =>
    takenBy(name, kind, vocabulary.value)
      ? null
      : { label: t("review.name.newTag", { kind: kindWord(kind), name }), hint: t("review.name.newTagHint") };

/** "Another name for…": the field, the name's kind first, a new tag last; then the refusal, the sentence before the button, or the answer at once. */
function MapTo({ group }: MapToProps): JSX.Element {
  const [chosen, setChosen] = useState<Tag | null>(null);
  const kind = kindOf(group.type);
  const pick = (tag: Tag | string): void => {
    if (typeof tag === "string") {
      void answers.mapToNew(tag, kind);
      return;
    }
    if (!mapRefused(group, tag) && group.kindSource === "stated") void answers.mapTo(tag);
    else setChosen(tag);
  };
  return (
    <div class="review__map">
      <TagField
        autoFocus
        allowNew={false}
        first={kind}
        on={new Set()}
        label={t("review.name.sameField")}
        placeholder={t("review.name.sameField")}
        newRow={newTagRow(kind)}
        onAdd={pick}
      />
      {chosen && mapRefused(group, chosen) ? <Refused group={group} tag={chosen} /> : null}
      {chosen && !mapRefused(group, chosen) ? <Becomes group={group} tag={chosen} /> : null}
    </div>
  );
}

export interface ChosenProps {
  group: ReviewGroup;
  tag: Tag;
}

/** The refusal: a stated artist is never another name of a character. */
function Refused({ group, tag }: ChosenProps): JSX.Element {
  return (
    <>
      <Banner tone="warn" title={t("review.name.refused", { name: group.name, kind: kindA(group.type) })}>
        {t("review.name.refusedBody", { tag: tag.name, kind: kindA(tag.type) })}
      </Banner>
      <div class="review__actions">
        <Button size="sm" variant="primary" onClick={() => void answers.createAsStated()}>
          {t("review.name.createAs", { name: group.name, kind: kindA(group.type) })}
        </Button>
        <Button size="sm" variant="quiet" onClick={() => void answers.notATag()}>
          {t("review.name.not")}
        </Button>
      </div>
    </>
  );
}

/** A guessed kind: what the answer does, said before the button. */
function Becomes({ group, tag }: ChosenProps): JSX.Element {
  return (
    <div class="review__actions">
      <span class="hint">
        {t("review.name.becomes", { name: group.name, tag: tag.name, kind: kindWord(tag.type) })}
      </span>
      <Button size="sm" variant="primary" onClick={() => void answers.mapTo(tag)}>
        {t("review.name.mapTo")}
      </Button>
    </div>
  );
}

/** What the description model read the name as, when it read it as a tag: one click makes it another name for that tag (board 92, Q4). */
function NameRead({ group }: ReviewNameProps): JSX.Element | null {
  const [read, setRead] = useState<api.NameRead | null>(null);
  useEffect(() => {
    let live = true;
    setRead(null);
    void api.nameRead(group.key).then(
      (r) => live && setRead(r),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [group.key]);
  const tag = read && read.tag !== 0 ? tagById(read.tag) : undefined;
  if (!read || !tag) return null;
  const values = { tag: tag.name, count: read.files, files: group.files, kind: kindWord(tag.type) };
  return (
    <Banner
      title={t("review.name.read.title", values)}
      action={t("review.name.read.action", { tag: tag.name })}
      onAction={() => void answers.mapTo(tag)}
    >
      {t("review.name.read.body", values)}
    </Banner>
  );
}

/** For an artist name: the characters its files show, the most files first; context, not a reason. */
function Shows(): JSX.Element {
  const ids = review.fileIds();
  const [counts, setCounts] = useState<readonly api.TagCount[]>([]);
  const idsKey = ids.join(",");
  useEffect(() => {
    let live = true;
    if (ids.length > 0)
      void api.tagCounts(ids).then(
        (c) => live && setCounts(c),
        () => undefined,
      );
    return () => {
      live = false;
    };
  }, [idsKey]);
  const items = counts
    .map((c) => ({ tag: tagById(c.tag), count: c.count }))
    .filter((c) => c.tag?.type === "character")
    .sort((a, b) => b.count - a.count)
    .map((c) => ({ name: c.tag?.name ?? "", count: formatNumber(c.count) }));
  return (
    <div class="review__shows">
      <RelationList title={t("review.name.shows")} items={items.slice(0, 5)} empty={t("review.name.showsNone")} />
      <span class="hint">{t("review.name.showsNote")}</span>
    </div>
  );
}
