// Files it draws (board 249): the formats an extension makes the pictures
// of, a row each with how far it is or why the format is not given to it;
// on its page, in its review, and what Remove takes of them. Nothing for an
// extension that draws none.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { Extension, ExtensionFormat } from "../api";
import * as x from "../extensions";
import { allAnswered, formatsOf, inOrder, picturesOf, readFormats } from "../extensionformats";
import { formatAnd, formatNumber, t } from "../i18n";
import { lines } from "../queuelines";
import { Banner, Heading, Status, Table, type TableColumn, type TableRow, type Tone } from "../ui";
import type { ExtensionPartProps } from "./ExtensionParts";

/** The path permission its calls need (internal/extensions' PermPath). */
const PATH = "file.path";

type Column = "format" | "files" | "pictures";

const columns = (): readonly TableColumn<Column>[] => [
  { key: "format", label: t("ext.formats.col.format"), width: "12ch", mono: true },
  { key: "files", label: t("ext.formats.col.files"), width: "12ch", align: "end", mono: true },
  { key: "pictures", label: t("ext.formats.col.pictures"), width: "minmax(0, 1fr)" },
];

/** A state as one Status: its words, its tone and the few words after. */
interface Said {
  words: string;
  tone: Tone;
  detail?: string;
}

/** Why a format is not given to it. */
function refusedText(f: ExtensionFormat): string {
  switch (f.refused) {
    case "taken":
      return t("ext.formats.taken", { name: x.nameById(f.takenBy) });
    case "other-kind":
      return t("ext.formats.otherKind");
    case "built-in":
      return t("ext.formats.builtIn");
    default:
      return t("ext.formats.invalid");
  }
}

/** How far it is with a format. */
function madeText(f: ExtensionFormat): Said {
  const left = f.files - f.made - f.none;
  if (f.files === 0) return { words: t("ext.formats.noFiles"), tone: "idle" };
  if (left > 0) {
    return {
      words: t("ext.formats.made", { count: f.made }),
      tone: "idle",
      detail: t("ext.formats.left", { count: left }),
    };
  }
  if (f.none === 0) return { words: t("ext.formats.allMade"), tone: "ok" };
  return {
    words: t("ext.formats.made", { count: f.made }),
    tone: "ok",
    detail: t("ext.formats.none", { count: f.none }),
  };
}

/** What a format's row says: not given and why, that it will draw them (before the owner agrees), or how far it is. */
function said(f: ExtensionFormat, asked: boolean): Said {
  if (f.refused !== "") return { words: t("ext.formats.refused"), tone: "warn", detail: refusedText(f) };
  return asked ? { words: t("ext.formats.will"), tone: "idle" } : madeText(f);
}

const drawFormat =
  (asked: boolean) =>
  (f: ExtensionFormat): TableRow => {
    const s = said(f, asked);
    return {
      key: f.format,
      cells: [
        f.format,
        { text: f.refused === "" ? formatNumber(f.files) : "—", mono: true, align: "end" },
        {
          text: (
            <Status tone={s.tone} {...(s.detail === undefined ? {} : { detail: s.detail })}>
              {s.words}
            </Status>
          ),
        },
      ],
    };
  };

/** What its line of the Queue did, so the counts are read again as it goes; "" while it has none. */
function progressOf(id: string): string {
  const l = lines.value.find((line) => line.kind === "extension_preview" && line.model === id);
  return l ? `${l.state} ${l.done}` : "";
}

/** The formats of e, read as it changes and as its line goes on; null until read. */
function useFormats(e: Extension): readonly ExtensionFormat[] | null {
  const at = progressOf(e.id);
  const draws = e.formats.length > 0;
  useEffect(() => {
    if (draws) void readFormats(e);
  }, [e, at, draws]);
  return formatsOf(e);
}

export interface FormatTableProps extends ExtensionPartProps {
  rows: readonly ExtensionFormat[];
  /** Before the owner agrees: what it would draw. */
  asked: boolean;
}

/** The formats an extension draws, a row each: those it draws, or before the owner agrees those it would. */
function FormatTable({ e, rows, asked }: FormatTableProps): JSX.Element {
  return (
    <Table
      aria-label={t("ext.formats.label", { name: x.nameOf(e) })}
      columns={columns()}
      rows={inOrder(rows)}
      draw={drawFormat(asked)}
      wrap
    />
  );
}

/** The line under the heading: what it does, that all is done, or that it waits while it is off. */
function leadText(e: Extension, rows: readonly ExtensionFormat[] | null): string {
  if (!e.on || !x.allOn.value) return t("ext.formats.lead.off");
  return rows !== null && rows.some((f) => f.files > 0) && allAnswered(rows)
    ? t("ext.formats.lead.done")
    : t("ext.formats.lead");
}

/** Files it draws on its page, between About and the permissions: the formats, or that it needs the files' path. */
export function ExtensionFormats({ e }: ExtensionPartProps): JSX.Element | null {
  const rows = useFormats(e);
  if (e.formats.length === 0) return null;
  const asked = x.awaitsReview(e);
  if (!asked && !x.grantedNow(e).includes(PATH)) return <NeedsPath e={e} />;
  return (
    <>
      <Heading level={2} title={t("ext.formats")}>
        {asked ? t("ext.formats.lead.review") : leadText(e, rows)}
      </Heading>
      {rows !== null ? <FormatTable e={e} rows={rows} asked={asked} /> : null}
    </>
  );
}

/** In place of the formats while it may not be told where the files are: it cannot open one. */
function NeedsPath({ e }: ExtensionPartProps): JSX.Element {
  return (
    <>
      <Heading level={2} title={t("ext.formats")} />
      <Banner
        tone="warn"
        title={t("ext.formats.needsPath.title")}
        action={t("ext.formats.needsPath.allow")}
        onAction={() => void x.grantOne(e, PATH, true)}
      >
        {t("ext.formats.needsPath", { formats: formatAnd(e.formats) })}
      </Banner>
    </>
  );
}

/** Files it draws in the review, over what it asks for. */
export function ReviewFormats({ e }: ExtensionPartProps): JSX.Element | null {
  const rows = useFormats(e);
  if (e.formats.length === 0) return null;
  return (
    <>
      <Heading level={3} flush title={t("ext.formats")}>
        {t("ext.formats.lead.review")}
      </Heading>
      {rows !== null ? <FormatTable e={e} rows={rows} asked /> : null}
    </>
  );
}

/** What Remove takes of an extension that draws files: its pictures, never the tags; nothing while it draws none. */
export function RemoveFormats({ e }: ExtensionPartProps): JSX.Element | null {
  const rows = useFormats(e);
  const given = (rows ?? []).filter((f) => f.refused === "" && f.files > 0);
  if (given.length === 0) return null;
  return (
    <p>
      {t("ext.remove.pictures", {
        count: picturesOf(given),
        formats: formatAnd(given.map((f) => f.format)),
      })}
    </p>
  );
}
