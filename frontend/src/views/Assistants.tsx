// Settings › Assistants (MCP), board 105: what assistants may do, who is
// connected, each tool's switch, how to connect a program, what assistants
// see, and the latest calls; the banner of a program refused while off
// (board 106). Go checks every call; the only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { AssistantAccess, AssistantCall, AssistantConnect, AssistantState, AssistantTool } from "../api";
import * as as from "../assistants";
import { formatNumber, formatTime, t, textFor } from "../i18n";
import {
  Banner,
  Button,
  Checkbox,
  Disclosure,
  Heading,
  PropertyList,
  SegmentedControl,
  SettingRow,
  Snippet,
  Status,
  Table,
} from "../ui";
import type { TableColumn, TableRow } from "../ui";
import { attemptText, isRefused, resultText, statusOf, toolText } from "./assistantText";
import { RefusedBanner } from "./RefusedBanner";
import { SectionGuide } from "./LearnMore";
import { TabFailed } from "./ToolTab";

/** The section: read when it opens, followed while it is open. */
export function AssistantsSection(): JSX.Element {
  useEffect(() => {
    void as.load();
    return as.listen();
  }, []);
  const s = as.state.value;
  const failed = as.failed.value;
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.assistants")}>
        {t("assistants.lead")}
      </Heading>
      <SectionGuide section="assistants" />
      <RefusedBanner title={t("assistants.refusedChange")} error={as.refused.value} onDismiss={as.dismiss} />
      {failed ? <TabFailed title={t("assistants.failed")} error={failed} onRetry={() => void as.load()} /> : null}
      {s !== null ? <AssistantParts s={s} /> : null}
    </section>
  );
}

export interface AssistantPartsProps {
  s: AssistantState;
}

/** The parts of the section, once the state is read. */
function AssistantParts({ s }: AssistantPartsProps): JSX.Element {
  const connect = as.connect.value;
  return (
    <>
      <Attempt s={s} />
      <Access s={s} />
      <Tools s={s} />
      {connect !== null ? <Connect c={connect} /> : null}
      <Sees />
      <Calls calls={as.calls.value} />
    </>
  );
}

/** The banner of the last program refused while off, with Turn on read only. */
function Attempt({ s }: AssistantPartsProps): JSX.Element | null {
  const text = attemptText(s);
  if (text === null) return null;
  return (
    <Banner tone="info" action={t("assistants.attempt.turnOn")} onAction={() => void as.setAccess("read")}>
      {text}
    </Banner>
  );
}

/** The access, each level in words under it, and who is connected. */
function Access({ s }: AssistantPartsProps): JSX.Element {
  const status = statusOf(s);
  const levels: readonly AssistantAccess[] = ["off", "read", "tag"];
  return (
    <div class="settings__part">
      <SettingRow
        title={t("assistants.access")}
        control={
          <SegmentedControl
            aria-label={t("assistants.access.label")}
            options={levels.map((value) => ({ value, label: t(`assistants.access.${value}`) }))}
            value={s.access}
            onChange={(next) => void as.setAccess(next)}
          />
        }
      />
      <PropertyList
        items={levels.map((l) => ({ label: t(`assistants.access.${l}`), value: t(`assistants.level.${l}`) }))}
      />
      <Status tone={status.tone} {...(status.detail !== undefined ? { detail: status.detail } : {})}>
        {status.text}
      </Status>
    </div>
  );
}

/** Each tool's box under the Tools disclosure, the reads then the tag tools; what is never offered under them. */
function Tools({ s }: AssistantPartsProps): JSX.Element {
  const summary = t("assistants.tools.summary", { on: as.toolsOn(s), count: s.tools.length });
  return (
    <div class="settings__part settings__part--ruled">
      <Disclosure title={t("assistants.tools")} summary={summary} defaultOpen={s.off.length > 0}>
        <div class="assistants__tools">
          <Heading level={3} flush title={t("assistants.tools.read")} />
          {s.tools
            .filter((x) => !x.write)
            .map((tool) => (
              <ToolBox key={tool.name} s={s} tool={tool} />
            ))}
          <Heading level={3} flush title={t("assistants.tools.tag")} />
          {s.tools
            .filter((x) => x.write)
            .map((tool) => (
              <ToolBox key={tool.name} s={s} tool={tool} />
            ))}
          <span class="hint">{t("assistants.never")}</span>
        </div>
      </Disclosure>
    </div>
  );
}

export interface ToolBoxProps {
  s: AssistantState;
  tool: AssistantTool;
}

