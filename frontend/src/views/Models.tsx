// The Models tab (boards 9, 46, 84 and 87): the graphics card, the GPU pack
// and the models folder; then the models by purpose, each section with what
// it gives, what waits without it and its status, and its roles with the
// catalogue's models, their states and downloads; Describing pictures with
// the model server's block; and what is missing before any can run. With no usable NVIDIA card the catalogue is not shown
// at all. The only markup written here is layout.

import type { JSX } from "preact";
import type * as api from "../api";
import type { ModelsState } from "../api";
import { errorText, formatNumber, formatShortDateTime, formatSize, inside, t, textFor } from "../i18n";
import { featureLook, packBusy, packOf } from "../gpupack";
import { startDownload } from "../modelactions";
import {
  countOf,
  modelsIn,
  pendingIn,
  rolesShown,
  sectionLook,
  sectionsOf,
  usedBytes,
  type Role,
  type Section,
} from "../modelrows";
import * as models from "../models";
import * as folder from "../modelsfolder";
import * as server from "../modelserver";
import { closeModelTool, modelsShown } from "../tabs";
import { Banner, Button, EmptyState, Heading, Progress, Status, TabState } from "../ui";
import { FeatureBanner, FolderBanner, FolderNotes, MoveDialog } from "./ModelBanners";
import { ModelDialogs } from "./ModelDialogs";
import { ModelRow } from "./ModelRow";
import { ModelServer, servedLook } from "./ModelServer";
import { RefusedBanner } from "./RefusedBanner";
import { roleText, sectionStatus, sectionText } from "./modelText";
import { escapeCloses } from "./takesKeys";
import { TabFailed, ToolTab } from "./ToolTab";

/** Escape goes back. */
const onKey = escapeCloses(() => closeModelTool("models"));

