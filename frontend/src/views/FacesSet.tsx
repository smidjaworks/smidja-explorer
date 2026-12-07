// The right of the Faces tab (board 151): the set chosen, its faces cut out
// of their photos' thumbnails at 96 px. A click selects one, Ctrl and Shift
// as in every grid, a double click or Enter opens its photo. The answers
// are the SelectionBar's, for the faces selected, and Name… at the bottom
// for a whole group, with its More (Hide these faces); Show again for a
// group hidden. Only layout is written here.

import type { JSX } from "preact";
import type * as api from "../api";
import { findWithShown } from "../facefind";
import * as fv from "../faceview";
import { formatNumber, formatPercent, t } from "../i18n";
import { isCommand, run } from "../commands";
import { hintPartsOf } from "../commandtext";
import { lookInFaces } from "../looks";
import * as sel from "../selection";
import { tagById } from "../tagging";
import { Button, Heading, KeyHints, MenuButton, SelectionBar, type KeyHint, type MenuEntry } from "../ui";
import { commandItem } from "./commandLines";
import { FaceCut } from "./FaceCut";
import { ShowMore } from "./ShowMore";
import { TagField } from "./TagField";

/** The side of a face in the grid. */
const GRID_FACE = 96;

/** A person's name by its tag: as the list has it, else as the vocabulary does. */
const nameOf = (tag: number): string =>
  fv.overview.value?.people.find((p) => p.tag === tag)?.name ?? tagById(tag)?.name ?? "";

/** The set chosen: its heading, its faces, what can be done with them. */
export function FacesSet(): JSX.Element | null {
  const set = fv.chosen.value;
  const list = fv.faces.value;
  if (!set) return null;
  return (
    <section class="panel tool__main faces__set" aria-label={t("faceview.set")}>
      <SetHeading set={set} />
      {list === null ? null : <Grid set={set} list={list} />}
      <ShowMore
        left={fv.total.value - (list?.length ?? 0)}
        page={fv.PAGE}
        label={(count) => t("faceview.more", { count })}
        onMore={() => void fv.more()}
      />
      <Answers set={set} />
      <Naming />
      <KeyHints items={keyHints()} aria-label={t("faceview.keys")} />
      {set.kind === "group" ? <GroupFoot /> : null}
      {set.kind === "hidden" ? <HiddenFoot /> : null}
    </section>
  );
}

export interface SetProps {
  set: api.FaceSet;
}

/** The set's heading and what it holds. */
function SetHeading({ set }: SetProps): JSX.Element {
  const n = fv.total.value;
  switch (set.kind) {
    case "group":
    case "hidden":
      return (
        <Heading title={t("faceview.group.title", { count: n })}>
          {t("faceview.group.body", { photos: t("faceview.summary.photos", { count: photosOf(fv.faces.value) }) })}
        </Heading>
      );
    case "person":
      return (
        <Heading title={nameOf(set.tag)} meta={t("faceview.person.kind")}>
          {t("faceview.person.body", { count: n })}
        </Heading>
      );
    case "waiting":
      return <Heading title={t("faceview.waiting")}>{t("faceview.waiting.body", { count: n })}</Heading>;
    default:
      return <OtherHeading kind={set.kind} count={n} />;
  }
}

export interface OtherHeadingProps {
  kind: Exclude<api.FaceSetKind, "group" | "hidden" | "person" | "waiting">;
  count: number;
}

/** The heading of a set of the others. */
function OtherHeading({ kind, count }: OtherHeadingProps): JSX.Element {
  const words: Record<OtherHeadingProps["kind"], () => [string, string]> = {
    loose: () => [t("faceview.others.loose"), t("faceview.loose.body", { count })],
    small: () => [t("faceview.others.small"), t("faceview.small.body", { count })],
    unread: () => [t("faceview.others.unread"), t("faceview.unread.body", { count })],
    failed: () => [t("faceview.others.failed"), t("faceview.failed.body", { count })],
  };
  const [title, body] = words[kind]();
  return <Heading title={title}>{body}</Heading>;
}

/** How many photos the faces are in. */
const photosOf = (list: readonly api.ShownFace[] | null): number => new Set((list ?? []).map((f) => f.file.id)).size;

