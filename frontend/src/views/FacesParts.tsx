// The heads of the Faces tab's parts (board 163), as Review's group head:
// the heading with its count and the part's answers at the right, under it
// the box All N and what stays as it is. Suggested: Confirm N ticked and
// Reject N ticked. Confirmed: Not <name>: N ticked and More (This is
// someone else…, Take back your answer, Find pictures with this face). A
// group: Name N ticked… and Not the same person: N ticked, Later and More
// (Open the photos, Hide these faces). A hidden group: Show again. The
// faces in no group: Name N ticked…. Only layout is written here.

import type { ComponentChildren, JSX } from "preact";
import type * as api from "../api";
import { isCommand, run } from "../commands";
import * as answers from "../faceanswers";
import * as fp from "../faceparts";
import * as fv from "../faceview";
import { formatNumber, t } from "../i18n";
import { allState } from "../reviewTicks";
import { Button, Checkbox, Heading, MenuButton, type MenuEntry } from "../ui";
import { commandItem } from "./commandLines";
import { FaceGrid, MoreOf } from "./FacesGrid";

export interface FacePartProps {
  part: fp.Part;
  /** The person's name, for the words of the part. */
  name: string;
}

/** One of a person's two parts: its head, its ticks, its faces, its Show more; one line when it has none. */
export function FacePart({ part, name }: FacePartProps): JSX.Element {
  const suggested = part.key === "suggested";
  return (
    <div class={suggested ? "faces__part faces__part--first" : "faces__part"}>
      {suggested ? <SuggestedHead part={part} /> : <ConfirmedHead part={part} name={name} />}
      {part.total === 0 ? (
        <span class="hint">
          {suggested ? t("faceview.suggested.none", { name }) : t("faceview.confirmed.none", { name })}
        </span>
      ) : (
        <>
          <Ticks part={part} />
          <FaceGrid
            part={part}
            label={suggested ? t("faceview.grid.suggested", { name }) : t("faceview.grid.confirmed", { name })}
          />
          <MoreOf part={part} />
        </>
      )}
    </div>
  );
}

export interface PartProps {
  part: fp.Part;
}

export interface TicksProps {
  part: fp.Part;
  /** At the end of the row: a group's Later and More. */
  children?: ComponentChildren;
}

/** Suggested, how many, Confirm and Reject of the ticked. */
function SuggestedHead({ part }: PartProps): JSX.Element {
  const count = fp.tickedIn(part).length;
  return (
    <Heading
      level={4}
      sticky
      title={t("faceview.suggested")}
      count={formatNumber(part.total)}
      end={
        <>
          <Button variant="primary" icon="check" disabled={count === 0} onClick={() => void answers.confirm()}>
            {t("review.confirmTicked", { count })}
          </Button>
          <Button disabled={count === 0} onClick={() => void answers.reject()}>
            {t("review.rejectTicked", { count })}
          </Button>
        </>
      }
    />
  );
}

/** The lines of the confirmed faces' More: This is someone else…, Take back your answer, Find pictures with this face. */
function confirmedMenu(): MenuEntry<string>[] {
  return [commandItem("faces", "someoneElse"), commandItem("faces", "takeBack"), "-", commandItem("faces", "findWith")];
}

/** Runs a line of a More of the tab. */
function runLine(value: string): void {
  if (isCommand("faces", value)) run("faces", value);
}

/** Confirmed, how many, Not <name> of the ticked, and More. */
function ConfirmedHead({ part, name }: FacePartProps): JSX.Element {
  const count = fp.tickedIn(part).length;
  return (
    <Heading
      level={4}
      sticky
      title={t("faceview.confirmed")}
      count={formatNumber(part.total)}
      end={
        <>
          <Button disabled={count === 0} onClick={() => void answers.notPerson()}>
            {t("faceview.notPerson", { name, count })}
          </Button>
          <MenuButton
            icon="menu"
            iconOnly
            aria-label={t("faceview.confirmedMore")}
            items={confirmedMenu()}
            onSelect={runLine}
            align="end"
          />
        </>
      }
    />
  );
}

/** What stays as it is beside the box All N, by the part. */
function untickedText(part: fp.Part, unticked: number, ticked: number): string {
  if (part.key === "suggested") return unticked > 0 ? t("review.unticked.suggested", { count: unticked }) : "";
  if (part.key === "confirmed")
    return ticked === 0 ? t("faceview.confirmed.hint", { name: fv.nameOf(part.set.tag) }) : "";
  if (part.set.kind === "group") return unticked > 0 ? t("faceview.unticked.group", { count: unticked }) : "";
  return "";
}

