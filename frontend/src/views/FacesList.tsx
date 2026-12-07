// The left of the Faces tab (board 151): which part of the list, the find
// of a person, then one list in three parts: the people named (with the
// faces that wait for an answer first), the groups of the faces no one is
// named for with Name… at each row's end, and the others. A row shows its
// set at the right; Ctrl and a click pick two groups to keep apart. Only
// layout is written here.

import type { JSX } from "preact";
import type * as api from "../api";
import { faceCrop } from "../facecrop";
import * as fv from "../faceview";
import { formatNumber, t } from "../i18n";
import { thumbUrl } from "../picture";
import {
  Field,
  Heading,
  RelationList,
  SegmentedControl,
  type RelationItem,
  type RelationPicture,
  type SegmentOption,
} from "../ui";

/** The side of a face in a row of the list. */
const ROW_FACE = 40;

export interface FacesListProps {
  overview: api.FacesOverview;
}

/** A face as a row of the list takes it: placed so it fills the row's frame. */
function rowPicture(face: api.ShownFace | null | undefined): RelationPicture | undefined {
  if (!face || face.file.thumbV === "" || face.width <= 0 || face.height <= 0) return undefined;
  return {
    src: thumbUrl(face.file.id, face.file.thumbV, true),
    place: faceCrop(face.box, face.width, face.height, ROW_FACE),
  };
}

/** A row with a picture when it has one. */
function withPicture(item: RelationItem, face: api.ShownFace | null | undefined): RelationItem {
  const picture = rowPicture(face);
  return picture ? { ...item, picture } : item;
}

/** The four parts of the list. */
function filters(): SegmentOption<fv.FaceFilter>[] {
  return [
    { value: "all", label: t("faceview.filter.all") },
    { value: "named", label: t("faceview.filter.named") },
    { value: "toname", label: t("faceview.filter.toname") },
    { value: "unread", label: t("faceview.filter.unread") },
  ];
}

/** The index of the set shown among the sets of a part, or undefined. */
function activeIn(sets: readonly api.FaceSet[]): number | undefined {
  const chosen = fv.chosen.value;
  const at = chosen ? sets.findIndex((s) => fv.sameSet(s, chosen)) : -1;
  return at >= 0 ? at : undefined;
}

/** The part of the list, the find, and the three parts. */
export function FacesList({ overview }: FacesListProps): JSX.Element {
  return (
    <section class="panel tool__side faces__list" aria-label={t("faceview.list")}>
      <SegmentedControl
        fill
        aria-label={t("faceview.filter.label")}
        options={filters()}
        value={fv.filter.value}
        onChange={fv.setFilter}
      />
      <Field
        search
        aria-label={t("faceview.find")}
        placeholder={t("faceview.find")}
        value={fv.find.value}
        onChange={(text: string) => (fv.find.value = text)}
      />
      <People overview={overview} />
      <Groups overview={overview} />
      <Others overview={overview} />
    </section>
  );
}

/** The people named, with the faces that wait for an answer first. */
function People({ overview }: FacesListProps): JSX.Element | null {
  const people = fv.peopleShown(overview);
  if (people.length === 0 && fv.find.value === "") return null;
  const waits = overview.waiting > 0 && fv.find.value === "";
  const sets = [...(waits ? [fv.setOf("waiting")] : []), ...people.map((p) => fv.setOf("person", p.tag))];
  const items: RelationItem[] = [
    ...(waits
      ? [{ name: t("faceview.waiting"), detail: t("faceview.waiting.detail"), count: formatNumber(overview.waiting) }]
      : []),
    ...people.map((p) =>
      withPicture(
        {
          name: p.name,
          count: formatNumber(p.faces),
          ...(p.waiting > 0 ? { detail: t("faceview.person.waiting", { count: p.waiting }) } : {}),
        },
        p.face,
      ),
    ),
  ];
  const active = activeIn(sets);
  return (
    <>
      <Heading level={4} title={t("faceview.people")} count={formatNumber(people.length)} />
      <RelationList
        items={items}
        empty={t("faceview.people.none", { text: fv.find.value })}
        onOpen={(i) => void fv.choose(sets[i] ?? null)}
        {...(active === undefined ? {} : { active })}
      />
    </>
  );
}

/** The groups of the faces no one is named for, the largest first, each with Name… at its end. */
function Groups({ overview }: FacesListProps): JSX.Element | null {
  if (!fv.groupsShown()) return null;
  const sets = overview.groups.map((g) => fv.setOf("group", 0, g.group));
  const picked = fv.picked.value;
  const items = overview.groups.map((g) =>
    withPicture(
      {
        name: t("faceview.group.faces", { count: g.faces }),
        detail: picked.some((p) => fv.sameFace(p, g.group))
          ? t("faceview.group.picked")
          : t("faceview.group.photos", { count: g.photos }),
        action: t("faceview.name"),
      },
      g.face,
    ),
  );
  const active = activeIn(sets);
  const open = (i: number, event?: MouseEvent): void => {
    const g = overview.groups[i];
    if (g && event?.ctrlKey) fv.pickGroup(g.group);
    else void fv.choose(sets[i] ?? null);
  };
  return (
    <div class="faces__groups" onClickCapture={(e) => noteCtrl(e)}>
      <Heading level={4} title={t("faceview.groups")} count={formatNumber(overview.groups.length)} />
      <RelationList
        items={items}
        empty={t("faceview.groups.none")}
        onOpen={(i) => open(i, lastClick)}
        onAction={(i) => void nameGroup(sets[i])}
        {...(active === undefined ? {} : { active })}
      />
    </div>
  );
}

/** The last click on a row of the groups, for whether Ctrl was held: the list's rows tell only which. */
let lastClick: MouseEvent | undefined;

const noteCtrl = (event: MouseEvent): void => {
  lastClick = event;
};

/** Name… at a group's row: the group shown, its field open. */
async function nameGroup(set: api.FaceSet | undefined): Promise<void> {
  if (!set) return;
  if (!fv.chosen.value || !fv.sameSet(fv.chosen.value, set)) await fv.choose(set);
  fv.naming.value = "group";
}

/** Each other set's name and what it holds. */
const OTHER_TEXT: Readonly<Record<fv.OtherKind, () => { name: string; detail: string }>> = {
  loose: () => ({ name: t("faceview.others.loose"), detail: t("faceview.others.loose.detail") }),
  small: () => ({ name: t("faceview.others.small"), detail: t("faceview.others.small.detail") }),
  unread: () => ({ name: t("faceview.others.unread"), detail: t("faceview.others.unread.detail") }),
  failed: () => ({ name: t("faceview.others.failed"), detail: t("faceview.others.failed.detail") }),
};

/** The faces in no group and those not read, each a set of its own. */
function Others({ overview }: FacesListProps): JSX.Element | null {
  const others = fv.othersShown(overview);
  if (others.length === 0) return null;
  const sets = others.map((o) => fv.setOf(o.kind));
  const items = others.map((o) => ({
    ...OTHER_TEXT[o.kind](),
    count: formatNumber(o.count),
  }));
  const active = activeIn(sets);
  return (
    <>
      <Heading level={4} title={t("faceview.others")} />
      <RelationList
        items={items}
        onOpen={(i) => void fv.choose(sets[i] ?? null)}
        {...(active === undefined ? {} : { active })}
      />
    </>
  );
}
