// The left of the People tab (boards 163 and 214), as Review's list: the
// Banner of the faces that came while the list held still, the Status
// line while suggestions are made again (board 214, section 6), the find of a
// person (Ctrl K) with Groups, Shown or Hidden, as its filter, and the
// kind's Table, sorted by its headers: Named (a person's face at 16 px in
// the name, Wait, Off for a person with Recognise by face off, a mute …
// after the count of one whose suggestions are made again, and Faces),
// the groups To name (Group, Photos, Faces; Ctrl and a click pick two to
// keep apart, the SelectionBar under it says so) or The others, with Marked
// not a face among them (board 212). A row shows its set in the middle.
// Only layout is written here.

import type { JSX } from "preact";
import type * as api from "../api";
import { faceCrop } from "../facecrop";
import * as answers from "../faceanswers";
import * as fp from "../faceparts";
import * as fv from "../faceview";
import { isMatching, updating } from "../facematching";
import { formatNumber, t } from "../i18n";
import { thumbUrl } from "../picture";
import {
  Banner,
  Button,
  FaceCutout,
  SelectionBar,
  Status,
  Table,
  type ListCell,
  type TableColumn,
  type TableEmpty,
  type TableRow,
} from "../ui";
import { ListFind, type FindFilter } from "./ListFind";

/** The side of a person's or a group's face in a row of the list. */
const ROW_FACE = 16;

export interface FacesListProps {
  overview: api.FacesOverview;
}

/** The Banner, the find and the kind's table. */
export function FacesList({ overview }: FacesListProps): JSX.Element {
  const kind = fv.kind.value;
  return (
    <section class="panel tool__side dupes__list faces__list" aria-label={t("faceview.list")}>
      <Arrived />
      {updating() ? <Status tone="warn">{t("faceview.updating")}</Status> : null}
      <ListFind
        scope="faces"
        label={t("faceview.find")}
        text={fv.find.value}
        onText={(text) => void fv.findText(text)}
        filters={kind === "toname" ? [groupsFilter(overview)] : []}
      />
      {kind === "people" ? <People overview={overview} /> : null}
      {kind === "toname" ? <Groups overview={overview} /> : null}
      {kind === "others" ? <Others overview={overview} /> : null}
    </section>
  );
}

/** While the list holds still: how many faces came since it was read, whether new suggestions wait, and Show them (board 163, section 8). */
function Arrived(): JSX.Element | null {
  const count = fv.arrived.value;
  const news = fv.suggested.value;
  if (count === 0 && !news) return null;
  return (
    <Banner action={t("review.arrived.show", { count: news ? 2 : count })} onAction={() => void fv.showArrived()}>
      {arrivedText(count, news)}
    </Banner>
  );
}

/** What the Banner says came: faces, new suggestions, or both. */
function arrivedText(count: number, news: boolean): string {
  if (!news) return t("faceview.arrived", { count });
  return count === 0 ? t("faceview.arrived.suggested") : t("faceview.arrived.both", { count });
}

/** The filter Groups: Shown, or Hidden with how many. */
function groupsFilter(o: api.FacesOverview): FindFilter {
  return {
    label: t("faceview.filter.groups"),
    value: fv.hiddenShown.value ? "hidden" : "",
    options: [
      { value: "", label: t("faceview.filter.shown") },
      { value: "hidden", label: t("faceview.filter.hidden", { count: o.hidden.length }) },
    ],
    onChange: (v) => void fv.setHidden(v === "hidden"),
  };
}

/** A face as the name cell of a row: round, 16 px, before the words, as the tag manager's person rows. */
function named(face: api.ShownFace | null | undefined, text: string): ListCell {
  const shows = face && face.file.thumbV !== "" && face.width > 0 && face.height > 0;
  const picture = shows
    ? {
        src: thumbUrl(face.file.id, face.file.thumbV, true),
        place: faceCrop(face.box, face.width, face.height, ROW_FACE),
      }
    : {};
  return {
    text: (
      <span class="faces__named">
        <FaceCutout {...picture} size={ROW_FACE} shape="round" />
        <span class="faces__name">{text}</span>
      </span>
    ),
  };
}

/** A count's column: at the right in count type, most first. */
const COUNT = { width: "var(--column-count)", align: "end", mono: true, sortable: true, first: "descending" } as const;

/** A count in a cell: nothing for none, as Review's Wait. */
const countCell = (n: number, blank = false): ListCell => ({
  text: blank && n === 0 ? "" : formatNumber(n),
  mono: true,
});

/** Waiting of a person whose suggestions are made again: the count there is, then a mute … (board 214, section 6). */
const updatingCell = (n: number): ListCell => ({
  text: (
    <span title={t("faceview.wait.updating")}>
      {n === 0 ? "" : `${formatNumber(n)} `}
      <span class="hint">…</span>
    </span>
  ),
  mono: true,
});

/** A person's Waiting: Off, the count while it is made again, or the count. */
function waitCell(p: api.FacePerson): ListCell {
  if (!p.byFace) return offCell();
  return isMatching(p.tag) ? updatingCell(p.waiting) : countCell(p.waiting, true);
}

/** Waiting of a person with Recognise by face off: Off, in mute, why nothing waits (board 214, B2). */
const offCell = (): ListCell => ({ text: <span class="hint">{t("faceview.wait.off")}</span> });

/** The key of the set shown, when it is of the kind listed. */
function chosenKey(prefix: string): string {
  const set = fp.chosen.value;
  if (!set) return "";
  return `${prefix}:${set.tag}:${set.group.file}:${set.group.face}:${set.kind}`;
}

/** A set's key as a row's. */
const rowKey = (prefix: string, set: api.FaceSet): string =>
  `${prefix}:${set.tag}:${set.group.file}:${set.group.face}:${set.kind}`;