/** One tool's box, its own name in mono beside its words; a tag tool disabled while Read only. */
function ToolBox({ s, tool }: ToolBoxProps): JSX.Element {
  return (
    <div class="assistants__tool">
      <Checkbox
        label={textFor(`assistants.tool.${tool.name}`) ?? tool.name}
        checked={as.toolOn(s, tool)}
        disabled={tool.write && s.access !== "tag"}
        onChange={(on) => void as.setTool(tool.name, on)}
      />
      <span class="assistants__name">{tool.name}</span>
    </div>
  );
}

export interface ConnectProps {
  c: AssistantConnect;
}

/** The snippets for Claude Desktop and Claude Code, and the program and argument for any other. */
function Connect({ c }: ConnectProps): JSX.Element {
  const desktop = as.desktopSnippet(c);
  const code = as.codeSnippet(c);
  const copy = { copyLabel: t("assistants.copy"), copiedLabel: t("assistants.copied") };
  return (
    <div class="settings__part settings__part--ruled">
      <Heading level={2} title={t("assistants.connect")}>
        {t("assistants.connect.lead")}
      </Heading>
      {c.found ? null : <p class="hint">{t("assistants.connect.missing")}</p>}
      <Snippet label={t("assistants.snippet.desktop")} {...copy} onCopy={() => void as.copy(desktop)}>
        {desktop}
      </Snippet>
      <Snippet label={t("assistants.snippet.code")} {...copy} onCopy={() => void as.copy(code)}>
        {code}
      </Snippet>
      <PropertyList
        items={[
          { label: t("assistants.other"), value: t("assistants.other.value") },
          { label: t("assistants.program"), value: c.program, mono: true },
          { label: t("assistants.argument"), value: c.arg, mono: true },
        ]}
      />
      <p class="hint">{t("assistants.commandLine")}</p>
    </div>
  );
}

/** The four limits in words, with Open Privacy. */
function Sees(): JSX.Element {
  const kept = as.rules.value?.files ?? 0;
  const never = kept > 0 ? t("assistants.sees.never.some", { count: kept }) : t("assistants.sees.never.none");
  return (
    <div class="settings__part settings__part--ruled">
      <Heading level={2} title={t("assistants.sees")} />
      <PropertyList
        items={[
          { label: t("assistants.sees.files"), value: t("assistants.sees.files.value") },
          { label: t("assistants.sees.never"), value: never },
          { label: t("assistants.sees.pictures"), value: t("assistants.sees.pictures.value") },
          { label: t("assistants.sees.paths"), value: t("assistants.sees.paths.value") },
        ]}
      />
      <div>
        <Button variant="plain" size="sm" onClick={as.openPrivacy}>
          {t("assistants.openPrivacy")}
        </Button>
      </div>
    </div>
  );
}

type CallColumn = "time" | "program" | "tool" | "files" | "result";

/** The latest calls' columns. */
const callColumns = (): readonly TableColumn<CallColumn>[] => [
  { key: "time", label: t("assistants.calls.col.time"), width: "var(--column-short)", mono: true },
  { key: "program", label: t("assistants.calls.col.program"), width: "minmax(0, 1fr)" },
  { key: "tool", label: t("assistants.calls.col.tool"), width: "minmax(0, 1fr)", mono: true },
  { key: "files", label: t("assistants.calls.col.files"), width: "8ch", align: "end", mono: true },
  { key: "result", label: t("assistants.calls.col.result"), width: "minmax(0, 1.2fr)" },
];

/** One call as a row; a refused one with a warn bar. */
const callRow = (call: AssistantCall, i: number): TableRow => ({
  key: `${call.atMs}-${i}`,
  cells: [formatTime(call.atMs), call.client, toolText(call), formatNumber(call.files), resultText(call)],
  ...(isRefused(call) ? { tone: "warn" as const } : {}),
});

export interface CallsProps {
  calls: readonly AssistantCall[];
}

/** The last 20 calls, newest first, with Show in Explorer. */
function Calls({ calls }: CallsProps): JSX.Element {
  const rows = calls.map((call, i) => ({ call, i }));
  return (
    <div class="settings__part settings__part--ruled">
      <Heading
        level={2}
        title={t("assistants.calls")}
        action={t("assistants.calls.reveal")}
        onAction={() => void as.revealCalls()}
      >
        {t("assistants.calls.lead")}
      </Heading>
      <Table
        aria-label={t("assistants.calls")}
        columns={callColumns()}
        rows={rows}
        draw={({ call, i }) => callRow(call, i)}
        sticky
        empty={{ title: t("assistants.calls.none"), body: t("assistants.calls.none.hint") }}
      />
    </div>
  );
}
