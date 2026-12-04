// Import from a folder on screen (design boards 54 and 116): the first dialog
// with From, Into, the files already there, the tags for every file and the
// kinds of the subfolder levels; the look; the files already there asked
// about once. The form dialogs are at FORM_WIDTH, their groups in two columns
// (board 116); the questions stay 440px. The preview and the result are in
// ImportPreview and ImportResult. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { FolderImport, FolderImportPlan, FolderLevel } from "../api";
import { errorText, formatSize, namesAndMore, t } from "../i18n";
import * as fi from "../folderimport";
import { isKind, kindOrder } from "../kinds";
import {
  Button,
  Checkbox,
  Chip,
  Dialog,
  Field,
  FORM_WIDTH,
  Heading,
  ListRow,
  InlineError,
  Picker,
  Progress,
  SegmentedControl,
  Table,
  type MenuEntry,
  type TableColumn,
  MenuButton,
} from "../ui";
import { AnotherTag, ImportPreview } from "./ImportPreview";
import { ImportResult, KeptResult, SkippedList } from "./ImportResult";
import { looking } from "../viewer";

/** Whichever dialog of the import is open, or nothing. */
export function FolderImportDialogs(): JSX.Element | null {
  const c = fi.choices.value;
  if (c) return <ChoicesDialog choices={c} />;
  if (fi.skippedOpen.value) return <SkippedList />;
  if (fi.kept.value) return looking() ? null : <KeptResult />; // read again from History (board 63)
  const now = fi.now.value;
  return now ? <RunDialog now={now} /> : null;
}

export interface RunDialogProps {
  now: FolderImport;
}

/** The dialog of the import under way: while it looks, its plan, or its result. */
function RunDialog({ now }: RunDialogProps): JSX.Element | null {
  if ((now.phase === "looking" || now.phase === "waiting") && fi.lookShown.value) return <LookDialog now={now} />;
  if (now.phase === "ready" && now.plan && fi.planOpen.value) return <PlanDialog now={now} plan={now.plan} />;
  if (now.phase === "done" && now.result && fi.resultOpen.value && !looking()) {
    return <ImportResult now={now} result={now.result} />; // the look-only viewer over its pictures hides it (board 57)
  }
  return null;
}

export interface PlanDialogProps {
  now: FolderImport;
  plan: FolderImportPlan;
}

/** The plan: another tag being named, the question about the same files, or the preview. */
function PlanDialog({ now, plan }: PlanDialogProps): JSX.Element {
  if (fi.typing.value) return <AnotherTag name={fi.typing.value} />;
  if (plan.askSame && plan.same.length > 0 && fi.sameAnswer.value === null) return <SameDialog now={now} />;
  return <ImportPreview now={now} plan={plan} />;
}

export interface ChoicesDialogProps {
  choices: fi.Choices;
}

/** The first dialog (board 116): where from and to and the files already there at the left, the tags at the right. */
function ChoicesDialog({ choices }: ChoicesDialogProps): JSX.Element {
  const ready = choices.from !== "" && choices.into !== "";
  return (
    <Dialog
      title={t("folderImport.title")}
      confirm={t("folderImport.look")}
      confirmDisabled={!ready}
      cancel={t("folderImport.cancel")}
      onConfirm={() => void fi.look()}
      onCancel={fi.close}
      width={FORM_WIDTH}
    >
      <div class="folder-import folder-import--form">
        <div class="folder-import__column">
          <PlacePickers choices={choices} />
          <SameChoice choices={choices} />
        </div>
        <div class="folder-import__column">
          <TagsForAll tags={choices.tags} />
          <Levels choices={choices} />
        </div>
      </div>
    </Dialog>
  );
}

/** From and Into, each opening the system's folder picker, the refusal under the one it is about, then what the import does. */
function PlacePickers({ choices }: ChoicesDialogProps): JSX.Element {
  const refused = fi.refused.value;
  const place = refused ? fi.refusalPlace(refused) : undefined;
  return (
    <div class="folder-import__group">
      <Heading level={4} title={t("folderImport.places")} />
      <span class="picker-anchor">
        <Picker
          label={t("folderImport.from")}
          value={choices.from || t("folderImport.choose")}
          mono
          fill
          onClick={() => void fi.chooseFrom(t("folderImport.pickFrom"))}
        />
      </span>
      <InlineError>{refused && place === "from" ? errorText(refused) : null}</InlineError>
      <span class="picker-anchor">
        <Picker
          label={t("folderImport.into")}
          value={choices.into || t("folderImport.choose")}
          mono
          fill
          onClick={() => void fi.chooseInto(t("folderImport.pickInto"))}
        />
      </span>
      <InlineError>{refused && place === "into" ? errorText(refused) : null}</InlineError>
      <p class="hint">{t("folderImport.copies", { path: choices.into || "…" })}</p>
    </div>
  );
}

