// The identity of the chosen tag in the tag manager (boards 32 and 38, ADR
// 0049): its other names as chips, each saying where it came from, marked
// when it is to check, with "This is a different tag…" in its menu; the
// refusals of "Add a name"; a character's series as chips and a series'
// characters; the relations worked out from the confirmed tags, a row
// opening the files with both tags; and the split dialog. The only markup
// written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { ApiError, OtherName as AliasDTO, Relation, Tag, TagKind } from "../api";
import { errorText, formatNumber, t, textFor } from "../i18n";
import { KINDS } from "../kinds";
import { showTaggedWith } from "../tabs";
import * as tm from "../tagmanager";
import { Button, Chip, Dialog, Field, Menu, Picker, RelationList, type MenuEntry } from "../ui";
import { kindA, kindName, kindWord } from "./kindText";
import { TagField } from "./TagField";

export interface IdentityProps {
  tag: Tag;
}

/** The rows a relation shows before "and N more". */
const ROWS = 5;

/** Where an other name came from, as its chip's tooltip: "Answered in Review · pixiv". */
function originText(alias: AliasDTO): string {
  const origin = textFor(`tags.origin.${alias.origin || "legacy"}`) ?? "";
  return alias.site === "" ? origin : t("tagman.aliasOrigin", { origin, site: alias.site });
}

/** The other names as chips, the field that adds one, and its refusals. */
export function OtherNames({ tag }: IdentityProps): JSX.Element {
  const names = tag.otherNames ?? [];
  return (
    <div class="tagman__aliases">
      <span class="tagman__note">{t("tagman.aliases")}</span>
      {names.length > 0 ? (
        <div class="tagman__chips">
          {names.map((alias) => (
            <OtherName key={alias.text} tag={tag} alias={alias} />
          ))}
        </div>
      ) : null}
      <AddName />
    </div>
  );
}

export interface OtherNameProps {
  tag: Tag;
  alias: AliasDTO;
}

/** One other name: its origin in the tooltip, the mark when it is to check, a menu with "This is a different tag…" and Remove. */
function OtherName({ tag, alias }: OtherNameProps): JSX.Element {
  const [open, setOpen] = useState(false);
  const items: MenuEntry<"split" | "remove">[] = [
    { value: "split", label: t("tagman.aliasMenu.split") },
    "-",
    { value: "remove", label: t("tagman.aliasMenu.remove") },
  ];
  const pick = (what: "split" | "remove"): void => {
    setOpen(false);
    if (what === "split") tm.askSplit(tag, alias.text);
    else void tm.removeAlias(alias.text);
  };
  return (
    <span class="tagman__alias">
      <Chip
        title={originText(alias)}
        warning={alias.suspect}
        warningLabel={t("tagman.checks")}
        onMenu={() => setOpen(!open)}
        menuLabel={t("tagman.aliasMenu", { alias: alias.text })}
        menuOpen={open}
      >
        {alias.text}
      </Chip>
      {open ? (
        <Menu
          autoFocus
          aria-label={t("tagman.aliasMenu", { alias: alias.text })}
          items={items}
          onSelect={pick}
          onClose={() => setOpen(false)}
        />
      ) : null}
    </span>
  );
}

/** Why an other name was refused, in words: the tag of another kind that has the name, or the kind the sources state. */
function refusalText(e: ApiError): string {
  const v = e.values ?? {};
  const kind = String(v.kind ?? "");
  if (e.reason === "alias_is_tag") return t("tagman.aliasIsTag", { kind: kindWord(kind), name: String(v.name ?? "") });
  if (e.reason === "alias_kind_stated")
    return t("tagman.aliasStated", { kind: kindA(kind), count: Number(v.count ?? 0) });
  return errorText(e);
}

/** "Add a name": a refused one says why under the field; one the sources state as another kind offers "Add it anyway". It takes the cursor on a tag just made (board 49). */
function AddName(): JSX.Element {
  const [text, setText] = useState("");
  const problem = tm.aliasProblem.value;
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (tm.justMade.value === 0 || tm.justMade.value !== tm.chosen.value) return;
    tm.justMade.value = 0;
    form.current?.querySelector("input")?.focus();
  }, [tm.justMade.value]);
  const add = (anyway: boolean): void => void tm.addAlias(text, anyway).then((done) => done && setText(""));
  const submit = (event: Event): void => {
    event.preventDefault();
    add(false);
  };
  return (
    <form onSubmit={submit} ref={form}>
      <Field
        icon="plus"
        aria-label={t("tagman.aliasAdd")}
        placeholder={t("tagman.aliasAdd")}
        spellcheck={false}
        value={text}
        {...(problem ? { error: refusalText(problem) } : {})}
        hint={t("tagman.aliasHint")}
        onChange={setText}
      />
      {problem?.reason === "alias_kind_stated" ? (
        <div class="tagman__row-actions">
          <Button size="sm" onClick={() => add(true)}>
            {t("tagman.aliasAnyway")}
          </Button>
        </div>
      ) : null}
    </form>
  );
}

