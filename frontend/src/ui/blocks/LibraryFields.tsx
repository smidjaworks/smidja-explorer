// A form's fields over the library (components §8): tag, folder and file,
// each through the app's own chooser, never the system's dialog. The form
// (step 4.4) keeps their values and hands each its value and its change.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { t } from "../../i18n";
import { Chip } from "../Chip";
import { Field } from "../Field";
import { Picker } from "../Picker";
import type { BlockEnv } from "./env";
import { MOST_TAGS } from "./formvalues";
import type { FormField } from "./types";

export interface LibraryFieldProps<V> {
  field: FormField;
  value: V;
  onChange: (value: V) => void;
  /** Go's check or the tool's errors reply, under the field. */
  error?: string;
  env: BlockEnv;
}

/**
 * The tag field: the app's tag field with the names chosen as chips, up to
 * max. Which names it offers (the library's, a new one only with create) is
 * the tag field's, and Go checks them again; a name the library has is drawn
 * as its tag, a new one as suggested.
 */
export function TagValueField({
  field,
  value,
  onChange,
  error,
  env,
}: LibraryFieldProps<readonly string[]>): JSX.Element {
  const most = Math.min(field.max ?? MOST_TAGS, MOST_TAGS);
  const disabled = field.disabled === true;
  // The names chosen that the tag field said the library has, beyond those the view named.
  const [library, setLibrary] = useState<ReadonlySet<string>>(new Set());
  const known = (name: string): boolean => field.create !== true || env.knownTags.has(name) || library.has(name);
  const chips = value.map((name) => (
    <Chip
      key={name}
      variant={known(name) ? "tag" : "suggested"}
      {...(disabled ? {} : { onRemove: () => onChange(value.filter((n) => n !== name)) })}
      removeLabel={t("ext.form.removeTag", { name })}
    >
      {name}
    </Chip>
  ));
  const onAdd = (name: string, inLibrary: boolean): void => {
    if (name === "" || value.includes(name) || value.length >= most) return;
    if (inLibrary) setLibrary((now) => new Set(now).add(name));
    onChange([...value, name]);
  };
  const input = env.tagInput;
  if (!input || disabled) {
    // Disabled, it cannot be typed in now; without the app's tag field, it is only read.
    return (
      <Field
        label={field.label}
        {...(disabled ? { disabled } : { readOnly: true })}
        {...(field.hint ? { hint: field.hint } : {})}
        {...(error ? { error } : {})}
      >
        {chips}
      </Field>
    );
  }
  return input({
    label: field.label,
    ...(field.hint ? { hint: field.hint } : {}),
    ...(error ? { error } : {}),
    create: field.create === true,
    names: value,
    onAdd,
    chips,
  });
}

/** A folder or file field: also the id of its form, by which the app's chooser is opened for it. */
export interface ChosenFieldProps<V> extends LibraryFieldProps<V> {
  form: string;
}

export interface PickedFieldProps<V> {
  field: FormField;
  /** The chosen thing's words in the Picker, "" when none is chosen. */
  shown: string;
  /** What to do while none is chosen, in mute: the view's placeholder, else the app's. */
  placeholder: string;
  /** The Picker's tooltip, when it says more than what is shown: a file's whole path. */
  title?: string | undefined;
  /** In place of the field's hint: where the chosen file is. */
  hint?: string | undefined;
  mono: boolean;
  error: string | undefined;
  /** The app's chooser from the current value; undefined where the place has none (the Picker is disabled). */
  choose: (() => Promise<V | null>) | undefined;
  onChange: (value: V) => void;
}

/** A field that opens a chooser: a Field with its label over a Picker, its hint or its error under it; a chooser that fails says so there. */
function PickedField<V>({
  field,
  shown,
  placeholder,
  title,
  hint = field.hint,
  mono,
  error,
  choose,
  onChange,
}: PickedFieldProps<V>): JSX.Element {
  const [failed, setFailed] = useState(false);
  const pick = (): void => {
    if (!choose) return;
    setFailed(false);
    choose().then(
      (v) => {
        if (v !== null) onChange(v);
      },
      () => setFailed(true),
    );
  };
  const line = error ?? (failed ? t("ext.form.chooserFailed") : undefined);
  return (
    <Field
      label={field.label}
      {...(hint ? { hint } : {})}
      {...(line ? { error: line } : {})}
      control={
        <Picker
          value={shown}
          placeholder={placeholder}
          fill
          mono={mono}
          {...(title ? { title } : {})}
          disabled={field.disabled === true || !choose}
          onClick={pick}
        />
      }
    />
  );
}

/** The folder field: a Picker opening the app's folder chooser, held to the extension's folders. */
export function FolderValueField({ form, field, value, onChange, error, env }: ChosenFieldProps<string>): JSX.Element {
  const choose = env.chooseFolder;
  const at = { form, field: field.name, label: field.label, clearable: field.required !== true && value !== "" };
  return (
    <PickedField<string>
      field={field}
      shown={value}
      placeholder={field.placeholder ?? t("ext.form.chooseFolder")}
      mono
      error={error}
      choose={choose ? () => choose(at, value) : undefined}
      onChange={onChange}
    />
  );
}

/** The file field: a Picker opening the app's file chooser of the library; the value is a ref. */
export function FileValueField({
  form,
  field,
  value,
  onChange,
  error,
  env,
}: ChosenFieldProps<number | undefined>): JSX.Element {
  const choose = env.chooseFile;
  const file = value === undefined ? undefined : env.file(value);
  const at = { form, field: field.name, label: field.label, clearable: field.required !== true && value !== undefined };
  const folder = file?.folder;
  return (
    <PickedField<number | undefined>
      field={field}
      shown={file ? file.name : ""}
      placeholder={field.placeholder ?? t("ext.form.chooseFile")}
      title={file && folder ? t("ext.form.filePath", { folder, name: file.name }) : undefined}
      hint={folder ? t("ext.form.inFolder", { folder }) : field.hint}
      mono
      error={error}
      choose={choose ? () => choose(at, value) : undefined}
      onChange={onChange}
    />
  );
}
