// The UI's calls to Go: metadata in the file (design board 31).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  MetadataExposure,
  MetadataField as MetadataFieldDTO,
  MetadataPart as MetadataPartDTO,
  MetadataPlace,
} from "../../bindings/reflib/internal/api/models";
import * as LibraryService from "../../bindings/reflib/internal/app/libraryservice";

/** What the app knows of a file's metadata: no image, not read yet (it is read with the thumbnail), none in it, or found. */
export type MetadataState = "not_image" | "not_read" | "none" | "found";
/** The parts of the panel: camera (EXIF), text in the file (PNG text), description and rights (XMP, then IPTC and EXIF). */
export type MetadataPartCode = "camera" | "text" | "rights";
/** A field with a well-known meaning, which the UI names; "" for any other, shown under its own name. */
export type MetadataFieldCode =
  | ""
  | "camera"
  | "lens"
  | "taken"
  | "edited"
  | "exposure"
  | "software"
  | "location"
  | "title"
  | "creator"
  | "rights"
  | "description"
  | "comment";

const metadataStates: readonly MetadataState[] = ["not_image", "not_read", "none", "found"];
const metadataParts: readonly MetadataPartCode[] = ["camera", "text", "rights"];
const metadataFieldCodes: readonly MetadataFieldCode[] = [
  "camera",
  "lens",
  "taken",
  "edited",
  "exposure",
  "software",
  "location",
  "title",
  "creator",
  "rights",
  "description",
  "comment",
];

/** The parts of an exposure; each 0 when the file does not give it. */
export type { MetadataExposure };

/** The place a file's metadata gives (board 149): a position, an altitude, names as written; all empty when it gives none. */
export type { MetadataPlace };

/** One value of the metadata. */
export interface MetadataField {
  code: MetadataFieldCode;
  /** Where it was read: "exif", "xmp", "iptc" or "png". */
  origin: string;
  /** Its name as the file has it ("parameters", "Orientation", "xmp:CreatorTool"). */
  name: string;
  /** The value as written; empty for "exposure" and "location". */
  text: string;
  /** "taken" and "edited": the date in Unix ms; 0 when the text is no date, then the text is shown. */
  atMs: number;
  /** "exposure" only. */
  exposure: MetadataExposure;
  /** "location" only: degrees, south and west negative. */
  lat: number;
  lon: number;
}

/** A part of the panel with its fields, in the order shown. */
export interface MetadataPart {
  code: MetadataPartCode;
  fields: MetadataField[];
}

/** The metadata embedded in a file, read-only. Parts are only those with a field. */
export interface FileMetadata {
  state: MetadataState;
  parts: MetadataPart[];
  /** IPTC keywords and XMP subjects, each once. They are not tags. */
  keywords: string[];
  /** Every other field, under its own name. */
  other: MetadataField[];
  /** Where the picture was taken, as the file says. */
  place: MetadataPlace;
  /** Whether the picture is a photo, by Go's one test; only asked for a file with a place. */
  photo: boolean;
}

const isOneOf = <T extends string>(all: readonly T[], s: string): s is T => all.some((v) => v === s);

function toMetadataField(f: MetadataFieldDTO): MetadataField {
  return { ...f, code: isOneOf(metadataFieldCodes, f.code) ? f.code : "" };
}

function toMetadataParts(parts: MetadataPartDTO[] | null): MetadataPart[] {
  const out: MetadataPart[] = [];
  for (const p of parts ?? []) {
    if (isOneOf(metadataParts, p.code)) out.push({ code: p.code, fields: (p.fields ?? []).map(toMetadataField) });
  }
  return out;
}

/** The metadata embedded in a file, as the worker read it when it made the thumbnail. */
export async function fileMetadata(id: number): Promise<FileMetadata> {
  const m = await LibraryService.FileMetadata(id);
  return {
    state: isOneOf(metadataStates, m.state) ? m.state : "none",
    parts: toMetadataParts(m.parts),
    keywords: m.keywords ?? [],
    other: (m.other ?? []).map(toMetadataField),
    place: m.place,
    photo: m.photo,
  };
}
