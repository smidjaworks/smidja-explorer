// The Model server block of Settings › Models (board 84), in Describing
// pictures beside the description model: Run by the app or Your own
// server; for the app's, llama-server's download while it is not ready,
// each model in a role on it with its live state and facts, Stop or Start
// and Open the log folder, Start again after it ended twice; for the
// owner's, its address on this computer, its API key, Check, and what the
// check found.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type * as api from "../api";
import { formatList, formatSize, formatTime, t, textFor } from "../i18n";
import { serverOf } from "../gpupack";
import { nameOf } from "../modelnames";
import * as models from "../models";
import * as server from "../modelserver";
import { Button, Field, Heading, PropertyList, SegmentedControl, Status, type SegmentOption, type Tone } from "../ui";
import { ModelRow } from "./ModelRow";

export interface ServedRowProps {
  model: api.ServedModelState;
}

/** How a model's server reads: its tone, word and the line beside it. */
export interface ServedLook {
  tone: Tone;
  word: string;
  detail: string;
}

/** A model's state on the app's server, in the Status's words. */
export function servedLook(m: api.ServedModelState): ServedLook {
  switch (m.state) {
    case "failed":
      return {
        tone: "danger",
        word: t("models.server.failed"),
        detail: textFor(`description.server.${m.reason}`) ?? "",
      };
    case "running":
      return {
        tone: "ok",
        word: t("models.server.running"),
        detail: t("models.server.since", { time: formatTime(m.sinceMs) }),
      };
    case "starting":
      return {
        tone: "idle",
        word: t("models.server.starting"),
        detail: t("models.server.loading", { name: nameOf(m.model) }),
      };
    default:
      return stoppedLook(m);
  }
}

/** A stopped server: why it last stopped, and that it starts with the work. */
function stoppedLook(m: api.ServedModelState): ServedLook {
  const word = m.stopped === "" ? t("models.server.stopped") : t(`models.server.stopped.${m.stopped}`);
  const detail =
    m.stoppedMs > 0
      ? t("models.server.stoppedAt", { time: formatTime(m.stoppedMs) })
      : t("models.server.detail.stopped");
  return { tone: m.stopped === "held" ? "warn" : "idle", word, detail };
}

/** Its memory on the card as the system reads it, else the catalogue's estimate. */
function memoryText(m: api.ServedModelState): string {
  if (m.state === "running" && m.memoryMb >= 0) return formatSize(m.memoryMb * 1024 * 1024);
  return t("models.server.memory.about", { size: formatSize(m.needMb * 1024 * 1024) });
}

/** The facts of a model's server: its model, where and as which process it runs, its memory, its restarts. */
function factsOf(m: api.ServedModelState): { label: string; value: string; mono?: boolean }[] {
  const up = m.state === "running" || m.state === "starting";
  return [
    { label: t("models.server.fact.model"), value: nameOf(m.model) },
    ...(up && m.address
      ? [{ label: t("models.server.fact.address"), value: t("models.server.address.local", { address: m.address }) }]
      : []),
    ...(up && m.pid > 0 ? [{ label: t("models.server.fact.process"), value: String(m.pid), mono: true }] : []),
    { label: t("models.server.fact.memory"), value: memoryText(m) },
    { label: t("models.server.fact.restarted"), value: t("models.server.restarts", { count: m.restarts }) },
  ];
}

/** A model the app's server runs: its state and facts; Start again after it ended twice. */
function ServedRow({ model: m }: ServedRowProps): JSX.Element {
  const look = servedLook(m);
  const again = {
    icon: "alert" as const,
    action: t("models.server.startAgain"),
    onAction: () => void server.startAgain(),
  };
  return (
    <>
      <Status tone={look.tone} detail={look.detail} {...(m.state === "failed" ? again : {})}>
        {look.word}
      </Status>
      <PropertyList items={factsOf(m)} />
    </>
  );
}

/** Stop while a server runs or starts, else Start; and Open the log folder, where its output is. */
function ServerButtons(): JSX.Element {
  const up = server.anyUp();
  return (
    <span class="models__server-buttons">
      <Button size="sm" onClick={() => void (up ? server.stop() : server.start())}>
        {up ? t("models.server.stop") : t("models.server.start")}
      </Button>
      <Button size="sm" variant="quiet" onClick={() => void server.openLog()}>
        {t("action.openLogFolder")}
      </Button>
    </span>
  );
}

