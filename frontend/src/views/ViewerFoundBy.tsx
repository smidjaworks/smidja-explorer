// The Found by chip of the viewer's Source part (board 196, 7 and 13):
// for each extension whose answer claims a source of the file, a
// SourceChip, Found by <extension> with its version and capped score,
// then Ask again (while it is installed) and Forget what was found,
// which asks first. The only markup written here is layout.

import type { JSX } from "preact";
import type { FileSource, FoundBy } from "../api";
import * as found from "../foundby";
import { t } from "../i18n";
import { Button, Dialog, SourceChip } from "../ui";

export interface FoundByPartProps {
  /** The file shown. */
  file: number;
  data: FileSource;
}

export interface ForgetDialogProps {
  file: number;
}

export interface FoundByLineProps {
  file: number;
  by: FoundBy;
}

/** One extension's chip and its buttons. */
function FoundByLine({ file, by }: FoundByLineProps): JSX.Element {
  const chip = found.chipOf(by);
  const pressed = found.pressOf(by.extension, file);
  return (
    <>
      <span class="sources" role="group" aria-label={chip.label}>
        <SourceChip source="other" label={chip.label} detail={chip.detail} score={chip.score} title={chip.title} />
      </span>
      <div class="viewer__actions">
        {found.canAsk(by.extension) ? (
          <Button
            size="sm"
            busy={pressed === "ask"}
            disabled={pressed === "forget"}
            onClick={() => void found.askAgain(by.extension, file)}
          >
            {t("viewer.source.askAgain")}
          </Button>
        ) : null}
        <Button
          size="sm"
          variant="plain"
          busy={pressed === "forget"}
          disabled={pressed === "ask"}
          onClick={() => found.startForget(by.extension, file)}
        >
          {t("viewer.source.forget")}
        </Button>
      </div>
    </>
  );
}

/** Forget's question (board 196, 13), for the file shown. */
function ForgetDialog({ file }: ForgetDialogProps): JSX.Element | null {
  const f = found.forgetting.value;
  if (f === null || f.file !== file) return null;
  return (
    <Dialog
      title={t("viewer.source.forget.title", { name: f.name })}
      confirm={t("viewer.source.forget.confirm")}
      cancel={t("ext.cancel")}
      onConfirm={() => void found.confirmForget()}
      onCancel={found.cancelForget}
    >
      <p>{t("viewer.source.forget.lead")}</p>
    </Dialog>
  );
}

/** What the extensions found for the file, or nothing when none did. */
export function FoundByPart({ file, data }: FoundByPartProps): JSX.Element | null {
  if (data.foundBy.length === 0 && found.forgetting.value?.file !== file) return null;
  return (
    <>
      {data.foundBy.map((by) => (
        <FoundByLine key={by.extension} file={file} by={by} />
      ))}
      <ForgetDialog file={file} />
    </>
  );
}
