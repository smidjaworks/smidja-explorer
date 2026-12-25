// The day of the File log tab (board 62): the arrows that step a day, or
// a whole range, the Day menu with the last four days, the last 7 or 30
// days, all the log keeps and "Choose days…", and the popover that
// chooses them. A day is midnight to midnight on this computer.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import { addDays } from "../days";
import * as fl from "../filelog";
import * as fv from "../filelogview";
import { formatLongDay, formatSize, readDay, t } from "../i18n";
import { Button, COLUMN_MD, Field, MenuButton, Popover, type MenuEntry } from "../ui";
import { dayName, daysText } from "./fileLogText";

/** A choice of the Day menu: one of the last four days by how far back, a range, or the popover. */
type DayChoice = "d0" | "d1" | "d2" | "d3" | "last7" | "last30" | "all" | "choose";

const BACK: readonly DayChoice[] = ["d0", "d1", "d2", "d3"];

/** The items of the Day menu, as board 62 draws them. */
function dayItems(now: number): MenuEntry<DayChoice>[] {
  return [
    ...BACK.map((v, i) => ({ value: v, label: dayName(addDays(now, -i), now) })),
    "-",
    { value: "last7", label: t("filelog.day.last7") },
    { value: "last30", label: t("filelog.day.last30") },
    { value: "all", label: t("filelog.day.all") },
    "-",
    { value: "choose", label: t("filelog.day.choose") },
  ];
}

/** The days a choice of the menu shows; null for the popover. */
function daysFor(choice: DayChoice, now: number): fv.Days | null {
  if (choice === "choose") return null;
  if (choice === "last7" || choice === "last30" || choice === "all") return fv.presetDays(choice, now);
  return fv.dayOf(addDays(now, -BACK.indexOf(choice)));
}

/** The arrows, the Day menu, and the popover while it is open. */
export function FileLogDays(): JSX.Element {
  const [choosing, setChoosing] = useState<boolean>(false);
  const now = Date.now();
  const d = fv.days.value;
  const one = d.preset === "day";
  const pick = (choice: DayChoice): void => {
    const next = daysFor(choice, now);
    if (next) void fv.showDays(next);
    else setChoosing(true);
  };
  return (
    <div class="filelog__days">
      <Button
        icon="arrow-left"
        iconOnly
        aria-label={t(one ? "filelog.dayBefore" : "filelog.daysBefore")}
        title={t(one ? "filelog.dayBefore" : "filelog.daysBefore")}
        disabled={d.preset === "all"}
        onClick={() => void fv.showDays(fv.stepDays(d, -1, Date.now()))}
      />
      <MenuButton label={t("filelog.day")} value={daysText(d, now)} items={dayItems(now)} onSelect={pick} />
      <Button
        icon="arrow-right"
        iconOnly
        aria-label={t(one ? "filelog.dayAfter" : "filelog.daysAfter")}
        title={t(one ? "filelog.dayAfter" : "filelog.daysAfter")}
        disabled={!fv.canStepAfter(d, now)}
        onClick={() => void fv.showDays(fv.stepDays(d, 1, Date.now()))}
      />
      {choosing ? <ChooseDays days={d} onClose={() => setChoosing(false)} /> : null}
    </div>
  );
}

export interface ChooseDaysProps {
  /** The days shown, which the fields start from. */
  days: fv.Days;
  onClose: () => void;
}

/** The popover that chooses a range of days: From and To, written as days. */
function ChooseDays({ days, onClose }: ChooseDaysProps): JSX.Element {
  const now = Date.now();
  const [from, setFrom] = useState<string>(formatLongDay(days.preset === "all" ? now : days.first));
  const [to, setTo] = useState<string>(formatLongDay(days.preset === "all" ? now : days.last));
  const [tried, setTried] = useState<boolean>(false);
  useEffect(() => void fl.load(), []); // how much the log keeps, for the hint
  const a = readDay(from);
  const b = readDay(to);
  const bad = t("filelog.choose.bad", { example: formatLongDay(now) });
  const show = (): void => {
    setTried(true);
    if (a === null || b === null) return;
    onClose();
    void fv.showDays(fv.chosenDays(a, b));
  };
  const most = fl.info.value?.maxBytes ?? 0;
  return (
    <div class="filelog__choose">
      <Popover
        title={t("filelog.choose.title")}
        closeLabel={t("filelog.choose.close")}
        width={COLUMN_MD}
        autoFocus
        onClose={onClose}
        footer={
          <>
            <Button size="sm" variant="plain" onClick={onClose}>
              {t("filelog.choose.cancel")}
            </Button>
            <Button size="sm" variant="primary" onClick={show}>
              {t("filelog.choose.show")}
            </Button>
          </>
        }
      >
        <Field
          label={t("filelog.choose.from")}
          value={from}
          spellcheck={false}
          {...(tried && a === null ? { error: bad } : {})}
          onChange={setFrom}
        />
        <Field
          label={t("filelog.choose.to")}
          value={to}
          spellcheck={false}
          {...(tried && b === null ? { error: bad } : {})}
          {...(most > 0 ? { hint: t("filelog.choose.hint", { size: formatSize(most) }) } : {})}
          onChange={setTo}
        />
      </Popover>
    </div>
  );
}