/** llama-server's download while it is not ready: its row, as the GPU pack's (board 84). */
function ProgramRow(): JSX.Element | null {
  const llama = serverOf(models.list());
  if (!llama || llama.state === "ready") return null;
  return <ModelRow model={llama} role={null} ground="panel" />;
}

/** Run by the app: llama-server's download, each model on it, its buttons; or that llama-server comes with the first description model. */
function AppServer(): JSX.Element {
  const st = server.status.value;
  const served = st?.models ?? [];
  if (served.length === 0) {
    return (
      <>
        <ProgramRow />
        <Status tone="idle" detail={t("models.server.notInstalled.detail")}>
          {t("models.server.notInstalled")}
        </Status>
      </>
    );
  }
  return (
    <>
      <ProgramRow />
      {served.map((m) => (
        <ServedRow key={`${m.role}/${m.model}`} model={m} />
      ))}
      {st?.program ? <ServerButtons /> : null}
      <span class="hint">{t("models.server.app.note")}</span>
    </>
  );
}

/** What the last Check found: it does not answer, lists no model, or answers with its models. */
function CheckLine(): JSX.Element | null {
  const st = server.status.value;
  if (!st || st.kind !== "own") return null;
  if (st.reason === "no_answer")
    return (
      <Status tone="danger" icon="alert">
        {t("models.server.noAnswer", { address: st.address })}
      </Status>
    );
  if (st.reason === "no_model") return <Status tone="warn">{t("models.server.noModel")}</Status>;
  if (st.listed.length === 0) return <Status tone="idle">{t("models.server.unchecked")}</Status>;
  return (
    <>
      <Status tone="ok" detail={t("models.server.listedCount", { count: st.listed.length })}>
        {t("models.server.answers")}
      </Status>
      <PropertyList items={[{ label: t("models.server.fact.lists"), value: formatList(st.listed) }]} />
    </>
  );
}

/** The owner's server's API key: typed hidden, kept by Go, never shown again; Save keeps it, an empty field forgets it. */
function KeyField(): JSX.Element {
  const set = server.status.value?.keySet ?? false;
  return (
    <div class="models__server-address">
      <Field
        aria-label={t("models.server.key")}
        placeholder={set ? t("models.server.key.set") : t("models.server.key.none")}
        value={server.keyTyped.value}
        onChange={(text) => (server.keyTyped.value = text)}
        hint={t("models.server.key.hint")}
        secret
        spellcheck={false}
      />
      <Button size="sm" onClick={() => void server.saveKey()}>
        {t("models.server.key.save")}
      </Button>
    </div>
  );
}

/** Your own server: its address on this computer, its key, Check, and what the check found. */
export function OwnServer(): JSX.Element {
  return (
    <>
      <div class="models__server-address">
        <Field
          aria-label={t("models.server.address")}
          placeholder={t("models.server.address.example")}
          value={server.typed.value}
          onChange={(text) => (server.typed.value = text)}
          error={server.refused.value}
          hint={t("models.server.address.hint")}
          spellcheck={false}
        />
        <Button size="sm" onClick={() => void server.check()}>
          {t("models.server.check")}
        </Button>
      </div>
      <KeyField />
      <CheckLine />
      <span class="hint">{t("models.server.own.held")}</span>
    </>
  );
}

const KINDS: readonly api.ServerKind[] = ["app", "own"];

/** The Model server block: who runs it, then its state. */
export function ModelServer(): JSX.Element {
  useEffect(() => server.follow(), []);
  const kind = server.kindShown();
  const options: SegmentOption<api.ServerKind>[] = KINDS.map((k) => ({
    value: k,
    label: t(`models.server.kind.${k}`),
  }));
  return (
    <div class="models__role">
      <Heading level={4} oneLine title={t("models.server.title")} note={t("models.server.note")} />
      <SegmentedControl<api.ServerKind>
        options={options}
        value={kind}
        onChange={(k) => void server.choose(k)}
        aria-label={t("models.server.kind")}
      />
      {kind === "app" ? <AppServer /> : <OwnServer />}
    </div>
  );
}
