// A form's fields over the library (components §8): tag, folder and file,
// each through the app's own chooser, never the system's dialog. The form
// (step 4.4) keeps their values and hands each its value and its change.

import type { JSX } from "preact";
import { t } from "../../i18n";
import { Chip } from "../Chip";
import { Field } from "../Field";
import { InlineError } from "../InlineError";
import { Picker } from "../Picker";
import type { BlockEnv } from "./env";
import type { FormField } from "./types";

export interface LibraryFieldProps<V> {
  field: FormField;
  value: V;
  onChange: (value: V) => void;
  /** Go's check or the tool's errors reply, under the field. */
  error?: string;
  env: BlockEnv;
}

/** At most this many tags in a tag field, as the schema allows. */
const MOST_TAGS = 50;

/** The tag field: the app's tag field with the names chosen as chips; a new name only with create, up to max. */
export function TagValueField({
  field,
  value,
  onChange,
  error,
  env,
}: LibraryFieldProps<readonly string[]>): JSX.Element {
  const most = Math.min(field.max ?? MOST_TAGS, MOST_TAGS);
  const disabled = field.disabled === true;
  const chips = value.map((name) => (
    <Chip
      key={name}
      variant={env.knownTags.has(name) ? "tag" : "suggested"}
      {...(disabled ? {} : { onRemove: () => onChange(value.filter((n) => n !== name)) })}
      removeLabel={t("ext.field.removeTag", { name })}
    >
      {name}
    </Chip>
  ));
  const onAdd = (name: string): void => {
    const known = env.knownTags.has(name) || field.create === true;
    if (name !== "" && known && !value.includes(name) && value.length < most) onChange([...value, name]);
  };
  const input = env.tagInput;
  if (!input || disabled) {
    return (
      <Field label={field.label} readOnly {...(field.hint ? { hint: field.hint } : {})} {...(error ? { error } : {})}>
        {chips}
      </Field>
    );
  }
  return input({
    label: field.label,
    ...(field.hint ? { hint: field.hint } : {}),
    ...(error ? { error } : {}),
    disabled,
    create: field.create === true,
    names: value,
    onAdd,
    chips,
  });
}

export interface PickedFieldProps {
  field: FormField;
  /** The chosen thing's words in the Picker, or what to do when none is chosen. */
  shown: string;
  mono: boolean;
  error: string | undefined;
  onPick: () => void;
}

/** A field that opens a chooser: its label over a Picker, its hint or its error under it. */
function PickedField({ field, shown, mono, error, onPick }: PickedFieldProps): JSX.Element {
  return (
    <div class="xb-field" role="group" aria-label={field.label}>
      <span class="ap-field__label">{field.label}</span>
      <Picker value={shown} fill mono={mono} {...(field.disabled === true ? {} : { onClick: onPick })} />
      {error ? (
        <InlineError>{error}</InlineError>
      ) : field.hint ? (
        <span class="ap-field__hint">{field.hint}</span>
      ) : null}
    </div>
  );
}

/** The folder field: a Picker opening the app's folder chooser, held to the extension's folders. */
export function FolderValueField({ field, value, onChange, error, env }: LibraryFieldProps<string>): JSX.Element {
  const choose = env.chooseFolder;
  return (
    <PickedField
      field={field}
      shown={value === "" ? t("ext.field.chooseFolder") : value}
      mono={value !== ""}
      error={error}
      onPick={() => {
        void choose?.(value).then((path) => {
          if (path !== null) onChange(path);
        });
      }}
    />
  );
}

/** The file field: a Picker opening the app's file chooser of the library; the value is a ref. */
export function FileValueField({
  field,
  value,
  onChange,
  error,
  env,
}: LibraryFieldProps<number | undefined>): JSX.Element {
  const choose = env.chooseFile;
  const file = value === undefined ? undefined : env.file(value);
  return (
    <PickedField
      field={field}
      shown={file ? file.name : t("ext.field.chooseFile")}
      mono={false}
      error={error}
      onPick={() => {
        void choose?.(value).then((ref) => {
          if (ref !== null) onChange(ref);
        });
      }}
    />
  );
}
