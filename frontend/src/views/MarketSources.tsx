// The sources in Settings › Extensions (boards 206, 227): where Discover
// and Updates look. Each source a Card with its state, its own switch and
// its facts, a source the owner added with its menu (Read now, Copy the
// address, Rename…, Remove…); Add a source in two steps. The only markup
// written here is layout.

import type { JSX } from "preact";
import type { MarketSource } from "../api";
import { copy } from "../extensions";
import { errorText, formatNumber, formatTime, t } from "../i18n";
import * as m from "../market";
import * as ms from "../marketsources";
import { SOURCE_TONES, sourceState } from "../marketstate";
import { Banner, Card, Dialog, Field, Heading, InlineError, MenuButton, PropertyList, Status, Switch } from "../ui";
import type { MenuEntry } from "../ui";
import { sourceStateText } from "./marketText";

/** The part: the head with Add a source…, the sources, when they are read. */
export function MarketSources(): JSX.Element {
  const sources = m.state.value?.sources ?? [];
  return (
    <div class="settings__part settings__part--ruled">
      <Heading
        level={2}
        title={t("market.sources")}
        count={formatNumber(sources.length)}
        action={t("market.add")}
        onAction={ms.startAddSource}
      >
        {t("market.sources.lead")}
      </Heading>
      {sources.map((src) => (
        <SourceCard key={src.id} s={src} />
      ))}
      <p class="hint">{t("market.sources.when")}</p>
      <SourceDialogs />
    </div>
  );
}

export interface SourceCardProps {
  s: MarketSource;
}

/** A source's facts: its address, its key, the levels it can give, its last read. */
function sourceFacts(s: MarketSource): { label: string; value: string; mono?: boolean }[] {
  return [
    { label: t("market.fact.address"), value: s.base, mono: true },
    {
      label: t("market.fact.key"),
      value: s.fingerprint === "" ? t("market.fact.noKey") : s.fingerprint,
      mono: s.fingerprint !== "",
    },
    {
      label: t("market.fact.levels"),
      value: t(s.kind === "marketplace" ? "market.levels.marketplace" : "market.levels.static"),
    },
    { label: t("market.fact.read"), value: s.checkedMs > 0 ? formatTime(s.checkedMs) : t("market.fact.never") },
  ];
}

/** One source: its name, built in or the owner's, its state, its switch, its menu and its facts. */
function SourceCard({ s }: SourceCardProps): JSX.Element {
  const state = sourceStateText(s);
  return (
    <Card title={s.name} note={t(s.owner ? "market.source.owner" : "market.source.builtIn")}>
      <div class="extensions__head">
        <Status tone={SOURCE_TONES[sourceState(s)]} {...(state.detail !== "" ? { detail: state.detail } : {})}>
          {state.label}
        </Status>
        <span class="market__fill" />
        <Switch
          aria-label={t("market.source.switch", { source: s.name })}
          checked={s.on}
          onChange={(on) => void m.switchSource(s.id, on)}
        />
        <SourceMenu s={s} />
      </div>
      <PropertyList items={sourceFacts(s)} />
    </Card>
  );
}

type SourceAction = "read" | "copy" | "rename" | "remove";

/** A source's menu: Read now, Copy the address, and Rename… and Remove… on one the owner added. */
function SourceMenu({ s }: SourceCardProps): JSX.Element {
  const items: MenuEntry<SourceAction>[] = [
    { value: "read", label: t("market.source.readNow"), ...(s.status === "ready" && s.on ? {} : { disabled: true }) },
    { value: "copy", label: t("market.source.copy") },
    ...(s.owner
      ? ([
          { value: "rename", label: t("market.source.rename") },
          "-",
          { value: "remove", label: t("market.source.remove"), danger: true },
        ] as const)
      : []),
  ];
  const act = (a: SourceAction): void => {
    if (a === "read") void m.readSources(s.id);
    else if (a === "copy") void copy(s.base);
    else if (a === "rename") ms.startRenameSource(s.id, s.name);
    else ms.startRemoveSource(s.id, s.name);
  };
  return (
    <MenuButton<SourceAction>
      variant="plain"
      size="sm"
      iconOnly
      icon="chevron-down"
      aria-label={t("market.source.menu", { source: s.name })}
      items={items}
      onSelect={act}
    />
  );
}

