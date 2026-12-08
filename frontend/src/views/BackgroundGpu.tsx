// Settings › Background work, the graphics card's part (board 7, ADR 0047
// §12): pause while other programs use the card, with its reading live; the
// program list with "Add a program"; when the models work, with the set
// hours; "Run now" or, while it runs, the time left and Stop. The only
// markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import * as api from "../api";
import * as bg from "../bgrules";
import { formatNumber, formatPercent, t } from "../i18n";
import * as jobs from "../jobs";
import { runNowMinutes, words as limitWords } from "../limits";
import {
  Button,
  Card,
  Checkbox,
  Chip,
  EmptyState,
  Field,
  MenuButton,
  Progress,
  SegmentedControl,
  type MenuEntry,
  Heading,
} from "../ui";
import { hourText, leftText } from "./workText";

/** The part of the section about the graphics card. */
export function GpuPart(): JSX.Element {
  useEffect(() => bg.watch(), []);
  const rules = bg.rules();
  return (
    <>
      <Heading level={3} flush title={t("bg.gpu.title")} />
      <p class="hint">{t("bg.gpu.hint")}</p>
      <Checkbox label={t("bg.gpu.pause")} checked={rules.gpu} onChange={(on) => void bg.setRules({ gpu: on })} />
      <Reading />
      <Programs programs={rules.programs} />
      <Mode rules={rules} />
      <RunNow />
      <p class="hint">{t("bg.gpu.note", limitWords())}</p>
    </>
  );
}

/** The card's reading: others' use and the memory, with where it comes from; or that it cannot be read. */
function Reading(): JSX.Element {
  const r = bg.reading.value;
  if (r && !r.readable) {
    return (
      <Card>
        <span class="hint">{t("bg.gpu.unreadable")}</span>
      </Card>
    );
  }
  const mem = r ? bg.memory(r) : null;
  const others = r && r.othersPct >= 0 ? r.othersPct : 0;
  const enc = r && r.othersEncPct >= 0 ? r.othersEncPct : 0;
  return (
    <Card>
      <Progress
        value={others}
        label={t("bg.gpu.others", { percent: formatPercent(others / 100), encoder: formatPercent(enc / 100) })}
      />
      {mem ? (
        <Progress
          value={mem.used}
          max={mem.total}
          label={t("bg.gpu.memory", {
            used: formatNumber(mem.used),
            total: formatNumber(mem.total),
            free: formatNumber(mem.free),
          })}
        />
      ) : null}
      <span class="hint">{t(`bg.gpu.source.${sourceOf(r)}`, limitWords())}</span>
    </Card>
  );
}

/** Where the reading comes from, as the catalogue names it. */
function sourceOf(r: api.GPUReading | null): "nvml" | "counters" | "whole" {
  if (r?.source === "counters" || r?.source === "whole") return r.source;
  return "nvml";
}

export interface ProgramsProps {
  programs: readonly string[];
}

/** The programs that hold the models while they run: the list, and "Add a program". */
function Programs({ programs }: ProgramsProps): JSX.Element {
  const [typing, setTyping] = useState(false);
  return (
    <div class="bg-programs">
      <div class="settings__row settings__row--plain">
        <span class="settings__label">
          {t("bg.programs.title")} <span class="hint">{t("bg.programs.hint")}</span>
        </span>
        <span class="bg-programs__add">
          {typing ? <TypeProgram onDone={() => setTyping(false)} /> : null}
          <AddProgram onType={() => setTyping(true)} />
        </span>
      </div>
      {programs.length === 0 ? (
        <EmptyState plain title={t("bg.programs.none")}>
          {t("bg.programs.noneBody")}
        </EmptyState>
      ) : (
        <div class="tag-list">
          {programs.map((p) => (
            <Chip key={p} onRemove={() => void bg.removeProgram(p)} removeLabel={t("bg.programs.remove", { name: p })}>
              {p}
            </Chip>
          ))}
        </div>
      )}
    </div>
  );
}

export interface AddProgramProps {
  /** "Type a program name" was chosen. */
  onType: () => void;
}

/** "Add a program": a MenuButton with the programs running now, read when it opens, and "Type a program name". */
function AddProgram({ onType }: AddProgramProps): JSX.Element {
  const items: MenuEntry<string>[] = [
    ...(bg.running.value ?? []).map((p): MenuEntry<string> => ({ value: `run:${p}`, label: p })),
    "-",
    { value: "type", label: t("bg.programs.type") },
  ];
  return (
    <MenuButton
      label={t("bg.programs.add")}
      icon="plus"
      size="sm"
      align="end"
      menuLabel={t("bg.programs.running")}
      items={items}
      onOpenChange={(open) => (open ? void bg.loadRunning() : undefined)}
      onSelect={(v) => (v === "type" ? onType() : void bg.addProgram(v.slice("run:".length)))}
    />
  );
}

