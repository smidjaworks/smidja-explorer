// Over the files while the view is filtered by a batch (design board 36):
// its span, site, folder and count, and the field of its label. Saving an
// empty label takes it off.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type { Batch } from "../api";
import { t } from "../i18n";
import * as src from "../sources";
import { Button, Field, Heading } from "../ui";
import { takeFocusSelected } from "../ui/focus";
import { keepComposing } from "../ui/keys";

export interface LabelFormProps {
  batch: Batch;
}

/** The label of the batch and the button that stores it; Enter stores it too. */
function LabelForm({ batch }: LabelFormProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const asked = src.labelFocus.value;
  useEffect(() => {
    if (!src.takeLabelFocus()) return;
    const input = box.current?.querySelector("input");
    takeFocusSelected(input);
  }, [asked]);
  const onKeyDown = (e: KeyboardEvent): void => {
    if (keepComposing(e) || e.key !== "Enter") return;
    e.preventDefault();
    void src.saveLabel(batch);
  };
  const text = src.draftOf(batch);
  return (
    <div class="batch-head__label" ref={box} onKeyDown={onKeyDown}>
      <Field
        label={t("sources.batch.label")}
        placeholder={t("sources.batch.labelPlaceholder")}
        value={text}
        onChange={(next) => src.editLabel(batch, next)}
      />
      <Button disabled={text.trim() === batch.label} onClick={() => void src.saveLabel(batch)}>
        {t("sources.batch.saveLabel")}
      </Button>
    </div>
  );
}

/** The heading of the batch shown; nothing while the view is not filtered by one. */
export function BatchHeader(): JSX.Element | null {
  const batch = src.shown.value;
  if (!batch) return null;
  return (
    <section class="batch-head" aria-label={src.batchName(batch)}>
      <Heading
        title={src.batchSpan(batch)}
        meta={src.batchWhere(batch)}
        count={t("files.count", { count: batch.files })}
      />
      <LabelForm batch={batch} />
    </section>
  );
}
