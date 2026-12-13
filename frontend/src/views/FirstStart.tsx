// The first start's card (board 177), in place of the Not in the library
// banner while there is no library folder: what a library folder is, the
// open folder made one, another folder added, and where the data folder is
// with Change…, before anything is put in it; Read Getting started opens
// the guide beside it (board 138, D7). The only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as data from "../datafolder";
import * as start from "../firststart";
import { GUIDE_FIRST } from "../guidelinks";
import { t } from "../i18n";
import * as library from "../library";
import * as s from "../state";
import { openGuide } from "../tabs";
import { Button, Card } from "../ui";
import { ConfirmMove } from "./DataFolder";

/** The open folder made a library folder: named when it is the start folder; nothing when it may not be one. */
function MakeButton(): JSX.Element | null {
  if (!s.location.value?.mayAdd) return null;
  const name = start.startName();
  return (
    <Button variant="primary" onClick={() => void library.addOpenFolder()}>
      {name ? t("firstStart.make", { name }) : t("firstStart.makeThis")}
    </Button>
  );
}

/** Where the data folder is, with Change… and the question before it moves. */
function DataPlace(): JSX.Element | null {
  useEffect(() => void data.load(), []);
  const info = data.info.value;
  const target = data.target.value;
  if (!info) return null;
  return (
    <div class="first-start__data">
      <span class="first-start__where">
        {t("firstStart.data", { path: info.path })}
        <Button size="xs" variant="plain" onClick={() => void data.choose(t("settings.data.movePick"))}>
          {t("firstStart.change")}
        </Button>
      </span>
      <span class="hint">{t("firstStart.dataHint")}</span>
      {target ? <ConfirmMove target={target} /> : null}
    </div>
  );
}

/** The card, while it is the first start and there is no library folder; nothing otherwise. */
export function FirstStartCard(): JSX.Element | null {
  if (!start.shown()) return null;
  return (
    <Card level={2} title={t("firstStart.title")}>
      <div class="first-start">
        <p>{t("firstStart.body")}</p>
        <div class="first-start__actions">
          <MakeButton />
          <Button onClick={() => void library.add(t("settings.library.pick"))}>{t("firstStart.addOther")}</Button>
          <Button variant="plain" icon="help" onClick={() => openGuide({ id: GUIDE_FIRST })}>
            {t("firstStart.guide")}
          </Button>
        </div>
        <DataPlace />
      </div>
    </Card>
  );
}