/** The files already in the library folder: skipped, or asked about once; what each means under it. */
function SameChoice({ choices }: ChoicesDialogProps): JSX.Element {
  const title = t("folderImport.same", { path: choices.into || "…" });
  return (
    <div class="folder-import__group">
      <Heading level={4} title={title} />
      <SegmentedControl<"skip" | "ask">
        aria-label={title}
        options={[
          { value: "skip", label: t("folderImport.same.skip") },
          { value: "ask", label: t("folderImport.same.ask") },
        ]}
        value={choices.askSame ? "ask" : "skip"}
        onChange={(v) => fi.setAskSame(v === "ask")}
      />
      <p class="hint">{t("folderImport.same.hint")}</p>
    </div>
  );
}

export interface TagsForAllProps {
  tags: readonly string[];
}

/** The tags for every file, typed as in the tag field; Enter adds one. */
function TagsForAll({ tags }: TagsForAllProps): JSX.Element {
  const [text, setText] = useState("");
  const add = (event: Event): void => {
    event.preventDefault();
    fi.addTag(text);
    setText("");
  };
  return (
    <form class="folder-import__group" onSubmit={add}>
      <Heading level={4} title={t("folderImport.tags")} />
      <Field
        icon="plus"
        aria-label={t("folderImport.tags")}
        placeholder={t("folderImport.addTag")}
        hint={t("folderImport.tags.hint")}
        value={text}
        spellcheck={false}
        onChange={setText}
      >
        {tags.map((tag) => (
          <TypedChip key={tag} text={tag} />
        ))}
      </Field>
    </form>
  );
}

export interface TypedChipProps {
  text: string;
}

/** A tag typed for every file, with its kind in words. */
function TypedChip({ text }: TypedChipProps): JSX.Element {
  const { kind, name } = fi.splitTyped(text);
  return (
    <Chip
      {...(isKind(kind) ? { kind: t(`tags.kind.${kind}`) } : {})}
      onRemove={() => fi.removeTag(text)}
      removeLabel={t("folderImport.removeTag", { name })}
    >
      {name}
    </Chip>
  );
}

/** The checkbox for subfolder names, and a kind for each level. */
function Levels({ choices }: ChoicesDialogProps): JSX.Element | null {
  if (choices.levels.length === 0) return null;
  return (
    <div class="folder-import__group">
      <Heading level={4} title={t("folderImport.names.title")} />
      <Checkbox checked={choices.byNames} label={t("folderImport.byNames")} onChange={fi.setByNames} />
      {choices.byNames ? (
        <>
          <div class="folder-import__levels">
            {choices.levels.map((level, i) => (
              <LevelRow key={i} index={i} level={level} kind={choices.kinds[i] ?? ""} />
            ))}
          </div>
          <p class="hint">{t("folderImport.levels.hint")}</p>
        </>
      ) : null}
    </div>
  );
}

export interface LevelRowProps {
  index: number;
  level: FolderLevel;
  kind: string;
}

/** A level shows up to this many of its names, then how many more (board 116, D6). */
export const SHOWN_NAMES = 6;

/** One level: its names, up to six and how many more, and its kind. */
function LevelRow({ index, level, kind }: LevelRowProps): JSX.Element {
  const names = namesAndMore(level.names.slice(0, SHOWN_NAMES), level.names.length);
  return (
    <ListRow
      columns="64px minmax(0, 1fr) 150px"
      cells={[
        t("folderImport.level", { level: index + 1 }),
        names,
        { text: <KindPicker kind={kind} onPick={(k) => fi.setKind(index, k)} /> },
      ]}
    />
  );
}

export interface KindPickerProps {
  kind: string;
  onPick: (kind: string) => void;
}

