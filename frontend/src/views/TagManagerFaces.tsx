// Recognise by face in the tag manager's panel (ADR 0065, boards 146 and
// 147): a person tag's switch with how it stands in a sentence or two under
// it, the way to Settings › Models while a model is missing, then the faces
// the tag is recognised by, each opening its picture or taken out with Not
// this person, and the pictures that gave no face. A character or general
// tag says the switch is for a person, with Make it a person (board 183);
// a tag of another kind has none of it. It is folded with its line (board
// 243). The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import { NO_FACE, type Tag, type UsedFace } from "../api";
import { formatNumber, t } from "../i18n";
import * as pf from "../personfaces";
import { openFaces, openModels } from "../tabs";
import * as tf from "../tagfaces";
import * as tm from "../tagmanager";
import * as scoring from "../tagscoring";
import { Button, FaceCutout, Heading, Switch, type MenuEntry, type Point } from "../ui";
import { FaceCut } from "./FaceCut";
import { focusPoint } from "./focusPoint";
import { MenuAt } from "./MenuAt";
import { TagFold, faceSummary } from "./TagManagerFolds";

/** The side of a face the tag is recognised by. */
const USED_FACE = 56;

export interface ByFaceProps {
  tag: Tag;
}

/** The switch, how the tag stands, and the faces used; on a character or general tag the way to make it a person (board 183); nothing for another kind. Folded with its line (board 243). */
export function ByFace({ tag }: ByFaceProps): JSX.Element | null {
  const stand = tf.standOf(tag);
  if (stand === null && !tf.mayBePerson(tag)) return null;
  return (
    <TagFold part="tagFaces" title={t("tagman.face.switch")} summary={faceSummary(tag, stand)}>
      {stand === null ? <MakePerson /> : <FaceSwitch tag={tag} stand={stand} />}
    </TagFold>
  );
}

export interface FaceSwitchProps extends ByFaceProps {
  stand: tf.Stand;
}

/** A person's switch with how it stands, the way to the models while one is missing, and the faces used. */
function FaceSwitch({ tag, stand }: FaceSwitchProps): JSX.Element {
  return (
    <div class="tagman__face">
      <Switch label={t("tagman.face.switch")} checked={tag.byFace} onChange={(on) => void tm.setByFace(on)} />
      {tf.lines(tag).map((line) => (
        <span key={line} class="tagman__note">
          {line}
        </span>
      ))}
      {stand === "models" || stand === "imageModel" ? (
        <div class="tagman__row-actions">
          <Button size="sm" onClick={openModels}>
            {t("faces.openModels")}
          </Button>
        </div>
      ) : null}
      {tag.byFace ? <AnswerFaces tag={tag} /> : null}
      {tag.byFace ? <FacesUsed tag={tag} /> : null}
    </div>
  );
}

/** On a character or general tag: the switch is for a person, and Make it a person, one step of undo, after which the switch shows, off. */
function MakePerson(): JSX.Element {
  return (
    <div class="tagman__face">
      <span class="tagman__note">{t("tagman.face.forPerson")}</span>
      <div class="tagman__row-actions">
        <Button size="sm" onClick={() => void tm.setKind("person")}>
          {t("tagman.face.makePerson")}
        </Button>
      </div>
    </div>
  );
}

/** The one queue of the person's face suggestions (board 172, G2): Answer N suggested faces while some wait, and Open in Faces, both on the person in Faces. */
function AnswerFaces({ tag }: ByFaceProps): JSX.Element {
  const count = pf.waitingFor(tag.id);
  const open = (): void => openFaces({ kind: "person", tag: tag.id, group: NO_FACE });
  return (
    <div class="tagman__row-actions">
      {count > 0 ? (
        <Button size="sm" variant="primary" onClick={open}>
          {t("tags.face.answer", { count })}
        </Button>
      ) : null}
      <Button size="sm" variant="plain" onClick={open}>
        {t("faceview.showAll")}
      </Button>
    </div>
  );
}

/** A face whose menu is open, and where. */
interface Asked {
  face: UsedFace;
  at: Point;
}

