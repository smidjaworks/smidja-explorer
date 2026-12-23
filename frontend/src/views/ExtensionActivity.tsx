// An extension's Activity, its latest calls from logs\extensions.jsonl
// (board 191), and Check, the conformance check of Test (board 194): what
// it was asked and how it answered.

import { useEffect, useRef } from "preact/hooks";
import type { JSX } from "preact";
import type { ExtensionCall, ExtensionCheck as Check } from "../api";
import * as x from "../extensions";
import { formatNumber, formatTime, t } from "../i18n";
import { Button, Heading, Status, Table } from "../ui";
import type { TableColumn, TableRow } from "../ui";
import type { ExtensionPartProps } from "./ExtensionParts";
import { callResult, checkText } from "./extensionText";
import { RefusedBanner } from "./RefusedBanner";

type CallColumn = "time" | "hook" | "files" | "result" | "ms";

const callColumns = (): readonly TableColumn<CallColumn>[] => [
  { key: "time", label: t("ext.calls.time"), width: "var(--column-count)", mono: true },
  { key: "hook", label: t("ext.calls.hook"), width: "minmax(0, 1fr)", mono: true },
  { key: "files", label: t("ext.calls.files"), width: "8ch", align: "end", mono: true },
  { key: "result", label: t("ext.calls.result"), width: "minmax(0, 1.6fr)" },
  { key: "ms", label: t("ext.calls.ms"), width: "8ch", align: "end", mono: true },
];

/** A call: when, the hook point, how many files, how it went, how long; a failure with the danger bar. */
const drawCall = (c: ExtensionCall): TableRow => ({
  key: `${c.atMs}-${c.call}`,
  ...(c.result !== "ok" ? { tone: "danger" as const } : {}),
  cells: [
    formatTime(c.atMs),
    c.hook,
    { text: formatNumber(c.files), mono: true, align: "end" },
    callResult(c),
    { text: formatNumber(c.ms), mono: true, align: "end" },
  ],
});

/** Activity: the latest 20 calls, newest first; scrolled into view when the page was opened at it (Open log). */
export function ExtensionActivity({ e }: ExtensionPartProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const at = x.scrollTo.value;
  useEffect(() => {
    if (at !== "activity") return;
    box.current?.scrollIntoView?.({ block: "start" });
    x.scrollTo.value = null;
  }, [at]);
  return (
    <div class="settings__part settings__part--ruled" ref={box}>
      <Heading level={2} title={t("ext.activity")}>
        {t("ext.activity.lead")}
      </Heading>
      <RefusedBanner title={t("ext.calls.failed")} error={x.callsFailed.value} onDismiss={() => void x.readCalls()} />
      <Table
        aria-label={t("ext.calls.label", { name: x.nameOf(e) })}
        columns={callColumns()}
        rows={x.calls.value.slice(0, 20)}
        draw={drawCall}
        empty={{ title: t("ext.calls.none"), body: t("ext.calls.noneBody", { name: x.nameOf(e) }) }}
      />
    </div>
  );
}

type CheckColumn = "check" | "result" | "message";

const checkColumns = (): readonly TableColumn<CheckColumn>[] => [
  { key: "check", label: t("ext.check.col.check"), width: "minmax(0, 0.9fr)" },
  { key: "result", label: t("ext.check.col.result"), width: "12ch" },
  { key: "message", label: t("ext.check.col.message"), width: "minmax(0, 2.4fr)" },
];

/** A check: its name, Passed, Failed or Skipped in its tone, what it says. */
function drawCheck(c: Check): TableRow {
  const said = checkText(c);
  const tone = c.status === "pass" ? "ok" : c.status === "fail" ? "danger" : "idle";
  return {
    key: `${c.check}-${c.hook}`,
    ...(tone === "danger" ? { tone } : {}),
    cells: [said.name, { text: <Status tone={tone}>{said.result}</Status> }, said.message],
  };
}

export interface CheckStatusProps {
  checks: readonly Check[];
}

/** The result of the last Test as one Status: passed, or not, with how many passed. */
function CheckStatus({ checks }: CheckStatusProps): JSX.Element {
  const failed = checks.filter((c) => c.status === "fail").length;
  const passed = checks.filter((c) => c.status === "pass").length;
  const detail = t("ext.check.passedOf", { passed, count: checks.length });
  return (
    <Status tone={failed > 0 ? "danger" : "ok"} detail={detail}>
      {t(failed > 0 ? "ext.check.notPassed" : "ext.check.passed")}
    </Status>
  );
}

/** Check: Test calls it as the app would, against made-up files only, and shows each check; not for one its source revoked, whose tool is not started. */
export function ExtensionCheck({ e }: ExtensionPartProps): JSX.Element {
  const checks = x.checks.value;
  const revoked = e.off === "revoked";
  return (
    <div class="settings__part settings__part--ruled">
      <Heading
        level={2}
        title={t("ext.check")}
        end={
          <Button
            size="sm"
            icon="check"
            busy={x.testing.value.has(e.id)}
            {...(revoked ? { disabled: true, reason: t("ext.trust.revoked.line") } : {})}
            onClick={() => void x.test(e.id)}
          >
            {t(checks === null ? "ext.check.run" : "ext.check.again")}
          </Button>
        }
      >
        {t("ext.check.lead")}
      </Heading>
      {checks !== null ? <CheckStatus checks={checks} /> : null}
      {checks !== null ? (
        <Table aria-label={t("ext.check")} columns={checkColumns()} rows={checks} draw={drawCheck} wrap />
      ) : null}
    </div>
  );
}