/** The dialog of Sources open, if any. */
function SourceDialogs(): JSX.Element | null {
  const d = ms.sourceDialog.value;
  if (d === null) return null;
  if (d.kind === "add") return <AddSourceView d={d} />;
  if (d.kind === "trust") return <TrustSourceView d={d} />;
  if (d.kind === "rename") return <RenameSourceView d={d} />;
  return (
    <Dialog
      title={t("market.remove.title", { source: d.name })}
      confirm={t("market.remove.confirm")}
      cancel={t("ext.cancel")}
      onConfirm={() => void ms.confirmRemoveSource()}
      onCancel={ms.closeSourceDialog}
    >
      {t("market.remove.body")}
    </Dialog>
  );
}

export interface AddSourceViewProps {
  d: ms.AddSourceDialog;
}

/** Add a source, 1: its address and its publisher's public key; a refusal under the fields. */
function AddSourceView({ d }: AddSourceViewProps): JSX.Element {
  return (
    <Dialog
      title={t("market.add.title")}
      confirm={t("market.add.check")}
      confirmDisabled={d.busy || d.base.trim() === "" || d.key.trim() === ""}
      confirmBusy={d.busy}
      cancel={t("ext.cancel")}
      width={560}
      onConfirm={() => void ms.checkSource()}
      onCancel={ms.closeSourceDialog}
    >
      <Field
        label={t("market.add.address")}
        value={d.base}
        spellcheck={false}
        onChange={(base) => ms.typeSource({ base })}
      />
      <Field
        label={t("market.add.key")}
        value={d.key}
        spellcheck={false}
        hint={t("market.add.key.hint")}
        {...(d.error !== null ? { error: errorText(d.error) } : {})}
        onChange={(key) => ms.typeSource({ key })}
      />
      <p class="hint">{t("market.add.lead")}</p>
    </Dialog>
  );
}

export interface TrustSourceViewProps {
  d: ms.TrustSourceDialog;
}

/** Add a source, 2: the key's fingerprint to compare with its publisher's, then Add the source. */
function TrustSourceView({ d }: TrustSourceViewProps): JSX.Element {
  const facts = [
    { label: t("market.fact.address"), value: d.base, mono: true },
    { label: t("market.trust.signedBy"), value: d.fingerprint, mono: true },
    { label: t("market.trust.name"), value: t("market.trust.name.value", { name: d.name }) },
  ];
  return (
    <Dialog
      title={t("market.trust.title", { source: d.name })}
      confirm={t("market.trust.confirm")}
      confirmBusy={d.busy}
      cancel={t("ext.cancel")}
      width={560}
      onConfirm={() => void ms.trustSource()}
      onCancel={ms.closeSourceDialog}
    >
      <PropertyList items={facts} />
      <Banner tone="warn">{t("market.trust.warn")}</Banner>
      {d.error !== null ? <InlineError>{errorText(d.error)}</InlineError> : null}
    </Dialog>
  );
}

export interface RenameSourceViewProps {
  d: ms.RenameSourceDialog;
}

/** Rename a source the owner added: its name, shown as typed; a refusal under the field. */
function RenameSourceView({ d }: RenameSourceViewProps): JSX.Element {
  return (
    <Dialog
      title={t("market.rename.title", { source: d.was })}
      confirm={t("market.rename.confirm")}
      confirmDisabled={d.busy || d.name.trim() === ""}
      confirmBusy={d.busy}
      cancel={t("ext.cancel")}
      width={480}
      onConfirm={() => void ms.confirmRenameSource()}
      onCancel={ms.closeSourceDialog}
    >
      <Field
        label={t("market.rename.name")}
        value={d.name}
        spellcheck={false}
        {...(d.error !== null ? { error: errorText(d.error) } : {})}
        onChange={(name) => ms.typeSourceName(name)}
      />
    </Dialog>
  );
}