/** The faces a tag is recognised by, read with the tag and again when the scoring moves; nothing until some picture gave or kept back a face. */
function FacesUsed({ tag }: ByFaceProps): JSX.Element | null {
  const [asked, setAsked] = useState<Asked | null>(null);
  useEffect(() => void tf.loadUsed(tag), [tag.id, tag.byFace, scoring.state.value]);
  const used = tf.used.value;
  if (!used || used.tag !== tag.id) return null;
  const { faces, total, unclear } = used.data;
  if (total === 0 && unclear.length === 0) return <Without tag={tag} used={used} />;
  return (
    <>
      <Heading level={4} title={t("tagman.faces.title")} count={formatNumber(total)} />
      <div class="tagman__faces">
        {faces.map((face, i) => (
          <FaceCut
            key={`${face.file.id}:${face.number}`}
            file={face.file}
            box={face.box}
            width={face.width}
            height={face.height}
            size={USED_FACE}
            aria-label={t("tagman.faces.face", {
              n: formatNumber(i + 1),
              total: formatNumber(total),
              file: face.file.name,
            })}
            onClick={() => setAsked({ face, at: focusPoint() })}
          />
        ))}
        {unclear.map((file) => (
          <FaceCutout
            key={`unclear:${file}`}
            waiting
            size={USED_FACE}
            aria-label={t("tagman.faces.unclear", { name: tag.name })}
            onClick={() => void tf.openPicture(file)}
          />
        ))}
      </div>
      <ShowAll used={used} />
      <Without tag={tag} used={used} />
      {asked ? <UsedMenu tag={tag} asked={asked} onClose={() => setAsked(null)} /> : null}
    </>
  );
}

export interface UsedProps {
  used: tf.Used;
}

/** Show all, while the first page left some faces out. */
function ShowAll({ used }: UsedProps): JSX.Element | null {
  if (tf.leftOf(used) === 0) return null;
  return (
    <div class="tagman__row-actions">
      <Button size="xs" variant="plain" onClick={() => void tf.showAll()}>
        {t("tagman.faces.showAll", { count: used.data.total })}
      </Button>
    </div>
  );
}

export interface WithoutProps extends ByFaceProps, UsedProps {}

/** The pictures that gave no face, by why: a button each, which opens them. */
function Without({ tag, used }: WithoutProps): JSX.Element | null {
  const { noFace, several, unclear } = used.data;
  const name = tag.name;
  const buttons = [
    {
      key: "noFace",
      files: noFace,
      label: t("tagman.faces.show.noFace", { count: noFace.length }),
      view: { title: t("tagman.faces.view.noFace", { name }), body: t("tagman.faces.view.noFace.body") },
    },
    {
      key: "several",
      files: several,
      label: t("tagman.faces.show.several", { count: several.length }),
      view: { title: t("tagman.faces.view.several", { name }), body: t("tagman.faces.view.several.body") },
    },
    {
      key: "unclear",
      files: unclear,
      label: t("tagman.faces.show.unclear", { count: unclear.length }),
      view: { title: t("tagman.faces.view.unclear", { name }), body: t("tagman.faces.view.unclear.body") },
    },
  ].filter((b) => b.files.length > 0);
  if (buttons.length === 0) return null;
  return (
    <div class="tagman__row-actions">
      {buttons.map((b) => (
        <Button key={b.key} size="sm" variant="quiet" onClick={() => void tf.openPictures(b.files, b.view)}>
          {b.label}
        </Button>
      ))}
    </div>
  );
}

type UsedCommand = "open" | "not";

export interface UsedMenuProps extends ByFaceProps {
  asked: Asked;
  onClose: () => void;
}

/** A used face's menu: Open the picture, and Not this person, which takes the face out of the examples. */
function UsedMenu({ tag, asked, onClose }: UsedMenuProps): JSX.Element {
  const items: MenuEntry<UsedCommand>[] = [
    { value: "open", label: t("tagman.faces.open"), active: true },
    { value: "not", label: t("tagman.faces.not", { name: tag.name }) },
  ];
  const run = (command: UsedCommand): void =>
    void (command === "open" ? tf.openPicture(asked.face.file.id) : tf.notPerson(tag, asked.face));
  return <MenuAt at={asked.at} label={t("tagman.faces.menu")} items={items} onSelect={run} onClose={onClose} />;
}