/** The box that ticks every face of the part read, and what stays as it is. */
function Ticks({ part, children }: TicksProps): JSX.Element {
  const keys = part.faces.map(fp.keyOf);
  const ticked = fp.tickedIn(part).length;
  const hint = untickedText(part, keys.length - ticked, ticked);
  return (
    <div class="review__ticks">
      <Checkbox
        label={t("review.all", { count: keys.length })}
        checked={allState(fp.ticks.value, keys)}
        onChange={(on) => fp.tickAll(part.key, on)}
      />
      {hint === "" ? null : <span class="hint">{hint}</span>}
      {children}
    </div>
  );
}

/** The one part of a group or of the others, when it is read. */
const onlyPart = (): fp.Part | undefined => fp.parts.value?.[0];

/** How many photos the faces read are in. */
const photosOf = (part: fp.Part | undefined): number => new Set((part?.faces ?? []).map((f) => f.file.id)).size;

/** The lines of a group's More (board 151, section 13): Open the photos, then Hide these faces. */
function groupMenu(): MenuEntry<string>[] {
  return [commandItem("faces", "openPhotos"), "-", commandItem("faces", "hide")];
}

/** A group: its heading, Name N ticked… and Not the same person, its ticks, Later and More (board 163, section 2). */
export function GroupHead(): JSX.Element {
  const part = onlyPart();
  const count = fp.tickedIn(part).length;
  const out = answers.apartFaces().length;
  const all = answers.apartAll();
  return (
    <>
      <Heading
        title={t("faceview.group.title", { count: part?.total ?? 0 })}
        end={
          <>
            <Button
              variant="primary"
              icon="tag"
              disabled={count === 0}
              onClick={() => (answers.naming.value = "faces")}
            >
              {t("faceview.nameTicked", { count })}
            </Button>
            <Button
              disabled={out === 0 || all}
              {...(all ? { reason: t("faceview.apart.all") } : {})}
              onClick={() => void answers.apart()}
            >
              {t("faceview.apartTicked", { count: out })}
            </Button>
          </>
        }
      >
        {t("faceview.group.body", { photos: t("faceview.summary.photos", { count: photosOf(part) }) })}
      </Heading>
      {part ? (
        <Ticks part={part}>
          <span class="dupes__push faces__more">
            <Button variant="plain" size="sm" onClick={() => fv.stepSet(1)}>
              {t("review.later")}
            </Button>
            <MenuButton
              icon="menu"
              iconOnly
              size="sm"
              aria-label={t("faceview.groupMore")}
              items={groupMenu()}
              onSelect={runLine}
              align="end"
            />
          </span>
        </Ticks>
      ) : null}
    </>
  );
}

/** A hidden group: its heading, Open the photos, and Show again in place of the answers. */
export function HiddenHead(): JSX.Element {
  const part = onlyPart();
  return (
    <Heading
      title={t("faceview.group.title", { count: part?.total ?? 0 })}
      end={
        <>
          <Button onClick={answers.openPhotos}>{t("faceview.openPhotos")}</Button>
          <Button variant="primary" onClick={() => void answers.showGroup()}>
            {t("faceview.show")}
          </Button>
        </>
      }
    >
      {t("faceview.group.body", { photos: t("faceview.summary.photos", { count: photosOf(part) }) })}
    </Heading>
  );
}

export interface OtherHeadProps {
  kind: Exclude<api.FaceSetKind, "group" | "hidden" | "person" | "waiting">;
}

/** The heading of a set of the others; the faces in no group have ticks and Name N ticked…. */
export function OtherHead({ kind }: OtherHeadProps): JSX.Element {
  const part = onlyPart();
  const count = part?.total ?? 0;
  const words: Record<OtherHeadProps["kind"], () => [string, string]> = {
    loose: () => [t("faceview.others.loose"), t("faceview.loose.body", { count })],
    small: () => [t("faceview.others.small"), t("faceview.small.body", { count })],
    unread: () => [t("faceview.others.unread"), t("faceview.unread.body", { count })],
    failed: () => [t("faceview.others.failed"), t("faceview.failed.body", { count })],
  };
  const [title, body] = words[kind]();
  const ticked = fp.tickedIn(part).length;
  return (
    <>
      <Heading
        title={title}
        end={
          <>
            {kind === "loose" ? (
              <Button
                variant="primary"
                icon="tag"
                disabled={ticked === 0}
                onClick={() => (answers.naming.value = "faces")}
              >
                {t("faceview.nameTicked", { count: ticked })}
              </Button>
            ) : null}
          </>
        }
      >
        {body}
      </Heading>
      {kind === "loose" && part ? <Ticks part={part} /> : null}
    </>
  );
}
