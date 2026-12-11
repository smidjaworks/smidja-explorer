// The middle of the People tab (boards 163 and 214): the person or group
// chosen, its heading with its answers in the head, as Review's group; a
// person with Recognise by face off has a Banner with Turn it on. A person is two
// parts of one grid, Suggested and Confirmed, each with its count, its All
// box, its own buttons and its own Show more; a group or one of the others
// is one part. The faces are FaceCutouts at 96 px with Review's tick, a
// suggested face dashed with its score on the badge. Only the faces scroll;
// the heading, and the keys at the foot, stay. Only layout is written here.

import type { JSX, RefObject } from "preact";
import { useEffect, useLayoutEffect, useRef } from "preact/hooks";
import type * as api from "../api";
import * as answers from "../faceanswers";
import * as fp from "../faceparts";
import * as fv from "../faceview";
import { t } from "../i18n";
import { openTags } from "../tabs";
import { Banner, Button, Heading } from "../ui";
import { FaceGrid, MoreOf } from "./FacesGrid";
import { FacesKeys } from "./FacesKeys";
import { FacesMenu, onFaceMenu } from "./FacesMenu";
import { FacePart, GroupHead, HiddenHead, OtherHead } from "./FacesParts";
import { TagField } from "./TagField";

/** The set chosen: its heading, its parts, the keys. */
export function FacesSet(): JSX.Element | null {
  const set = fp.chosen.value;
  if (!set) return null;
  return (
    <section class="panel tool__main faces__set" aria-label={t("faceview.set")}>
      <SetHead set={set} />
      <Naming />
      <Scroller set={set} />
      <FacesKeys />
      <FacesMenu />
    </section>
  );
}

export interface SetProps {
  set: api.FaceSet;
}

/** The heading of the set, by its kind, with the answers a group has in its head. */
function SetHead({ set }: SetProps): JSX.Element {
  if (set.kind === "person" || set.kind === "waiting")
    return (
      <>
        <PersonHead tag={set.tag} />
        <ByFaceOff tag={set.tag} />
      </>
    );
  if (set.kind === "group") return <GroupHead />;
  if (set.kind === "hidden") return <HiddenHead />;
  return <OtherHead kind={set.kind} />;
}

export interface PersonHeadProps {
  tag: number;
}

/** A person's name, how many faces are confirmed in how many photos and how many wait, and Manage this tag. */
function PersonHead({ tag }: PersonHeadProps): JSX.Element {
  const p = fv.overview.value?.people.find((x) => x.tag === tag);
  const faces = t("faceview.person.faces", { count: p?.faces ?? 0 });
  const photos = t("faceview.person.photos", { count: p?.photos ?? 0 });
  const body =
    (p?.waiting ?? 0) > 0
      ? t("faceview.person.body", { faces, photos, waiting: t("faceview.person.waits", { count: p?.waiting ?? 0 }) })
      : t("faceview.person.bodyNone", { faces, photos });
  return (
    <Heading
      title={fv.nameOf(tag)}
      meta={t("faceview.person.kind")}
      end={
        <>
          <Button variant="plain" size="sm" onClick={() => openTags(tag)}>
            {t("review.manageTag")}
          </Button>
        </>
      }
    >
      {body}
    </Heading>
  );
}

/** A person with Recognise by face off: why no suggestion comes, and Turn it on (board 214). */
function ByFaceOff({ tag }: PersonHeadProps): JSX.Element | null {
  const p = fv.overview.value?.people.find((x) => x.tag === tag);
  if (!p || p.byFace) return null;
  return (
    <Banner
      tone="warn"
      title={t("faceview.off.title", { name: p.name })}
      action={t("faceview.off.action")}
      primary
      onAction={() => void answers.turnOnByFace(tag)}
    >
      {t("faceview.off.body")}
    </Banner>
  );
}

export interface CursorInViewProps {
  box: RefObject<HTMLDivElement | null>;
}

/**
 * Keeps the cell under the cursor in view. It alone reads the cursor, so an
 * arrow key draws this and the two cells that change, never the whole box.
 */
function CursorInView({ box }: CursorInViewProps): JSX.Element | null {
  const at = fp.cursor.value;
  useEffect(() => {
    box.current?.querySelector(".faces__cell.is-cursor")?.scrollIntoView({ block: "nearest" });
  }, [at]);
  return null;
}

/** The faces' scrolling box: the parts one under the other; the cursor kept in view. */
function Scroller({ set }: SetProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const list = fp.parts.value;
  useColumns(box);
  if (list === null) return <div class="faces__scroll" ref={box} />;
  return (
    <div class="faces__scroll" ref={box} onContextMenu={onFaceMenu}>
      <CursorInView box={box} />
      {list.map((part) =>
        set.kind === "person" ? (
          <FacePart key={part.key} part={part} name={fv.nameOf(set.tag)} />
        ) : (
          <div key={part.key} class="faces__part">
            <FaceGrid part={part} label={t("faceview.set")} />
            <MoreOf part={part} />
          </div>
        ),
      )}
    </div>
  );
}

/** The grid's columns, measured from the box's width, for Up and Down. */
function useColumns(box: { current: HTMLDivElement | null }): void {
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    const measure = (): void => {
      const cell = el.querySelector<HTMLElement>(".faces__cell");
      const grid = el.querySelector<HTMLElement>(".faces__grid");
      const width = cell?.offsetWidth ?? 96;
      const gap = grid ? parseFloat(getComputedStyle(grid).columnGap) || 0 : 0;
      fp.columns.value = Math.max(1, Math.floor(((grid?.clientWidth ?? el.clientWidth) + gap) / (width + gap)));
    };
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, [box]);
}

/** The field of Name N ticked… or This is someone else…: a person chosen, or one made of the name typed; Escape or Cancel puts it away. */
function Naming(): JSX.Element | null {
  const key = answers.naming.value;
  if (key === null) return null;
  const onKey = (e: KeyboardEvent): void => {
    if (e.key !== "Escape") return;
    e.stopPropagation();
    answers.naming.value = null;
  };
  const label = key === "faces" ? t("faceview.name.label") : t("faceview.someoneElse.label");
  return (
    <div class="faces__naming" onKeyDown={onKey}>
      <TagField
        on={new Set<number>()}
        allowNew={false}
        only="person"
        autoFocus
        labelShown
        label={label}
        placeholder={t("faces.field.placeholder")}
        newRow={(name) => ({ label: t("faces.field.new", { name }), hint: t("faces.field.new.hint") })}
        onAdd={(who) => void answers.name(who)}
      />
      <Button size="xs" variant="plain" onClick={() => (answers.naming.value = null)}>
        {t("faces.field.cancel")}
      </Button>
    </div>
  );
}
