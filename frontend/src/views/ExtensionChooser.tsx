// The chooser of an extension's folder and file fields (board 205): the
// Chooser in a Dialog over the window, over the extension's own dialog
// too. Its title says what is chosen, its foot whom for; Choose takes the
// picked row, or for a folder field the open folder when none is picked;
// Clear, at the start of the foot, empties a field that is not required
// and holds a value.
// The words, the counts and the thumbnails' addresses are made here; the
// rows are Go's (extensionchooser.ts). The only markup written here is
// layout.

import type { JSX } from "preact";
import * as chooser from "../extensionchooser";
import type { ChooserOpen } from "../extensionchooser";
import { errorText, formatNumber, t } from "../i18n";
import { thumbUrl } from "../picture";
import { Chooser, Dialog, DIALOG_WIDE, type ChooserItem, type ChooserState, type ChooserWords } from "../ui";

/** The chooser's dialog while one is open. */
export function ExtensionChooser(): JSX.Element | null {
  const open = chooser.open.value;
  return open ? <ChooserDialog open={open} /> : null;
}

/** The rows as the Chooser draws them: a folder with its count, a file with its thumbnail, a found row with its folder. */
export function itemsOf(open: ChooserOpen): ChooserItem[] {
  return open.rows.map((r) => ({
    key: r.key,
    name: r.name,
    kind: r.kind,
    title: r.path,
    ...(r.kind === "folder" && r.count > 0 ? { count: formatNumber(r.count) } : {}),
    ...(r.detail !== "" ? { detail: r.detail } : {}),
    ...(r.kind === "file" && r.thumbV !== "" ? { src: thumbUrl(r.file, r.thumbV) } : {}),
  }));
}

/** What stands in place of the rows: the first read, a read that failed, or nothing found by the words the rows were asked with. */
export function stateOf(open: ChooserOpen): ChooserState {
  if (open.failed) return "failed";
  if (!open.page) return "loading";
  return open.found !== "" && open.rows.length === 0 ? "none" : "ready";
}

/** The name of the folder open, as its last crumb says it; "" at the top. */
const openName = (open: ChooserOpen): string => open.page?.crumbs.at(-1) ?? "";

/** The path from the top of what the extension may see: its picked folders, or the library. */
function crumbsOf(open: ChooserOpen): string[] {
  const page = open.page;
  if (!page) return [];
  const top = page.scoped ? t("ext.chooser.maySee", { name: open.at.name }) : t("ext.chooser.library");
  return [top, ...page.crumbs];
}

/** The count at the end of the path: what was found, the files of a folder for a file field, else its folders. */
function badgeOf(open: ChooserOpen): string | undefined {
  const page = open.page;
  if (!page || open.failed) return undefined;
  if (open.found !== "") return t("ext.chooser.found", { count: page.folders + page.files });
  if (open.pick === "file" && page.folder !== "") return t("files.count", { count: page.files });
  return t("folders.count", { count: page.folders });
}

/** The find field's name: in the folder open, or in the library; none at the top of picked folders, and none until the first read is in. */
function findLabelOf(open: ChooserOpen): string | undefined {
  const page = open.page;
  if (!page) return undefined;
  if (page.folder !== "") return t("ext.chooser.findIn", { name: openName(open) });
  return page.scoped ? undefined : t("ext.chooser.findLibrary");
}

/** The line under the rows: what the chooser is held to, the extension's folders and the never-send rules, while they apply. */
function noteOf(open: ChooserOpen): string | undefined {
  const page = open.page;
  if (!page) return undefined;
  const { name } = open.at;
  if (page.scoped)
    return page.held ? t("ext.chooser.note.scopedHeld", { name }) : t("ext.chooser.note.scoped", { name });
  return page.held ? t("ext.chooser.note.held") : undefined;
}

/** The chooser's words in the app's language. */
function wordsOf(open: ChooserOpen): ChooserWords {
  const files = open.pick === "file";
  const name = openName(open);
  return {
    path: t("ext.chooser.path"),
    list: files ? t("ext.chooser.list.files") : t("ext.chooser.list.folders"),
    loading: t("ext.chooser.loading"),
    empty: files ? t("ext.chooser.empty.files") : t("ext.chooser.empty.folders"),
    none: t("ext.chooser.none"),
    ...(name !== "" ? { noneDetail: t("ext.chooser.noneDetail", { name }) } : {}),
    failed: t("ext.chooser.failed"),
    ...(open.failed ? { failedDetail: errorText(open.failed) } : {}),
    retry: t("ext.chooser.retry"),
  };
}

/** What is given only when there is something to give: the badge, the find field's name, the note. */
function optional(open: ChooserOpen): { badge?: string; findLabel?: string; note?: string } {
  const badge = badgeOf(open);
  const findLabel = findLabelOf(open);
  const note = noteOf(open);
  return {
    ...(badge === undefined ? {} : { badge }),
    ...(findLabel === undefined ? {} : { findLabel }),
    ...(note === undefined ? {} : { note }),
  };
}

export interface ChooserDialogProps {
  open: ChooserOpen;
}

/** The Dialog around the Chooser: Choose a folder or Choose a file, Clear for an optional field that holds a value, For the extension, Cancel and Choose. */
function ChooserDialog({ open }: ChooserDialogProps): JSX.Element {
  const folders = open.pick === "folder";
  return (
    <Dialog
      title={folders ? t("ext.form.chooseFolder") : t("ext.form.chooseFile")}
      width={DIALOG_WIDE}
      from={t("ext.chooser.for", { name: open.at.name })}
      confirm={t("ext.form.choose")}
      confirmDisabled={chooser.choice(open) === null}
      cancel={t("ext.cancel")}
      {...(open.at.clearable ? { secondary: t("ext.chooser.clear"), onSecondary: chooser.clear } : {})}
      onConfirm={() => chooser.choose()}
      onCancel={chooser.cancel}
    >
      <Chooser
        pick={open.pick}
        aria-label={open.at.label}
        crumbs={crumbsOf(open)}
        items={itemsOf(open)}
        value={open.value}
        query={open.query}
        state={stateOf(open)}
        words={wordsOf(open)}
        {...optional(open)}
        onNavigate={chooser.navigate}
        onPick={chooser.pick}
        onOpen={(key) => chooser.go(key)}
        onUp={chooser.up}
        onChoose={chooser.choose}
        onQuery={chooser.find}
        onRetry={chooser.retry}
        onMore={chooser.more}
      />
    </Dialog>
  );
}
