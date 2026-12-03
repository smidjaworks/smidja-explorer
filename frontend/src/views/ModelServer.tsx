// The Model server block of the Models tab (board 84), in Describing
// pictures beside the description model: Run by the app or Your own
// server; for the app's, each model in a role on it and its state, with
// Start again after it ended twice, or that llama-server comes with the
// first description model; for the owner's, its address on this computer,
// Check, and what the check found. Nothing here starts a download: the
// catalogue has no llama-server entry yet.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type * as api from "../api";
import { formatList, t, textFor } from "../i18n";
import { nameOf } from "../modelnames";
import * as server from "../modelserver";
import { Button, Field, Heading, PropertyList, SegmentedControl, Status, type SegmentOption, type Tone } from "../ui";

export interface ServedRowProps {
  model: api.ServedModel;
}

/** A model's state on the app's server, in the Status's words. */
function servedStatus(m: api.ServedModel): { tone: Tone; word: string; detail: string } {
  if (m.state === "failed")
    return { tone: "danger", word: t("models.server.failed"), detail: textFor(`description.server.${m.reason}`) ?? "" };
  if (m.state === "running")
    return { tone: "ok", word: t("models.server.running"), detail: t("models.server.detail.running") };
  return { tone: "idle", word: t("models.server.stopped"), detail: t("models.server.detail.stopped") };
}

/** A model the app's server runs: its state, where it answers, its restarts; Start again after it ended twice. */
function ServedRow({ model: m }: ServedRowProps): JSX.Element {
  const look = servedStatus(m);
  const facts = [
    { label: t("models.server.fact.model"), value: nameOf(m.model) },
    ...(m.address ? [{ label: t("models.server.fact.address"), value: m.address, mono: true }] : []),
    { label: t("models.server.fact.restarted"), value: t("models.server.restarts", { count: m.restarts }) },
  ];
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
      <PropertyList items={facts} />
    </>
  );
}

/** Run by the app: each model on it, or that llama-server comes with the first description model. */
function AppServer(): JSX.Element {
  const served = server.status.value?.models ?? [];
  if (served.length === 0) {
    return (
      <Status tone="idle" detail={t("models.server.notInstalled.detail")}>
        {t("models.server.notInstalled")}
      </Status>
    );
  }
  return (
    <>
      {served.map((m) => (
        <ServedRow key={`${m.role}/${m.model}`} model={m} />
      ))}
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

/** Your own server: its address on this computer, Check, and what the check found. */
function OwnServer(): JSX.Element {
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
      <CheckLine />
      <span class="hint">{t("models.server.own.held")}</span>
    </>
  );
}

const KINDS: readonly api.ServerKind[] = ["app", "own"];

/** The Model server block: who runs it, then its state. */
export function ModelServer(): JSX.Element {
  useEffect(() => void server.load(), []);
  const kind = server.kindShown();
  const options: SegmentOption<api.ServerKind>[] = KINDS.map((k) => ({
    value: k,
    label: t(`models.server.kind.${k}`),
  }));
  return (
    <div class="models__role">
      <Heading level={4} title={t("models.server.title")} note={t("models.server.note")} />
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