/** The Models tab over the browser while it is shown, or nothing. */
export function Models(): JSX.Element | null {
  return modelsShown() ? <OpenModels /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenModels(): JSX.Element {
  const st = models.state.value;
  const failed = models.failed.value;
  return (
    <ToolTab name="models" onKey={onKey}>
      <section class="panel models__panel" aria-label={t("models.title")}>
        <Top />
        {failed ? (
          <TabFailed
            title={t(st ? "models.failedAgain" : "models.failed")}
            error={failed}
            onRetry={() => void models.load()}
          />
        ) : null}
        {st ? <Body st={st} /> : failed ? null : <TabState title={t("models.loading")} />}
      </section>
      <ModelDialogs />
      <MoveDialog />
    </ToolTab>
  );
}

/** The heading with the count installed, and "Check for new models" with when it last looked. */
function Top(): JSX.Element {
  const count = countOf(models.list());
  return (
    <div class="models__top">
      <div class="models__heading">
        <Heading title={t("models.title")} count={t("models.count", count)}>
          {t("models.lead")}
        </Heading>
      </div>
      <span class="models__check">
        <Button size="sm" onClick={() => void models.check()}>
          {t("models.check")}
        </Button>
        <span class="hint">{checkedText()}</span>
      </span>
    </div>
  );
}

/** The line under "Check for new models": off until the catalogue has an address, else when it last looked. */
export function checkedText(): string {
  const c = models.checkLook();
  switch (c.kind) {
    case "off":
      return t("models.catalogue.off");
    case "done":
      return t("models.check.nothing", { when: formatShortDateTime(c.atMs) });
    case "failed":
      return t("models.check.failed", {
        why: inside(textFor(`models.catalogue.reason.${c.reason}`, { detail: c.detail }) ?? c.reason),
      });
    case "error":
      return t("models.check.failed", { why: inside(errorText(c.error)) });
    default:
      return t("models.check.from");
  }
}

export interface BodyProps {
  st: ModelsState;
}

/** Everything under the heading: what is missing, the cards, the pack's download, and the roles. */
function Body({ st }: BodyProps): JSX.Element {
  const look = featureLook(st.features);
  if (look === "noCard") {
    return (
      <EmptyState icon="lock" title={t("models.off.title")}>
        {t("models.off.noCard")}
      </EmptyState>
    );
  }
  return (
    <>
      <Refused />
      <FeatureBanner features={st.features} />
      <FolderBanner />
      <FolderNotes />
      <PackBanner />
      <Cards st={st} />
      <PackRow />
      {sectionsOf(st.models).map((s) => (
        <PurposeSection key={s.id} section={s} st={st} />
      ))}
    </>
  );
}

/** Why the last action was refused. */
function Refused(): JSX.Element | null {
  return <RefusedBanner error={models.refused.value} onDismiss={models.dismiss} />;
}

/** The pack is needed before any model: offered once, from here (board 9, "Without the parts it needs"). */
function PackBanner(): JSX.Element | null {
  const pack = packOf(models.list());
  if (!pack || pack.state !== "" || models.isWaiting(pack.id)) return null;
  return (
    <Banner
      tone="warn"
      title={t("models.pack.needed.title")}
      action={t("models.pack.needed.action")}
      onAction={() => startDownload(pack.id, t("models.folder.pick"))}
    >
      {t("models.pack.needed.body")}
    </Banner>
  );
}

/** The graphics card, the GPU pack, the model server and the models folder. */
function Cards({ st }: BodyProps): JSX.Element {
  const pack = packOf(st.models);
  const f = st.folder;
  const held = server.memoryMB();
  return (
    <div class="models__cards">
      <div class="models__card">
        <Heading level={3} flush title={t("models.card.gpu")} />
        <span>{st.features.card || t("about.unknown")}</span>
        <span class="models__mono-mute">
          {st.features.driver ? t("models.card.driver", { driver: st.features.driver }) : ""}
        </span>
        {held > 0 ? (
          <span class="models__mono-mute">
            {t("models.card.serverMemory", { size: formatSize(held * 1024 * 1024) })}
          </span>
        ) : null}
      </div>
      <div class="models__card">
        <Heading
          level={3}
          flush
          title={t("models.card.pack")}
          end={pack?.state === "ready" ? <Status tone="ok">{t("models.status.ready")}</Status> : null}
        />
        <span>{pack?.name ?? t("about.unknown")}</span>
        <span class="models__mono-mute">{pack ? formatSize(pack.sizeBytes) : ""}</span>
      </div>
      <ServerCard />
      <div class="models__card">
        <Heading
          level={3}
          flush
          title={t("models.card.folder")}
          action={t("models.folder.change")}
          onAction={() => void folder.choose(t("models.folder.pick"))}
        />
        <span class="ap-mono">{f.path || t("models.folder.none")}</span>
        <span class="models__mono-mute">{usageText(st)}</span>
      </div>
    </div>
  );
}

/** The model server's card (board 84): its state, what runs it, where it answers and its memory; the block below has the rest. */
function ServerCard(): JSX.Element {
  const st = server.status.value;
  const first = st?.kind === "app" ? (st.models.find((m) => m.state !== "stopped") ?? st.models[0]) : undefined;
  const look = first ? servedLook(first) : null;
  const end = look ? <Status tone={look.tone}>{look.word}</Status> : null;
  return (
    <div class="models__card">
      <Heading level={3} flush title={t("models.card.server")} end={end} />
      <span>{serverLine(st)}</span>
      <span class="models__mono-mute">{first ? serverFacts(first) : ""}</span>
    </div>
  );
}

/** Who runs the server: llama-server and its version, by the app; or the owner's own at its address. */
function serverLine(st: api.ServerStatus | null): string {
  if (st?.kind === "own") return t("models.card.server.own", { address: st.address });
  if (!st?.program) return t("models.card.server.none");
  return t("models.card.server.app", { version: st.program });
}

/** Where the first server answers and its memory, while it runs. */
function serverFacts(m: api.ServedModelState): string {
  if (m.state !== "running") return "";
  if (m.memoryMb < 0) return m.address;
  return t("models.card.server.facts", { address: m.address, size: formatSize(m.memoryMb * 1024 * 1024) });
}

/** "5.7 GB used · 212 GB free". */
export function usageText(st: ModelsState): string {
  const used = formatSize(usedBytes(st.models));
  if (st.folder.freeBytes < 0) return t("models.folder.used", { used });
  return t("models.folder.usedFree", { used, free: formatSize(st.folder.freeBytes) });
}

/** The pack's own row while it is not installed or its download is under way (boards 46 and 87), with its files by hand. */
function PackRow(): JSX.Element | null {
  const pack = packOf(models.list());
  if (!pack || (pack.state !== "" && !packBusy(models.list()) && !models.isWaiting(pack.id))) return null;
  return (
    <div class="models__role">
      <Heading level={4} oneLine title={t("models.pack.title")} note={t("models.pack.note")} />
      <ModelRow model={pack} role={null} />
    </div>
  );
}

export interface PurposeSectionProps extends BodyProps {
  section: Section;
}

/** A purpose (board 87): what it gives and what waits without it, its status, and its roles side by side. */
function PurposeSection({ section, st }: PurposeSectionProps): JSX.Element {
  const text = sectionText(section);
  const status = sectionStatus(sectionLook(st.models, section));
  return (
    <section class="models__section" aria-label={text.title}>
      <div class="models__section-head">
        <div class="models__section-title">
          <Heading title={text.title}>
            <span class="models__line">{text.lead}</span>
            <span class="models__line">{text.waits}</span>
          </Heading>
        </div>
        <Status tone={status.tone} detail={status.detail}>
          {status.word}
        </Status>
      </div>
      <div class="models__roles">
        {rolesShown(st.models, section).map((role) => (
          <RoleColumn key={role} role={role} st={st} />
        ))}
        {section.id === "describing" ? <ModelServer /> : null}
      </div>
    </section>
  );
}

export interface RoleColumnProps extends BodyProps {
  role: Role;
}

/** One role: its name and use, its models, and a switch under way. */
function RoleColumn({ role, st }: RoleColumnProps): JSX.Element {
  const text = roleText(role);
  const listed = modelsIn(st.models, role);
  return (
    <div class="models__role">
      <Heading level={4} oneLine title={text.name} note={text.note} />
      {listed.map((m) => (
        <ModelRow key={m.id} model={m} role={role} />
      ))}
      {listed.length === 0 ? <span class="hint">{t("models.role.captioner.none")}</span> : null}
      <Switching role={role} />
    </div>
  );
}

export interface SwitchingProps {
  role: Role;
}

/** A switch of the embedder under way: how far the new one has read, and Cancel (ADR 0014). */
function Switching({ role }: SwitchingProps): JSX.Element | null {
  const all = models.list();
  const next = pendingIn(all, role);
  if (!next) return null;
  const before = all.find((m) => m.active.includes(role))?.name ?? "";
  const reading = models.readingOf(next.id, role);
  return (
    <div class="models__switch">
      <Heading level={3} flush title={t("models.switching.title", { name: next.name })} />
      {reading ? (
        <Progress
          value={reading.done}
          max={Math.max(1, reading.total)}
          label={t("models.switching.progress", {
            done: formatNumber(reading.done),
            total: formatNumber(reading.total),
          })}
        />
      ) : null}
      <span class="hint">{t("models.switching.body", { before, name: next.name })}</span>
      <span>
        <Button size="sm" onClick={() => void models.cancelSwitch(role)}>
          {t("models.switching.cancel")}
        </Button>
      </span>
    </div>
  );
}
