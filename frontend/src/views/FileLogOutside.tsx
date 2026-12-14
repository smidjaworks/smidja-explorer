// The chosen entry of the File log when it is a change made outside the
// app (board 155): what the app saw, how and when, for a move what it knew
// the file by and what its row kept, and where it leads: the file in the
// browser and in Explorer, or for a file gone Missing files and the folder
// (for a file forgotten outside the library, its folder in Explorer).

import { pathParts } from "../folderpath";
import type { JSX } from "preact";
import type { FileLogEntry } from "../api";
import * as fv from "../filelogview";
import { showInBrowser, showMissing } from "../filelogshow";
import { formatClock, formatList, formatMoment, formatSize, t, textFor } from "../i18n";
import { Button, Heading, PropertyList, type PropertyItem } from "../ui";
import { pathFields, whatText } from "./fileLogText";

export interface FileLogOutsideProps {
  entry: FileLogEntry;
}

/** What the log says of a change seen outside the app, and where it leads. */
export function FileLogOutside({ entry: e }: FileLogOutsideProps): JSX.Element {
  const gone = e.op === "outside.gone";
  const left = gone || e.op === "outside.forgotten";
  return (
    <>
      <Heading title={whatText(e)} meta={formatClock(e.startMs)}>
        {textFor(`filelog.outside.${e.op.slice("outside.".length)}`) ?? ""}
      </Heading>
      <PropertyList items={outsideFields(e)} />
      <div class="filelog__links">
        <Button
          size="sm"
          icon={gone ? "search" : "image"}
          onClick={() => void (gone ? showMissing(e) : showInBrowser(e))}
        >
          {t(gone ? "filelog.entry.showMissing" : "filelog.entry.showBrowser")}
        </Button>
        <Button size="sm" icon="folder" onClick={() => fv.reveal(e)}>
          {t(left ? "filelog.entry.revealFolder" : "filelog.entry.reveal")}
        </Button>
      </div>
    </>
  );
}

/** The size of a change: from what to what for a file changed, else the size found. */
function sizeField(e: FileLogEntry): PropertyItem | false {
  if (e.op === "outside.changed" && e.was !== e.size) {
    return {
      label: t("filelog.entry.size"),
      value: t("filelog.entry.sizes", { was: formatSize(e.was), size: formatSize(e.size) }),
    };
  }
  return e.size > 0 && { label: t("filelog.entry.size"), value: formatSize(e.size) };
}

/** What the row of a file moved outside the app kept, as a list; false when it kept nothing. */
function keptField(e: FileLogEntry): PropertyItem | false {
  const counts = e.counts ?? {};
  const parts = [
    (counts.tags ?? 0) > 0 && t("filelog.kept.tags", { count: counts.tags ?? 0 }),
    (counts.notes ?? 0) > 0 && t("filelog.kept.note"),
    (counts.sources ?? 0) > 0 && t("filelog.kept.sources", { count: counts.sources ?? 0 }),
  ].filter((p): p is string => p !== false);
  return parts.length > 0 && { label: t("filelog.entry.kept"), value: formatList(parts) };
}

/** The folder's name a path was in. */
const folderName = (p: string): string => {
  const parts = pathParts(p);
  return parts[parts.length - 2] ?? p;
};

/** Every field of a change seen outside the app, in words. */
function outsideFields(e: FileLogEntry): PropertyItem[] {
  const moved = e.op === "outside.moved";
  const how = textFor(`filelog.entry.seenBy.${e.seen}`) ?? t("filelog.entry.seenBy.listed");
  const items: (PropertyItem | false)[] = [
    { label: t("filelog.entry.what"), value: whatText(e) },
    ...pathFields(e),
    sizeField(e),
    { label: t("filelog.entry.by"), value: t("filelog.entry.byOutside") },
    { label: t("filelog.entry.seen"), value: t("filelog.entry.seenAt", { how, at: formatMoment(e.startMs) }) },
    moved && { label: t("filelog.entry.how"), value: t("filelog.entry.byContent", { folder: folderName(e.from) }) },
    moved && keptField(e),
    { label: t("filelog.entry.line"), value: t("filelog.entry.seq", { seq: e.seq }), mono: true },
  ];
  return items.filter((x): x is PropertyItem => x !== false);
}
