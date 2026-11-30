// The chosen tag in the tag manager (design boards 32 and 38): its name,
// its files and suggested files, kind and series, its other names, its description, how it is scored
// (phase 4) with "Find images for this tag", and what can be done with it.
// Every change is saved at once: a name on Enter or on leaving the field, a
// description on leaving it. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Tag, TagKind } from "../api";
import { errorText, formatNumber, formatPercent, formatShortDateTime, t } from "../i18n";
import { nameOf } from "../modelnames";
import { findImagesFor, reviewTag, showTagged } from "../tabs";
import * as tm from "../tagmanager";
import * as scoring from "../tagscoring";
import { Button, Chip, Field, Menu, Picker, PropertyList, type MenuEntry } from "../ui";
import { kindName, TagField } from "./TagField";

export interface TagPanelProps {
  tag: Tag;
}

/** Everything about one tag. */
export function TagPanel({ tag }: TagPanelProps): JSX.Element {
  return (
    <div class="tagman__tag">
      <NameField key={tag.name} tag={tag} />
      <Counts tag={tag} />
      <KindPicker tag={tag} />
      {tag.type === "character" ? <SeriesPicker tag={tag} /> : null}
      <Aliases tag={tag} />
      <Description key={tag.description} tag={tag} />
      {scoring.shown() ? <Scoring tag={tag} /> : null}
      <Actions tag={tag} />
    </div>
  );
}

/** On how many files the tag is, confirmed and only suggested. */
function onFiles({ count, suggested }: Tag): string {
  if (suggested === 0) return count === 0 ? t("tagman.onNoFile") : t("tagman.onFiles", { count });
  if (count === 0) return t("tagman.onNoFileSuggested", { count: suggested });
  return t("tagman.onFilesSuggested", { count, suggested: formatNumber(suggested) });
}

/** The counts, and "Review N suggested", which opens the review tab on the tag. */
function Counts({ tag }: TagPanelProps): JSX.Element {
  return (
    <div class="tagman__counts">
      <span class="tagman__note">{onFiles(tag)}</span>
      {tag.suggested > 0 ? (
        <Button size="sm" variant="plain" onClick={() => reviewTag(tag.id)}>
          {t("tagman.reviewSuggested", { count: tag.suggested })}
        </Button>
      ) : null}
    </div>
  );
}

/** What leaving a part of the panel does: called once the focus has left it altogether. */
const onLeave =
  (done: () => void) =>
  (event: FocusEvent): void => {
    const to = event.relatedTarget;
    if (!(to instanceof Node) || !(event.currentTarget instanceof Node) || !event.currentTarget.contains(to)) done();
  };

/** The name: saved on Enter and on leaving the field; a name taken in the kind offers the merge. */
function NameField({ tag }: TagPanelProps): JSX.Element {
  const [text, setText] = useState(tag.name);
  const taken = tm.nameTaken.value;
  const save = (): void => void tm.rename(text);
  const submit = (event: Event): void => {
    event.preventDefault();
    save();
  };
  return (
    <form class="tagman__name" onSubmit={submit} onFocusOut={onLeave(save)}>
      <Field
        label={t("tagman.name")}
        spellcheck={false}
        value={text}
        {...(taken ? { error: t("tagman.nameTaken", { kind: kindName(taken.type), name: taken.name }) } : {})}
        onChange={setText}
      />
      {taken ? (
        <div class="tagman__row-actions">
          <Button size="sm" onClick={() => void tm.merge(taken)}>
            {t("tagman.mergeIntoIt")}
          </Button>
        </div>
      ) : null}
    </form>
  );
}

export interface ChoiceProps<V extends string | number> {
  label: string;
  value: string;
  items: MenuEntry<V>[];
  onSelect: (value: V) => void;
}

/** A label over a picker whose list opens under it. */
function Choice<V extends string | number>({ label, value, items, onSelect }: ChoiceProps<V>): JSX.Element {
  const [open, setOpen] = useState(false);
  const pick = (v: V): void => {
    setOpen(false);
    onSelect(v);
  };
  return (
    <div class="tagman__choice">
      <span class="tagman__note">{label}</span>
      <Picker value={value} expanded={open} onClick={() => setOpen(!open)} />
      {open ? <Menu autoFocus aria-label={label} items={items} onSelect={pick} onClose={() => setOpen(false)} /> : null}
    </div>
  );
}

/** The kind; one whose name is taken offers the merge, as a rename does. */
function KindPicker({ tag }: TagPanelProps): JSX.Element {
  const items = tm.KINDS.map((kind): MenuEntry<TagKind> => ({
    value: kind,
    label: kindName(kind),
    active: kind === tag.type,
  }));
  return (
    <Choice label={t("tagman.kind")} value={kindName(tag.type)} items={items} onSelect={(k) => void tm.setKind(k)} />
  );
}

/** A character's series, or none. */
function SeriesPicker({ tag }: TagPanelProps): JSX.Element {
  const list = tm.series(tm.tags.value);
  const first = tm.firstSeries(tag);
  const items: MenuEntry<number>[] = [
    { value: 0, label: t("tagman.noSeries"), active: first === 0 },
    ...list.map((x) => ({ value: x.id, label: x.name, active: x.id === first })),
  ];
  const name = list.find((x) => x.id === first)?.name ?? t("tagman.noSeries");
  return <Choice label={t("tagman.series")} value={name} items={items} onSelect={(id) => void tm.setSeries(id)} />;
}

