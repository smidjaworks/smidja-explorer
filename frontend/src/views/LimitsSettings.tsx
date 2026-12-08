// Settings › Background work › Limits (board 61, rule 11): the seven
// numbers the background work steps aside by, in four groups, each with its
// words, its default and its range in the hint. A value is stored on Enter
// or on leaving its field; Go refuses one out of its range, and the field
// says the range. "Back to the defaults" resets all seven without asking;
// its toast offers Put back.
// The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type * as api from "../api";
import { t } from "../i18n";
import * as limits from "../limits";
import { Field, Heading } from "../ui";

/** The Limits section, after the hours of board 7. */
export function LimitsPart(): JSX.Element {
  useEffect(() => void limits.load(), []);
  const now = limits.limits.value;
  return (
    <div class="limits">
      <Heading level={2} title={t("limits.title")} action={t("limits.reset")} onAction={() => void limits.reset()}>
        {t("limits.body")}
      </Heading>
      {now
        ? limits.LIMIT_GROUPS.map((g) => (
            <div class="limits__group" key={g.id}>
              <Heading level={3} flush title={t(`limits.group.${g.id}`)} />
              <div class="limits__fields">
                {g.keys.map((key) => (
                  <LimitField key={`${key}-${now.values[key]}-${limits.resets.value}`} name={key} now={now} />
                ))}
              </div>
            </div>
          ))
        : null}
    </div>
  );
}

/** A limit's default and range, as its words take them. */
const rangeOf = (name: limits.LimitKey, now: api.LimitsState): { default: number; min: number; max: number } => ({
  default: now.defaults[name],
  min: now.min[name],
  max: now.max[name],
});

/** Under the field: what it is with its default and range, "Changed." first when it is not the default; or why the value was not stored. */
function underField(name: limits.LimitKey, now: api.LimitsState): { hint: string } | { error: string } {
  const values = rangeOf(name, now);
  const problem = limits.problems.value[name];
  if (problem === "range") return { error: t(`limits.error.${name}`, values) };
  if (problem === "number") return { error: t("limits.error.number", { default: values.default }) };
  const hint = t(`limits.hint.${name}`, values);
  return { hint: limits.changed(name) ? t("limits.changed", { hint }) : hint };
}

export interface LimitFieldProps {
  name: limits.LimitKey;
  now: api.LimitsState;
}

/** One limit: its value typed, stored on Enter or on leaving the field. */
function LimitField({ name, now }: LimitFieldProps): JSX.Element {
  const [text, setText] = useState(String(now.values[name]));
  const save = (): void => void limits.set(name, text);
  return (
    <form
      class="limits__field"
      onSubmit={(e) => {
        e.preventDefault();
        save();
      }}
      onFocusOut={save}
    >
      <Field
        label={t(`limits.label.${name}`)}
        value={text}
        spellcheck={false}
        onChange={setText}
        {...underField(name, now)}
      />
    </form>
  );
}