/** A level's kind: a kind of tag, or Not a tag. */
function KindPicker({ kind, onPick }: KindPickerProps): JSX.Element {
  const items: MenuEntry<string>[] = [
    ...kindOrder().map((k) => ({ value: k, label: t(`tags.kind.${k}`), checked: k === kind })),
    "-",
    { value: "", label: t("folderImport.notATag"), checked: kind === "" },
  ];
  return <MenuButton label={t("folderImport.kind")} value={kindLabel(kind)} items={items} onSelect={onPick} />;
}

/** A kind's label, or Not a tag. */
export const kindLabel = (kind: string): string => (isKind(kind) ? t(`tags.kind.${kind}`) : t("folderImport.notATag"));

export interface NowProps {
  now: FolderImport;
}

/** The look: each file's MD5, or the wait for the library folder's. */
function LookDialog({ now }: NowProps): JSX.Element {
  const waiting = now.phase === "waiting";
  const label = waiting
    ? t("folderImport.waiting", { path: now.library, done: now.hashed, count: now.toHash })
    : t("folderImport.reading", { done: now.done, count: now.total });
  return (
    <Dialog
      title={t("folderImport.looking", { name: now.fromName })}
      confirm={t("transfer.hide")}
      cancel={t("folderImport.stop")}
      onConfirm={fi.hideLook}
      onCancel={fi.stop}
      onClose={fi.hideLook}
    >
      <Progress
        value={waiting ? now.hashed : now.done}
        max={Math.max(waiting ? now.toHash : now.total, 1)}
        tone={waiting ? "warn" : "accent"}
        label={label}
      />
      <p class="hint">
        {t(waiting ? "folderImport.waiting.text" : "folderImport.looking.text", { path: now.library })}
      </p>
    </Dialog>
  );
}

/** Ask me shows this many of the files already there, the paths whole, then how many more (board 116, panel 6). */
export const SAME_SHOWN = 6;

/** Ask me: the files already there, asked about once with the whole list, at FORM_WIDTH (board 116). */
function SameDialog({ now }: NowProps): JSX.Element | null {
  const plan = now.plan;
  if (!plan) return null;
  const more = plan.same.length - SAME_SHOWN;
  return (
    <Dialog
      title={t("folderImport.sameAsk.title", { count: plan.same.length, path: plan.library })}
      confirm={t("folderImport.sameAsk.skip")}
      cancel={t("folderImport.sameAsk.import")}
      onConfirm={() => fi.answerSame(false)}
      onCancel={() => fi.answerSame(true)}
      onClose={fi.back}
      width={FORM_WIDTH}
    >
      <p>{t("folderImport.sameAsk.text")}</p>
      <SameRows now={now} limit={SAME_SHOWN} />
      {more > 0 ? <p class="hint">{t("folderImport.sameAsk.more", { count: more })}</p> : null}
    </Dialog>
  );
}

export interface SameRowsProps {
  now: FolderImport;
  limit?: number;
  onOpen?: (file: number) => void;
}

/** Where in From, where in the library folder, the size at the right; nothing sorts, the plan's order. */
const sameColumns = (from: string, library: string): TableColumn<"in" | "there" | "size">[] => [
  { key: "in", label: t("folderImport.same.in", { name: from }), width: "minmax(0, 1fr)", mono: true },
  { key: "there", label: t("folderImport.same.there", { path: library }), width: "minmax(0, 1fr)", mono: true },
  { key: "size", label: t("folderImport.same.size"), width: "72px", align: "end", mono: true },
];

/** The files already there: where in From, where in the library folder, and the size. */
export function SameRows({ now, limit, onOpen }: SameRowsProps): JSX.Element | null {
  const plan = now.plan;
  if (!plan) return null;
  const rows = limit === undefined ? plan.same : plan.same.slice(0, limit);
  return (
    <Table
      aria-label={t("folderImport.same", { path: plan.library })}
      columns={sameColumns(plan.fromName, plan.library)}
      rows={rows}
      draw={(f) => ({
        key: f.path,
        cells: [
          f.path,
          { text: onOpen ? <SameLink there={f.there} id={f.thereId} onOpen={onOpen} /> : f.there },
          formatSize(f.size),
        ],
      })}
    />
  );
}

export interface SameLinkProps {
  there: string;
  id: number;
  onOpen: (file: number) => void;
}

/** The file in the library: a press opens it. */
function SameLink({ there, id, onOpen }: SameLinkProps): JSX.Element {
  return (
    <Button size="sm" variant="plain" onClick={() => onOpen(id)}>
      {there}
    </Button>
  );
}
