// Reading in the Descriptions tab (board 239): the chosen picture large,
// its whole text beside it (DescriptionsText.tsx) or under it in a narrow
// window, and the pictures around it in a strip. Left and Right walk the
// list as it was found; Escape, Back and the mouse's back button return to
// it; a text not saved is asked about before it is left.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { FileRow } from "../api";
import type { CommandId } from "../commands";
import { hintPartsOf } from "../commandtext";
import * as look from "../descriptionslook";
import type { Query } from "../descriptionsquery";
import * as rd from "../descriptionsreading";
import * as dv from "../descriptionsview";
import { formatNumber, t } from "../i18n";
import { lookInDescriptions } from "../looks";
import { failedFullUrl, failedPictures, fullUrl, pictureFailed } from "../picture";
import { hasNoPreview } from "../standin";
import { Button, Dialog, GridTile, KeyHints, Strip, useNarrow } from "../ui";
import { cx } from "../ui/cx";
import { takeFocus } from "../ui/focus";
import { covering, stripAround } from "../viewer";
import { DescriptionsText } from "./DescriptionsText";
import { tileType } from "./kind";
import { RowPicture } from "./SequenceStrip";
import { questionOpen } from "./takesKeys";
import { FailedPicture } from "./ViewerStage";

const NARROW_PX = 1000; // under it the text goes below the picture
const STRIP = 64; // the height of a tile of the strip
const PLAIN = 240; // the height of the tile that stands for a file without a picture
const MOUSE_BACK = 3; // the mouse's back button, as the browser counts them

/** The mouse's back button goes back to the list, unless the viewer or a question lies over Reading. */
function useMouseBack(): void {
  useEffect(() => {
    const onUp = (event: MouseEvent): void => {
      if (event.button !== MOUSE_BACK || covering() || questionOpen()) return;
      event.preventDefault();
      rd.back();
    };
    window.addEventListener("mouseup", onUp);
    return () => window.removeEventListener("mouseup", onUp);
  }, []);
}

/** Reading over the list: where in the list it is, the picture and its text, the strip, the keys. */
export function DescriptionsReading(): JSX.Element {
  const [ref, narrow] = useNarrow<HTMLElement>(NARROW_PX);
  useMouseBack();
  useEffect(() => void takeFocus(ref.current), []);
  return (
    <section
      class={cx("panel descriptions__reading", narrow && "is-narrow")}
      ref={ref}
      tabIndex={-1}
      aria-label={t("descriptions.reading.label")}
    >
      <ReadingTop />
      <div class="descriptions__spread">
        <div class="descriptions__stage">
          <LargePicture />
        </div>
        <DescriptionsText />
      </div>
      <ReadingStrip />
      <ReadingKeys />
      <LeaveUnsaved />
    </section>
  );
}

/** What list is walked: the words or the sentence searched, since when, and its order. */
function listLine({ text, by, when, sort }: Query): string {
  const searched = text.trim();
  return [
    ...(searched === "" ? [] : [t(`descriptions.walk.${by}`, { text: searched })]),
    ...(when === "any" ? [] : [t(`descriptions.walk.${when}`)]),
    t(`descriptions.walk.${sort}`),
  ].join(", ");
}

/** Back to the view it was opened from, and the place in the list. */
function ReadingTop(): JSX.Element {
  const index = formatNumber(dv.cursor.value + 1);
  return (
    <header class="descriptions__bar">
      <Button variant="plain" size="sm" icon="arrow-left" onClick={rd.back}>
        {t(look.view.value === "cards" ? "descriptions.back.cards" : "descriptions.back.lines")}
      </Button>
      <span class="descriptions__at">
        <strong>{t("viewer.position", { index, total: formatNumber(dv.total.value ?? 0) })}</strong>
        <span class="hint">{listLine(dv.query.value)}</span>
      </span>
    </header>
  );
}

/** The picture whole, as the viewer reads it; its type when it has none, or why it failed. A double click opens the viewer. */
function LargePicture(): JSX.Element {
  const row = dv.pictures.value.get(dv.fileAt(dv.cursor.value) ?? 0);
  if (!row) return <GridTile state="loading" height={PLAIN} />;
  const failed = failedFullUrl(row, failedPictures.value);
  if (failed !== undefined) return <FailedPicture row={row} url={failed} />;
  const src = hasNoPreview(row) ? undefined : fullUrl(row, failedPictures.value);
  if (src === undefined) return <GridTile kind={tileType(row)} height={PLAIN} name={row.name} />;
  return (
    <img
      key={src}
      class="descriptions__picture"
      src={src}
      alt={row.name}
      draggable={false}
      onDblClick={() => lookInDescriptions(row.id)}
      onError={() => pictureFailed(src)}
    />
  );
}

/** A picture of the strip, once its file is read. */
function stripTile(place: number, current: boolean): JSX.Element {
  const row: FileRow | undefined = dv.pictures.value.get(dv.fileAt(place) ?? 0);
  if (!row) return <GridTile state="loading" height={STRIP} />;
  return <RowPicture row={row} current={current} height={STRIP} />;
}

/** The pictures around the one read, in the list's order; a click reads one. */
function ReadingStrip(): JSX.Element {
  const at = dv.cursor.value;
  const { from, to } = stripAround(at, dv.total.value ?? 0);
  return (
    <div class="descriptions__strip">
      <Strip
        items={Array.from({ length: to - from + 1 }, (_, i) => from + i)}
        itemKey={(place) => place}
        itemName={(place) => dv.rows.value.get(place)?.name}
        isCurrent={(place) => place === at}
        renderTile={stripTile}
        onShow={rd.goTo}
        centred
        aria-label={t("descriptions.reading.strip")}
      />
    </div>
  );
}

/** The key of a command of Reading, as the strip of hints draws it. */
const key = (id: CommandId<"descriptionsReading">): string[] => hintPartsOf("descriptionsReading", id);

/** What the keys do: walking, editing and the viewer, or saving while the text is edited. */
function ReadingKeys(): JSX.Element {
  const walking = [
    { keys: [...key("previous"), ...key("next")], text: t("descriptions.keys.walk") },
    { keys: key("rename"), text: t("descriptions.keys.edit") },
    { keys: key("open"), text: t("descriptions.keys.viewer") },
    { keys: key("back"), text: t("descriptions.keys.back") },
  ];
  const writing = [
    { keys: key("saveNext"), text: t("descriptions.keys.saveNext") },
    { keys: key("back"), text: t("descriptions.edit.cancel") },
  ];
  return <KeyHints items={rd.editing.value === null ? walking : writing} aria-label={t("descriptions.keys.label")} />;
}

/** "Save what you wrote?": before an arrow, Escape, Back or closing the tab leaves a text not saved. Escape in it stays in the field. */
function LeaveUnsaved(): JSX.Element | null {
  if (!rd.leaving.value) return null;
  return (
    <Dialog
      title={t("descriptions.leave.title")}
      confirm={t("descriptions.edit.save")}
      confirmDisabled={(rd.editing.value ?? "").trim() === ""}
      cancel={t("descriptions.leave.drop")}
      onConfirm={() => void rd.saveAndLeave()}
      onCancel={rd.dropAndLeave}
      onClose={rd.stay}
    >
      {t("descriptions.leave.body")}
    </Dialog>
  );
}