const peopleColumns = (): TableColumn<fv.PeopleSort>[] => [
  { key: "name", label: t("faceview.head.person"), width: "minmax(0, 1fr)", sortable: true },
  { key: "wait", label: t("faceview.head.wait"), ...COUNT, width: "var(--column-count)" },
  { key: "faces", label: t("faceview.head.faces"), ...COUNT },
];

/** The people named, by Wait first: those with suggestions on top (board 163, Q8). */
function People({ overview }: FacesListProps): JSX.Element {
  const people = fv.peopleShown(overview);
  const draw = (p: api.FacePerson): TableRow => ({
    key: rowKey("p", fp.setOf("person", p.tag)),
    cells: [named(p.face, p.name), waitCell(p), countCell(p.faces)],
  });
  return (
    <Table
      aria-label={t("faceview.people")}
      columns={peopleColumns()}
      rows={people}
      draw={draw}
      sort={fv.peopleSort.value}
      onSort={(key, dir) => (fv.peopleSort.value = { key, dir })}
      chosen={chosenKey("p")}
      onChoose={(p) => void fv.choose(fp.setOf("person", p.tag))}
      onOpen={(p) => void fv.choose(fp.setOf("person", p.tag))}
      empty={noPerson()}
      onEmptyAction={() => void fv.findText("")}
    />
  );
}

/** No person: nobody named yet, or none the find keeps (board 163, section 7). */
function noPerson(): TableEmpty {
  const text = fv.find.value.trim();
  if (text === "") return { title: t("faceview.people.nobody") };
  return { title: t("faceview.people.none", { text }), action: t("list.clearFind") };
}

const groupColumns = (): TableColumn<fv.GroupSort>[] => [
  { key: "name", label: t("faceview.head.group"), width: "minmax(0, 1fr)", sortable: true },
  { key: "photos", label: t("faceview.head.photos"), ...COUNT, width: "var(--column-count)" },
  { key: "faces", label: t("faceview.head.faces"), ...COUNT, width: "var(--column-count)" },
];

/** The groups of faces no one is named for, or those hidden; Ctrl and a click pick two to keep apart. */
function Groups({ overview }: FacesListProps): JSX.Element {
  const hidden = fv.hiddenShown.value;
  const groups = fv.groupsShown(overview);
  const setOf = (g: api.FaceGroupRow): api.FaceSet => fp.setOf(hidden ? "hidden" : "group", 0, g.group);
  const draw = (g: api.FaceGroupRow): TableRow => ({
    key: rowKey("g", setOf(g)),
    cells: [named(g.face, t("faceview.group.faces", { count: g.faces })), countCell(g.photos), countCell(g.faces)],
    ...(fv.picked.value.some((p) => fv.sameFace(p, g.group)) ? { selected: true } : {}),
  });
  const choose = (g: api.FaceGroupRow, extend: boolean): void => {
    if (extend && !hidden) fv.pickGroup(g.group);
    else void fv.choose(setOf(g));
  };
  return (
    <>
      <Table
        aria-label={t("faceview.groups")}
        columns={groupColumns()}
        rows={groups}
        draw={draw}
        sort={fv.groupSort.value}
        onSort={(key, dir) => (fv.groupSort.value = { key, dir })}
        chosen={chosenKey("g")}
        onChoose={choose}
        onOpen={(g) => choose(g, false)}
        onClear={() => {
          const had = fv.picked.value.length > 0;
          fv.picked.value = [];
          return had;
        }}
        empty={{ title: t("faceview.groups.none"), body: t("faceview.groups.noneBody") }}
      />
      <Picked total={overview.groups.length} />
    </>
  );
}

export interface PickedProps {
  total: number;
}

/** What the groups picked are for: Not the same person keeps two apart. */
function Picked({ total }: PickedProps): JSX.Element | null {
  const count = fv.picked.value.length;
  if (count === 0) return null;
  return (
    <SelectionBar summary={t("faceview.picked", { count, total })} aria-label={t("faceview.picked.label")}>
      <Button size="sm" disabled={count !== 2} onClick={() => void answers.apart()}>
        {t("faceview.apart")}
      </Button>
      <Button size="sm" variant="primary" onClick={() => (fv.picked.value = [])}>
        {t("faceview.clear")}
      </Button>
    </SelectionBar>
  );
}

/** Each other set's name. */
const OTHER_NAME: Readonly<Record<fv.OtherKind, () => string>> = {
  loose: () => t("faceview.others.loose"),
  small: () => t("faceview.others.small"),
  notface: () => t("faceview.others.notFace"),
  unread: () => t("faceview.others.unread"),
  failed: () => t("faceview.others.failed"),
};

/** The others' columns: which faces and how many. */
const otherColumns = (): TableColumn<"name" | "count">[] => [
  { key: "name", label: t("faceview.head.faces"), width: "minmax(0, 1fr)" },
  { key: "count", label: t("faceview.head.count"), width: "var(--column-count)", align: "end", mono: true },
];

/** The faces in no group and those not read, each a set of its own. */
function Others({ overview }: FacesListProps): JSX.Element {
  const rows = fv.othersShown(overview);
  return (
    <Table
      aria-label={t("faceview.others")}
      columns={otherColumns()}
      rows={rows}
      draw={(x) => ({ key: rowKey("o", fp.setOf(x.kind)), cells: [OTHER_NAME[x.kind](), countCell(x.count)] })}
      chosen={chosenKey("o")}
      onChoose={(x) => void fv.choose(fp.setOf(x.kind))}
      onOpen={(x) => void fv.choose(fp.setOf(x.kind))}
      empty={{ title: t("faceview.others.none") }}
    />
  );
}
