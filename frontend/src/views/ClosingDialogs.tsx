// The questions of board 33: the first close of the window, and quitting
// while a copy or move, an export, an addition from one or a writing of
// metadata files runs. Go asks for them (closing.ts); the only markup
// written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { Exchange, Transfer } from "../api";
import * as closing from "../closing";
import * as ex from "../exchange";
import { formatPercent, t } from "../i18n";
import * as transfers from "../transfers";
import { Checkbox, Dialog } from "../ui";

/** The first close: keep running in the tray (the default, also Enter and Escape), or quit instead. */
export function CloseDialog(): JSX.Element | null {
  const [dontAsk, setDontAsk] = useState(false);
  if (closing.asking.value !== "close") return null;
  const keep = (): void => void closing.keepRunning(dontAsk);
  // The box is where the keyboard lands; Enter there keeps the app running.
  const onKey = (event: KeyboardEvent): void => {
    if (event.key !== "Enter") return;
    event.preventDefault();
    keep();
  };
  return (
    <Dialog
      title={t("closing.title")}
      cancel={t("closing.quit")}
      confirm={t("closing.keep")}
      onCancel={() => void closing.quitInstead(dontAsk)}
      onConfirm={keep}
      onClose={keep}
    >
      <div class="closing" onKeyDown={onKey}>
        <p>{t("closing.body")}</p>
        <Checkbox label={t("closing.dontAsk")} checked={dontAsk} onChange={setDontAsk} />
      </div>
    </Dialog>
  );
}

/** Quitting while a copy or move, an export, an addition from one or a writing of metadata files runs: keep running (where the keyboard lands), or quit. */
export function QuitDialog(): JSX.Element | null {
  const asked = closing.asking.value === "quit";
  const now = transfers.current.value;
  const x = ex.now.value;
  const exchanging = x && ex.running(x) ? x : null;
  // The work ended while the question was on its way: nothing is left to ask.
  useEffect(() => {
    if (asked && !now && !exchanging) void closing.quitNow();
  }, [asked, now, exchanging]);
  if (!asked) return null;
  if (now) return <CopyQuestion now={now} />;
  return exchanging ? <ExchangeQuestion job={exchanging} /> : null;
}

export interface CopyQuestionProps {
  now: Transfer;
}

/** Quitting while a copy or move runs: it stops at a whole file. */
function CopyQuestion({ now }: CopyQuestionProps): JSX.Element {
  const move = now.op === "move";
  return (
    <Dialog
      title={t(move ? "quitting.move.title" : "quitting.copy.title", { done: now.filesDone, count: now.files })}
      cancel={t("quitting.keep")}
      confirm={t("quitting.quit")}
      onCancel={closing.keepCopying}
      onConfirm={() => void closing.quitNow()}
    >
      <p>{t(move ? "quitting.move.body" : "quitting.copy.body")}</p>
    </Dialog>
  );
}

export interface ExchangeQuestionProps {
  job: Exchange;
}

/** Quitting while an export, an addition from one or a writing of metadata files runs: which, and how far it is. */
function ExchangeQuestion({ job }: ExchangeQuestionProps): JSX.Element {
  const kind = ex.jobOf(job.kind);
  return (
    <Dialog
      title={t(`quitting.${kind}.title`, { percent: formatPercent(ex.share(job)) })}
      cancel={t("quitting.keep")}
      confirm={t("quitting.quit")}
      onCancel={closing.keepCopying}
      onConfirm={() => void closing.quitNow()}
    >
      <p>{t(`quitting.${kind}.body`)}</p>
    </Dialog>
  );
}
