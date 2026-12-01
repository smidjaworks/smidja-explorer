// "New tag" in the tag manager (board 49): a dialog of a name and a kind.
// The name takes a kind prefix as the tag field does, read by Go (ADR 0049
// §6), and the picker follows it; picking another kind rewrites the
// prefix, so the two always agree. A name the kind has, or another tag's
// other name in any kind, turns the button into "Open" that tag, and
// nothing is made; the same name in another kind is said under the field.
// The only markup written here is layout.

import type { JSX, RefObject } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import * as api from "../api";
import type { Tag, TagKind } from "../api";
import { errorText, t, type MessageKey } from "../i18n";
import { isKind, KINDS } from "../kinds";
import { latest } from "../latest";
import { aliasKey } from "../newname";
import { normal } from "../tagging";
import * as tm from "../tagmanager";
import { Dialog, Field, Menu, Picker, type MenuEntry } from "../ui";
import { kindA, kindName, kindWord } from "./kindText";

/** The dialog while "New tag" is open, or nothing. */
export function NewTagDialog(): JSX.Element | null {
  return tm.creating.value ? <NewTagForm /> : null;
}

/** "A character tag has this name already.", a whole sentence per kind for its article. */
const TAKEN = {
  character: "tagman.new.taken.character",
  series: "tagman.new.taken.series",
  person: "tagman.new.taken.person",
  artist: "tagman.new.taken.artist",
  medium: "tagman.new.taken.medium",
  subject: "tagman.new.taken.subject",
  general: "tagman.new.taken.general",
  meta: "tagman.new.taken.meta",
} as const satisfies Record<TagKind, MessageKey>;

/** What is typed, as Go reads it: the kind its prefix names ("" for none) and the name after it. */
interface Typed {
  prefix: TagKind | "";
  name: string;
}

/** What the dialog says of the name before anything is made. */
interface Check {
  /** The tag that has the name already, of the kind or as its other name: the button opens it. */
  blocking: Tag | undefined;
  error: string | undefined;
  hint: string;
}

/** The name and kind against the tags: taken in the kind, another tag's other name, or the name of a tag of another kind. */
function check(typed: Typed, kind: TagKind, tags: readonly Tag[]): Check {
  const name = normal(typed.name);
  const taken = name === "" ? undefined : tags.find((x) => x.type === kind && normal(x.name) === name);
  if (taken) return { blocking: taken, error: t(TAKEN[kind]), hint: "" };
  const alias = aliasKey(typed.name);
  const owner = alias === "" ? undefined : tags.find((x) => (x.aliases ?? []).includes(alias));
  if (owner) {
    const values = { alias: typed.name, name: owner.name, kind: kindWord(owner.type) };
    return { blocking: owner, error: t("tagman.new.isAlias", values), hint: "" };
  }
  const other = name === "" ? undefined : tags.find((x) => x.type !== kind && normal(x.name) === name);
  const hint = other ? t("tagman.new.otherKind", { kind: kindA(other.type) }) : t("tagman.new.hint");
  return { blocking: undefined, error: undefined, hint };
}

/** Reads the prefix of the text with Go whenever it changes; the newest answer only. */
function useTyped(text: string): Typed {
  const [typed, setTyped] = useState<Typed>({ prefix: "", name: text });
  const reads = useRef(latest());
  useEffect(() => {
    void reads.current.read(
      () => api.completeTag(text),
      (c) => setTyped({ prefix: isKind(c.kind) ? c.kind : "", name: c.name }),
      () => setTyped({ prefix: "", name: text.trim() }),
    );
  }, [text]);
  return typed;
}

export interface KindChoiceProps {
  kind: TagKind;
  onSelect: (kind: TagKind) => void;
}

/** The kind, a picker whose list opens under it, in the kind order. */
function KindChoice({ kind, onSelect }: KindChoiceProps): JSX.Element {
  const [open, setOpen] = useState(false);
  const items = KINDS.map((k): MenuEntry<TagKind> => ({ value: k, label: kindName(k), active: k === kind }));
  const pick = (k: TagKind): void => {
    setOpen(false);
    onSelect(k);
  };
  return (
    <div class="tagman__choice">
      <span class="tagman__note">{t("tagman.new.kind")}</span>
      <Picker value={kindName(kind)} expanded={open} onClick={() => setOpen(!open)} />
      {open ? (
        <Menu
          autoFocus
          aria-label={t("tagman.new.kind")}
          items={items}
          onSelect={pick}
          onClose={() => setOpen(false)}
        />
      ) : null}
    </div>
  );
}

/** The name field, which takes the cursor as the dialog opens; Enter does what the button says. */
function useNameCursor(): RefObject<HTMLFormElement | null> {
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => {
    form.current?.querySelector("input")?.focus();
  }, []);
  return form;
}

/** The fields and the button: "Make the tag", or "Open" the tag that has the name. */
function NewTagForm(): JSX.Element {
  const [text, setText] = useState("");
  const [chosen, setChosen] = useState<TagKind>(() => tm.startKind());
  const typed = useTyped(text);
  const kind = typed.prefix || chosen;
  const said = check(typed, kind, tm.tags.value);
  const refused = tm.createRefused.value;
  const form = useNameCursor();
  const edit = (next: string): void => {
    tm.createRefused.value = null;
    setText(next);
  };
  const pickKind = (k: TagKind): void => {
    setChosen(k);
    if (typed.prefix !== "") edit(`${k}:${typed.name}`);
  };
  const confirm = (): void => {
    if (said.blocking) tm.openMade(said.blocking);
    else if (typed.name.trim() !== "") void tm.create(kind, text);
  };
  const submit = (event: Event): void => {
    event.preventDefault();
    confirm();
  };
  const error = said.error ?? (refused ? errorText(refused) : undefined);
  return (
    <Dialog
      title={t("tagman.new.title")}
      confirm={said.blocking ? t("tagman.new.open", { name: said.blocking.name }) : t("tagman.new.make")}
      cancel={t("tagman.new.cancel")}
      onConfirm={confirm}
      onCancel={tm.stopNew}
    >
      <form class="tagman__split" ref={form} onSubmit={submit}>
        <Field
          label={t("tagman.new.name")}
          value={text}
          spellcheck={false}
          {...(error ? { error } : { hint: said.hint })}
          onChange={edit}
        />
        <KindChoice kind={kind} onSelect={pickKind} />
      </form>
    </Dialog>
  );
}
