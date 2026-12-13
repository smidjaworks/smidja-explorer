// The heads of the People tab's parts (boards 163 and 212), as Review's
// group head: the heading with its count and the part's answers at the
// right, under it the box All N and what stays as it is. Suggested: Confirm
// N ticked, Reject N ticked and More (This is someone else…, Find pictures
// with this face, Not a face: N ticked). Confirmed: Not <name>: N ticked
// and More (This is someone else…, Take back your answer, Find pictures
// with this face, Not a face: N ticked). A group: Name N ticked… and Not
// the same person: N ticked, Later and More (Open the photos, Hide these
// faces, Not a face: N ticked). A hidden group: Show again. The faces in no
// group: Name N ticked…. The faces marked not a face: what they are.
// Suggested with none says Matching <name>'s faces while the person's fit
// waits (board 214). Only layout is written here.

import type { ComponentChildren, JSX } from "preact";
import type * as api from "../api";
import { isCommand, run } from "../commands";
import * as answers from "../faceanswers";
import { isMatching } from "../facematching";
import * as fp from "../faceparts";
import * as fv from "../faceview";
import { formatNumber, t } from "../i18n";
import { allState } from "../reviewTicks";
import { Button, Checkbox, Heading, MenuButton, Status, type MenuEntry } from "../ui";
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
        <NoFaces part={part} name={name} />
      ) : (
        <>
          {suggested && isMatching(part.set.tag) ? (
            <Status tone="warn" detail={t("faceview.updating.detail")}>
              {t("faceview.updating")}
            </Status>
          ) : null}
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

/** What Suggested says with none: that nothing waits, or that none come while Recognise by face is off (board 214). */
function suggestedNone(part: fp.Part, name: string): string {
  const p = fv.overview.value?.people.find((x) => x.tag === part.set.tag);
  return p && !p.byFace ? t("faceview.suggested.off") : t("faceview.suggested.none", { name });
}

/** A part with no face: while the person's faces are matched, Suggested says so (board 214); else one line of why none. */
function NoFaces({ part, name }: FacePartProps): JSX.Element {
  const suggested = part.key === "suggested";
  if (suggested && isMatching(part.set.tag))
    return (
      <Status tone="idle" detail={t("faceview.matching.detail")}>
        {t("faceview.matching", { name })}
      </Status>
    );
  const none = suggested ? suggestedNone(part, name) : t("faceview.confirmed.none", { name });
  return <span class="hint">{none}</span>;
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
          <MenuButton
            icon="menu"
            iconOnly
            aria-label={t("faceview.suggestedMore")}
            items={suggestedMenu(count)}
            onSelect={runIn("suggested")}
            align="end"
          />
        </>
      }
    />
  );
}

/** Not a face: N ticked, the last line of a part's More (board 212). */
function notFaceLine(key: fp.PartKey): MenuEntry<string> {
  const count = answers.notFaceTicked(key).length;
  return commandItem("faces", "notFace", { label: t("faceview.notFaceTicked", { count }), disabled: count === 0 });
}

/** The lines of the suggested faces' More: This is someone else…, Find pictures with this face, Not a face. */
function suggestedMenu(ticked: number): MenuEntry<string>[] {
  return [
    commandItem("faces", "someoneElse", { disabled: ticked === 0 }),
    "-",
    commandItem("faces", "findWith"),
    "-",
    notFaceLine("suggested"),
  ];
}

/** The lines of the confirmed faces' More: This is someone else…, Take back your answer, Find pictures with this face, Not a face. */
function confirmedMenu(): MenuEntry<string>[] {
  return [
    commandItem("faces", "someoneElse"),
    commandItem("faces", "takeBack"),
    "-",
    commandItem("faces", "findWith"),
    "-",
    notFaceLine("confirmed"),
  ];
}

/** Runs a line of a More of the tab. */
function runLine(value: string): void {
  if (isCommand("faces", value)) run("faces", value);
}

/** Runs a line of a part's More: Not a face and This is someone else… on the part's ticked, else the command. */
const runIn =
  (key: fp.PartKey) =>
  (value: string): void => {
    if (value === "notFace") void answers.notFaceIn(key);
    else if (value === "someoneElse") answers.naming.value = key;
    else runLine(value);
  };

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
            onSelect={runIn("confirmed")}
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

/** The lines of a group's More (boards 151 and 212): Open the photos, Hide these faces, Not a face. */
function groupMenu(): MenuEntry<string>[] {
  return [commandItem("faces", "openPhotos"), "-", commandItem("faces", "hide"), "-", notFaceLine("faces")];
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
              onSelect={runIn("faces")}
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
    notface: () => [t("faceview.others.notFace"), t("faceview.notFace.body", { count })],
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
