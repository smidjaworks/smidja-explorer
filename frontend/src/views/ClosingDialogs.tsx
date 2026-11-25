// The questions of board 33: the first close of the window, and quitting
// while a copy or move runs. Go asks for them (closing.ts); the only markup
// written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import * as closing from "../closing";
import { t } from "../i18n";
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

/** Quitting while a copy or move runs: keep running (where the keyboard lands), or quit, which stops it at a whole file. */
export function QuitDialog(): JSX.Element | null {
  const asked = closing.asking.value === "quit";
  const now = transfers.current.value;
  // The copy ended while the question was on its way: nothing is left to ask.
  useEffect(() => {
    if (asked && !now) void closing.quitNow();
  }, [asked, now]);
  if (!asked || !now) return null;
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