export interface GridProps extends SetProps {
  list: readonly api.ShownFace[];
}

/** The faces: under a person, those that wait first under their own heading, then the person's own. */
function Grid({ set, list }: GridProps): JSX.Element {
  const waits = set.kind === "person" ? list.filter((f) => f.score > 0).length : 0;
  if (waits === 0 || waits === list.length) return <FaceGrid list={list} from={0} label={t("faceview.set")} />;
  return (
    <>
      <Heading level={4} title={t("faceview.waiting")} count={formatNumber(waits)} />
      <FaceGrid list={list.slice(0, waits)} from={0} label={t("faceview.waiting")} />
      <Heading level={4} title={t("faceview.person.faces", { name: nameOf(set.tag) })} />
      <FaceGrid list={list.slice(waits)} from={waits} label={t("faceview.person.faces", { name: nameOf(set.tag) })} />
    </>
  );
}

export interface FaceGridProps {
  list: readonly api.ShownFace[];
  /** The place of the first in the set's faces. */
  from: number;
  label: string;
}

/** A grid of faces; each a press that selects, a double click that opens its photo. */
function FaceGrid({ list, from, label }: FaceGridProps): JSX.Element {
  const picked = fv.selection.value;
  return (
    <div class="faces__grid" role="listbox" aria-multiselectable="true" aria-label={label}>
      {list.map((f, i) => (
        <GridFace key={`${f.file.id}:${f.number}`} face={f} index={from + i} selected={sel.has(picked, from + i)} />
      ))}
    </div>
  );
}

export interface GridFaceProps {
  face: api.ShownFace;
  index: number;
  selected: boolean;
}

/** One face of the grid, with the match's score under a face that waits. */
function GridFace({ face, index, selected }: GridFaceProps): JSX.Element {
  const label = t("faceview.face", { index: formatNumber(index + 1), total: formatNumber(fv.total.value) });
  return (
    <span
      class={fv.selection.value.cursor === index ? "faces__face is-cursor" : "faces__face"}
      onDblClick={() => lookInFaces(index)}
    >
      <FaceCut
        file={face.file}
        box={face.box}
        width={face.width}
        height={face.height}
        size={GRID_FACE}
        selected={selected}
        aria-label={label}
        onClick={(e) => fv.click(index, e)}
      />
      {face.score > 0 ? (
        <span class="faces__score">
          {t("faceview.face.score", { name: nameOf(face.tag), score: formatPercent(face.score) })}
        </span>
      ) : null}
    </span>
  );
}

/** The answers for the faces selected, by the set's kind. */
function Answers({ set }: SetProps): JSX.Element | null {
  const picked = fv.selectedFaces();
  if (picked.length === 0) return null;
  return (
    <SelectionBar
      summary={t("faceview.selected", { count: picked.length })}
      aria-label={t("faceview.selected.label")}
      moreLabel={t("faceview.selected.more")}
    >
      <AnswerButtons set={set} picked={picked} />
      <Button size="sm" variant="plain" onClick={() => fv.clearSelection()}>
        {t("faceview.clear")}
      </Button>
    </SelectionBar>
  );
}

export interface AnswerButtonsProps extends SetProps {
  picked: readonly api.ShownFace[];
}

/** The buttons of the bar for what is selected. */
function AnswerButtons({ set, picked }: AnswerButtonsProps): JSX.Element {
  const waits = picked.filter((f) => f.score > 0);
  const said = picked.some((f) => f.said);
  const readable = !["small", "unread", "failed"].includes(set.kind);
  const one = picked.length === 1 ? picked[0] : undefined;
  return (
    <>
      {waits.length > 0 ? <WaitAnswers face={waits[0]} /> : null}
      {readable ? (
        <Button size="sm" icon="tag" onClick={() => (fv.naming.value = "selected")}>
          {t("faceview.thisIs")}
        </Button>
      ) : null}
      {set.kind === "group" ? (
        <Button size="sm" onClick={() => void fv.apart()}>
          {t("faceview.apart")}
        </Button>
      ) : null}
      {said ? (
        <Button size="sm" onClick={() => void fv.clearAnswer()}>
          {t("faceview.clearAnswer")}
        </Button>
      ) : null}
      {one && readable ? (
        <Button size="sm" onClick={() => void findWithShown(one)}>
          {t("faceview.findWith")}
        </Button>
      ) : null}
    </>
  );
}

