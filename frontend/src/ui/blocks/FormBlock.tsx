// The form block (components §8): its fields top to bottom, their values kept
// by the view across patches (forms.ts), each checked before its submit
// leaves (formvalues.ts), the error lines under the fields, the focus moved
// to the first field in error; the submit and the cancel at its foot.

import type { JSX, RefObject } from "preact";
import { useEffect, useRef } from "preact/hooks";
import { takeFocus } from "../focus";
import type { BlockEnv, BlockProps } from "./env";
import { FormFieldView } from "./FormFields";
import { errorWords } from "./formwords";
import type { FieldValue, GivenValue } from "./formvalues";
import { ActionButton, usePresser } from "./parts/ActionButton";
import type { FormBlock, FormField } from "./types";

/** Moves the focus to this form's field the view asks for: the first control inside it. */
function useFieldFocus(form: FormBlock, env: BlockEnv): RefObject<HTMLDivElement | null> {
  const root = useRef<HTMLDivElement>(null);
  const ask = env.forms.focus;
  // The ask alone moves the focus; focused is read from the last render.
  const focused = useRef(env.forms.focused);
  focused.current = env.forms.focused;
  useEffect(() => {
    if (!ask || !ask.key.startsWith(`${form.id}.`)) return;
    const name = ask.key.slice(form.id.length + 1);
    const box = [...(root.current?.querySelectorAll<HTMLElement>("[data-field]") ?? [])].find(
      (el) => el.dataset["field"] === name,
    );
    takeFocus(box?.querySelector<HTMLElement>("input, textarea, button, [tabindex='0']"));
    focused.current();
  }, [ask, form.id]);
  return root;
}

export interface FormFootProps {
  form: FormBlock;
  env: BlockEnv;
}

/** The submit, its values checked first, and the cancel beside it. */
function FormFoot({ form, env }: FormFootProps): JSX.Element | null {
  const { submit, cancel } = form;
  if (!submit && !cancel) return null;
  return (
    <div class="xb-row">
      {submit ? <ActionButton item={submit} env={env} values={() => env.forms.submit(form)} /> : null}
      {cancel ? <ActionButton item={cancel} env={env} /> : null}
    </div>
  );
}

/** A form: its fields, the error lines under them, Enter and a sending switch pressing its submit. */
export function FormBlockView({ block, env }: BlockProps<FormBlock>): JSX.Element {
  const root = useFieldFocus(block, env);
  const { pressItem, dialog } = usePresser(env);
  const send = (also?: { name: string; value: FieldValue }): void => {
    if (!block.submit) return;
    const values = env.forms.submit(block, also);
    if (values !== null) pressItem(block.submit, values);
  };
  const draw = (field: FormField): JSX.Element => {
    const error = env.forms.error(block.id, field.name);
    const change = (value: GivenValue): void => env.forms.change(block.id, field.name, value);
    return (
      <div key={field.name} data-field={field.name}>
        <FormFieldView
          form={block.id}
          field={field}
          value={env.forms.value(block, field)}
          onChange={change}
          error={error ? errorWords(error) : undefined}
          onEnter={() => send()}
          onSend={(value) => {
            change(value);
            send({ name: field.name, value });
          }}
          env={env}
        />
      </div>
    );
  };
  return (
    <div class="xb-form" ref={root}>
      {block.fields.map(draw)}
      <FormFoot form={block} env={env} />
      {dialog}
    </div>
  );
}