export interface TypeProgramProps {
  /** The name was added, or Escape gave up. */
  onDone: () => void;
}

/** A program's name typed, and Add; Escape gives up. */
function TypeProgram({ onDone }: TypeProgramProps): JSX.Element {
  const [name, setName] = useState("");
  const submit = (event: Event): void => {
    event.preventDefault();
    void bg.addProgram(name);
    onDone();
  };
  const escape = (event: KeyboardEvent): void => {
    if (event.key !== "Escape") return;
    event.preventDefault();
    event.stopPropagation();
    onDone();
  };
  return (
    <form class="bg-programs__type" onSubmit={submit} onKeyDown={escape}>
      <Field label={t("bg.programs.name")} value={name} spellcheck={false} onChange={setName} />
      <Button size="sm" variant="primary" type="submit" disabled={name.trim() === ""}>
        {t("bg.programs.addIt")}
      </Button>
    </form>
  );
}

export interface ModeProps {
  rules: bg.Rules;
}

/** When the models work: automatic, at set hours with the hours, or only when the owner says. */
function Mode({ rules }: ModeProps): JSX.Element {
  return (
    <>
      <div class="settings__row settings__row--plain">
        <span class="settings__label">
          {t("bg.mode.title")} <span class="hint">{t(`bg.mode.hint.${rules.mode}`)}</span>
        </span>
        <SegmentedControl
          aria-label={t("bg.mode.title")}
          options={api.BACKGROUND_MODES.map((value) => ({ value, label: t(`bg.mode.${value}`) }))}
          value={rules.mode}
          onChange={(mode) => void bg.setRules({ mode })}
        />
      </div>
      {rules.mode === "scheduled" ? <Hours from={rules.from} to={rules.to} /> : null}
    </>
  );
}

export interface HoursProps {
  from: number;
  to: number;
}

/** The set hours, From and To, each stored when it reads as an hour. */
function Hours({ from, to }: HoursProps): JSX.Element {
  return (
    <div class="bg-hours">
      <HourField
        key={`from${from}`}
        label={t("bg.hours.from")}
        hour={from}
        onHour={(h) => void bg.setRules({ from: h })}
      />
      <HourField key={`to${to}`} label={t("bg.hours.to")} hour={to} onHour={(h) => void bg.setRules({ to: h })} />
      <span class="hint">{t("bg.hours.hint")}</span>
    </div>
  );
}

export interface HourFieldProps {
  label: string;
  hour: number;
  onHour: (hour: number) => void;
}

/** An hour typed: stored on Enter or on leaving the field; one that does not read says why under it. */
function HourField({ label, hour, onHour }: HourFieldProps): JSX.Element {
  const [text, setText] = useState(hourText(hour));
  const [problem, setProblem] = useState<"format" | "whole" | null>(null);
  const save = (): void => {
    const got = bg.parseHour(text);
    if ("problem" in got) {
      setProblem(got.problem);
      return;
    }
    setProblem(null);
    if (got.hour !== hour) onHour(got.hour);
  };
  return (
    <form
      class="bg-hours__field"
      onSubmit={(e) => {
        e.preventDefault();
        save();
      }}
      onFocusOut={save}
    >
      <Field
        label={label}
        value={text}
        spellcheck={false}
        onChange={setText}
        {...(problem ? { error: t(`bg.hours.problem.${problem}`) } : {})}
      />
    </form>
  );
}

/** "Run now", or while it runs, the time left and Stop. */
function RunNow(): JSX.Element {
  const bgState = jobs.background.value;
  if (jobs.runningNow() && bgState) {
    return (
      <div class="settings__row settings__row--plain">
        <span class="settings__label hint">
          {t("bg.runNow.running", { left: leftText(jobs.minutesLeft(bgState.untilMs)) })}
        </span>
        <Button size="sm" onClick={() => void jobs.stopRunNow()}>
          {t("work.stop")}
        </Button>
      </div>
    );
  }
  return (
    <div class="settings__row settings__row--plain">
      <span class="settings__label">
        {t("work.runNow")} <span class="hint">{t("bg.runNow.hint", { limit: leftText(runNowMinutes()) })}</span>
      </span>
      <Button size="sm" onClick={() => void jobs.runNow()}>
        {t("work.runNow")}
      </Button>
    </div>
  );
}