/** A character's series as chips, each taken off by its cross, and "Add a series" with a field of the series. */
export function SeriesChips({ tag }: IdentityProps): JSX.Element {
  const [adding, setAdding] = useState(false);
  const add = (series: Tag | string): void => {
    setAdding(false);
    if (typeof series !== "string") void tm.addSeries(series.id);
  };
  return (
    <div class="tagman__aliases">
      <span class="tagman__note">{t("tagman.series")}</span>
      <div class="tagman__chips">
        {(tag.series ?? []).map((id) => {
          const name = tm.tagById(id)?.name ?? "";
          return (
            <Chip key={id} removeLabel={t("tagman.series.remove", { name })} onRemove={() => void tm.removeSeries(id)}>
              {name}
            </Chip>
          );
        })}
        {adding ? null : (
          <Button size="xs" variant="plain" icon="plus" onClick={() => setAdding(true)}>
            {t("tagman.series.add")}
          </Button>
        )}
      </div>
      {adding ? (
        <TagField
          autoFocus
          allowNew={false}
          only="series"
          on={new Set(tag.series ?? [])}
          label={t("tagman.series.field")}
          onAdd={add}
        />
      ) : null}
    </div>
  );
}

/** The relations of the tag: a series' characters as chips with counts, the others as lists of five, a row opening the files with both. */
export function Relations({ tag }: IdentityProps): JSX.Element | null {
  useEffect(() => void tm.loadRelations(tag.id), [tag.id, tag.count]);
  const list = tm.relations.value.filter((r) => r.relation !== "series" && r.tags.length > 0);
  if (list.length === 0) return null;
  return (
    <div class="tagman__relations">
      {list.map((r) =>
        r.relation === "characters" ? (
          <Characters key={r.relation} relation={r} />
        ) : (
          <RelationRows key={r.relation} tag={tag} relation={r} />
        ),
      )}
      <span class="hint">{t("tagman.relation.about")}</span>
    </div>
  );
}

export interface RelationProps {
  relation: Relation;
}

/** A series' characters, as chips with how many files each has. */
function Characters({ relation }: RelationProps): JSX.Element {
  return (
    <div class="tagman__aliases">
      <span class="tagman__note">{t("tagman.characters")}</span>
      <div class="tagman__chips">
        {relation.tags.map((r) => {
          const tag = tm.tagById(r.tag);
          return (
            <Chip key={r.tag} count={formatNumber(tag?.count ?? 0)} onClick={() => tm.choose(r.tag)}>
              {tag?.name ?? ""}
            </Chip>
          );
        })}
      </div>
    </div>
  );
}

export interface RelationRowsProps {
  tag: Tag;
  relation: Relation;
}

/** One relation: five rows, then "and N more"; a row opens the files with both tags. */
function RelationRows({ tag, relation }: RelationRowsProps): JSX.Element {
  const [all, setAll] = useState(false);
  const rows = all ? relation.tags : relation.tags.slice(0, ROWS);
  const more = relation.tags.length - rows.length + (all ? 0 : relation.more);
  const items = rows.map((r) => ({ name: tm.tagById(r.tag)?.name ?? "", count: formatNumber(r.files) }));
  return (
    <RelationList
      title={textFor(`tags.relation.${relation.relation}`) ?? relation.relation}
      items={items}
      onOpen={(i) => void showTaggedWith([tag.id, rows[i]?.tag ?? 0])}
      {...(more > 0 ? { moreLabel: t("tagman.more", { count: more }), onMore: () => setAll(true) } : {})}
    />
  );
}

/** "Make “xyz” a separate tag": the name and kind, the kind preset; the confirm names what it does. */
export function SplitDialog(): JSX.Element | null {
  const open = tm.splitting.value;
  if (!open) return null;
  return <SplitForm key={`${open.tag.id}:${open.alias}`} open={open} />;
}

export interface SplitFormProps {
  open: tm.Splitting;
}

/** The dialog's fields. */
function SplitForm({ open }: SplitFormProps): JSX.Element {
  const [name, setName] = useState(open.alias);
  const [kind, setKind] = useState<TagKind>(open.kind);
  const [picking, setPicking] = useState(false);
  const items = KINDS.map((k): MenuEntry<TagKind> => ({ value: k, label: kindName(k), active: k === kind }));
  return (
    <Dialog
      title={t("tagman.split.title", { alias: open.alias })}
      confirm={t("tagman.split.confirm")}
      cancel={t("tagman.split.cancel")}
      onConfirm={() => void tm.split(name, kind)}
      onCancel={() => (tm.splitting.value = null)}
    >
      <div class="tagman__split">
        <Field label={t("tagman.split.name")} value={name} spellcheck={false} onChange={setName} />
        <div class="tagman__choice">
          <span class="tagman__note">{t("tagman.split.kind")}</span>
          <Picker value={kindName(kind)} expanded={picking} onClick={() => setPicking(!picking)} />
          {picking ? (
            <Menu
              autoFocus
              aria-label={t("tagman.split.kind")}
              items={items}
              onSelect={(k) => {
                setKind(k);
                setPicking(false);
              }}
              onClose={() => setPicking(false)}
            />
          ) : null}
        </div>
        {open.stated > 0 ? (
          <span class="hint">{t("tagman.split.stated", { kind: kindA(open.kind), count: open.stated })}</span>
        ) : null}
        <span class="hint">{t("tagman.split.body", { tag: open.tag.name, alias: open.alias })}</span>
      </div>
    </Dialog>
  );
}
