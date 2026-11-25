// The filter of the open folder: a part of a name, a kind of file, and tags.
// Pure. The files are filtered by the library (all of it goes into the
// query); the subfolders, which are not in a query, are filtered here by
// name only. The kind is the folder's own: it is stored with the folder and
// comes back when the folder is opened again (ADR 0020).

/** The kinds the toolbar offers. "media" is images and video; "other" is everything that is neither. */
export type KindFilter = "all" | "media" | "image" | "video" | "other";

export const kindFilters: readonly KindFilter[] = ["all", "media", "image", "video", "other"];

export interface Filter {
  readonly text: string;
  readonly kind: KindFilter;
  /** Tags every file shown must carry. */
  readonly tags: readonly number[];
}

export const none: Filter = { text: "", kind: "all", tags: [] };

/** The kind a folder stored, as the toolbar names it; every kind for none, or for one this UI does not know. */
export function kindOf(shows: string | undefined): KindFilter {
  const kind = kindFilters.find((k) => k !== "all" && k === shows);
  return kind ?? "all";
}

/** The kind as a folder stores it: "" for every kind. */
export const showsOf = (kind: KindFilter): string => (kind === "all" ? "" : kind);

/** The filter of another folder: the kind it stored, with no text and no tags, which were for this one. */
export const forAnotherFolder = (shows: string | undefined): Filter => ({ ...none, kind: kindOf(shows) });

/** The tag added to the filter, or taken out of it when it is there. */
export function toggleTag(filter: Filter, tag: number): Filter {
  const tags = filter.tags.includes(tag) ? filter.tags.filter((t) => t !== tag) : [...filter.tags, tag];
  return { ...filter, tags };
}

const kinds: Readonly<Record<KindFilter, readonly string[]>> = {
  all: [],
  media: ["image", "video"],
  image: ["image"],
  video: ["video"],
  other: ["document", "text", "other"],
};

/** The kinds of file a query asks for; none means every kind. */
export const kindsOf = (kind: KindFilter): string[] => [...kinds[kind]];

/** The text as it is searched for: without the blanks around it. */
export const wanted = (text: string): string => text.trim();

/** True while the folder shows less than it holds. */
export const isActive = (filter: Filter): boolean =>
  wanted(filter.text) !== "" || filter.kind !== "all" || filter.tags.length > 0;

/** The folders whose name holds the text, whatever its case. The same list when there is no text. */
export function byName<D extends { readonly name: string }>(dirs: readonly D[], text: string): readonly D[] {
  const part = wanted(text).toLowerCase();
  return part === "" ? dirs : dirs.filter((d) => d.name.toLowerCase().includes(part));
}