export interface WaitAnswersProps {
  /** The first face selected that waits: its person names the buttons. */
  face: api.ShownFace | undefined;
}

/** Yes and Not on faces the match suggests. */
function WaitAnswers({ face }: WaitAnswersProps): JSX.Element | null {
  if (!face) return null;
  const name = nameOf(face.tag);
  return (
    <>
      <Button size="sm" icon="check" onClick={() => void fv.answer("yes")}>
        {t("faceview.yes", { name })}
      </Button>
      <Button size="sm" onClick={() => void fv.answer("no")}>
        {t("faceview.not", { name })}
      </Button>
    </>
  );
}

/** The field of Name… or This is…: a person chosen, or one made of the name typed; Escape or Cancel puts it away. */
function Naming(): JSX.Element | null {
  const scope = fv.naming.value;
  if (scope === null) return null;
  const onKey = (e: KeyboardEvent): void => {
    if (e.key !== "Escape") return;
    e.stopPropagation();
    fv.naming.value = null;
  };
  return (
    <div class="faces__naming" onKeyDown={onKey}>
      <TagField
        on={new Set<number>()}
        allowNew={false}
        only="person"
        autoFocus
        labelShown
        label={t(scope === "group" ? "faceview.name.label" : "faceview.thisIs.label")}
        placeholder={t("faces.field.placeholder")}
        newRow={(name) => ({ label: t("faces.field.new", { name }), hint: t("faces.field.new.hint") })}
        onAdd={(who) => void fv.name(who)}
      />
      <Button size="xs" variant="plain" onClick={() => (fv.naming.value = null)}>
        {t("faces.field.cancel")}
      </Button>
    </div>
  );
}

/** The lines of a group's More (board 151, section 13): Name…, Open the photos, then Hide these faces. */
function groupMenu(): MenuEntry<string>[] {
  return [
    commandItem("faces", "name", { label: t("faceview.name"), active: true }),
    commandItem("faces", "openPhotos"),
    "-",
    commandItem("faces", "hide"),
  ];
}

/** Runs a line of a group's More. */
function runGroupLine(value: string): void {
  if (isCommand("faces", value)) run("faces", value);
}

/** Under a group: what Name… does, its More, Open the photos, and Name…. */
function GroupFoot(): JSX.Element {
  return (
    <div class="faces__foot">
      <span class="hint faces__foot-hint">{t("faceview.name.hint", { count: fv.total.value })}</span>
      <MenuButton
        icon="menu"
        iconOnly
        aria-label={t("faceview.groupMore")}
        items={groupMenu()}
        onSelect={runGroupLine}
        align="end"
      />
      <Button onClick={fv.openPhotos}>{t("faceview.openPhotos")}</Button>
      <Button variant="primary" icon="tag" onClick={() => (fv.naming.value = "group")}>
        {t("faceview.name")}
      </Button>
    </div>
  );
}

/** Under a group hidden: Open the photos, and Show again in place of Name…. */
function HiddenFoot(): JSX.Element {
  return (
    <div class="faces__foot">
      <Button onClick={fv.openPhotos}>{t("faceview.openPhotos")}</Button>
      <Button variant="primary" onClick={() => void fv.showGroup()}>
        {t("faceview.show")}
      </Button>
    </div>
  );
}

/** The keys of the tab, each with its binding. */
function keyHints(): KeyHint[] {
  const hint = (id: Parameters<typeof hintPartsOf<"faces">>[1], text: string): KeyHint => ({
    keys: hintPartsOf("faces", id),
    text,
  });
  return [
    hint("next", t("faceview.keys.choose")),
    hint("nextFace", t("faceview.keys.move")),
    hint("toggle", t("help.toggle")),
    hint("name", t("faceview.keys.name")),
    hint("yes", t("faceview.keys.yes")),
    hint("apart", t("faceview.keys.apart")),
    hint("open", t("faceview.keys.open")),
  ];
}