/** The other names as chips that come off, and the field that adds one. */
function Aliases({ tag }: TagPanelProps): JSX.Element {
  const [text, setText] = useState("");
  const problem = tm.aliasProblem.value;
  const submit = (event: Event): void => {
    event.preventDefault();
    void tm.addAlias(text).then((done) => done && setText(""));
  };
  return (
    <div class="tagman__aliases">
      <span class="tagman__note">{t("tagman.aliases")}</span>
      {(tag.aliases ?? []).length > 0 ? (
        <div class="tagman__chips">
          {(tag.aliases ?? []).map((alias) => (
            <Chip
              key={alias}
              onRemove={() => void tm.removeAlias(alias)}
              removeLabel={t("tagman.aliasRemove", { alias })}
            >
              {alias}
            </Chip>
          ))}
        </div>
      ) : null}
      <form onSubmit={submit}>
        <Field
          icon="plus"
          aria-label={t("tagman.aliasAdd")}
          placeholder={t("tagman.aliasAdd")}
          spellcheck={false}
          value={text}
          {...(problem ? { error: errorText(problem) } : {})}
          hint={t("tagman.aliasHint")}
          onChange={setText}
        />
      </form>
    </div>
  );
}

/** What an image with the tag shows; saved on leaving the field. */
function Description({ tag }: TagPanelProps): JSX.Element {
  const [text, setText] = useState(tag.description);
  return (
    <div onFocusOut={onLeave(() => void tm.describe(text))}>
      <Field multiline label={t("tagman.description")} value={text} onChange={setText} />
    </div>
  );
}

/** Merge, show the files, delete; the merge first asks which tag to merge into. */
function Actions({ tag }: TagPanelProps): JSX.Element {
  return (
    <div class="tagman__tag-actions">
      <div class="tagman__row-actions">
        <Button size="sm" onClick={() => (tm.choosingTarget.value = !tm.choosingTarget.value)}>
          {t("tagman.merge")}
        </Button>
        <Button size="sm" variant="quiet" onClick={() => void showTagged(tag.id)}>
          {t("tagman.showFiles")}
        </Button>
        <Button size="sm" variant="quiet" onClick={() => void tm.remove(tag)}>
          {t("tagman.delete")}
        </Button>
      </div>
      {tm.choosingTarget.value ? (
        <TagField
          autoFocus
          allowNew={false}
          on={new Set([tag.id])}
          placeholder={t("tagman.mergeTarget")}
          onAdd={(into) => typeof into !== "string" && void tm.merge(into)}
        />
      ) : null}
    </div>
  );
}

// ---- how the tag is scored (board 38, phase 4) ----

/** The table's words of how a tag is scored: "From 412 examples", "From its description", "Not scored: 2 of 5 examples". */
export function scoredText(sc: scoring.Scored): string {
  if (sc.how === "examples") return t("tagman.scored.examples", { count: sc.examples });
  if (sc.how === "description") return t("tagman.scored.description");
  return t("tagman.scored.none", { have: sc.examples, need: sc.needed });
}

/** The panel's longer words of how it is scored. */
function scoredLong(sc: scoring.Scored): string {
  if (sc.how === "examples")
    return t("tagman.scored.examplesLong", { count: sc.examples, rejected: sc.rule?.negatives ?? 0 });
  if (sc.how === "description") return t("tagman.scored.descriptionLong", { need: sc.needed });
  return t("tagman.scored.noneLong", { have: sc.examples, need: sc.needed });
}

/** The rows: scored, when the rule was fitted and for which model, and from what score it suggests. */
function scoringRows(sc: scoring.Scored): { label: string; value: string }[] {
  const rows = [{ label: t("tagman.scoring.scored"), value: scoredLong(sc) }];
  const rule = sc.rule;
  if (rule && rule.fittedMs > 0) {
    const fitted = t("tagman.scoring.fittedFor", {
      time: formatShortDateTime(rule.fittedMs),
      model: nameOf(scoring.state.value?.embedder ?? ""),
    });
    rows.push({
      label: t("tagman.scoring.fitted"),
      value: rule.due ? t("tagman.scoring.again", { text: fitted }) : fitted,
    });
  }
  if (rule && rule.suggestsAt > 0)
    rows.push({
      label: t("tagman.scoring.suggests"),
      value: t("tagman.scoring.from", { score: formatPercent(rule.suggestsAt) }),
    });
  return rows;
}

/** How the tag is scored, and "Find images for this tag" once it can be. */
function Scoring({ tag }: TagPanelProps): JSX.Element {
  const sc = scoring.scoredOf(tag);
  return (
    <div class="tagman__counts tagman__scoring">
      <PropertyList items={scoringRows(sc)} />
      {sc.how === "none" ? null : (
        <Button size="sm" onClick={() => findImagesFor(tag.id)}>
          {t("tagmatch.find")}
        </Button>
      )}
    </div>
  );
}
