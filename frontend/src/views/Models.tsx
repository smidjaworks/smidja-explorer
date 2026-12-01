// The Models tab (boards 9 and 46): the graphics card, the GPU pack and the
// models folder; then each role with the catalogue's models, their states
// and downloads; and what is missing before any can run. With no usable
// NVIDIA card the catalogue is not shown at all. The only markup written
// here is layout.

import type { JSX } from "preact";
import type { ModelsState } from "../api";
import { errorText, formatNumber, formatShortDateTime, formatSize, inside, t, textFor } from "../i18n";
import { featureLook, packBusy, packOf } from "../gpupack";
import { startDownload } from "../modelactions";
import { countOf, modelsIn, pendingIn, ROLES, usedBytes, type Role } from "../modelrows";
import * as models from "../models";
import * as folder from "../modelsfolder";
import { closeModelTool, modelsShown } from "../tabs";
import { Banner, Button, EmptyState, Heading, Progress, Status } from "../ui";
import { FeatureBanner, FolderBanner, FolderNotes, MoveDialog } from "./ModelBanners";
import { ModelDialogs } from "./ModelDialogs";
import { ModelRow } from "./ModelRow";
import { roleText } from "./modelText";
import { escapeCloses, useTakesKeys } from "./takesKeys";

/** Escape goes back. */
const onKey = escapeCloses(() => closeModelTool("models"));

/** The Models tab over the browser while it is shown, or nothing. */
export function Models(): JSX.Element | null {
  return modelsShown() ? <OpenModels /> : null;
}

/** The open screen. It takes the keyboard while it is open and gives it back after. */
function OpenModels(): JSX.Element {
  const root = useTakesKeys(onKey);
  const st = models.state.value;
  const failed = models.failed.value;
  return (
    <div class="tagman models" ref={root} tabIndex={-1}>
      <section class="panel models__panel" aria-label={t("models.title")}>
        <Top />
        {failed ? <Banner tone="danger">{errorText(failed)}</Banner> : null}
        {st ? <Body st={st} /> : <p class="hint">{t("models.loading")}</p>}
      </section>
      <ModelDialogs />
      <MoveDialog />
    </div>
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
      <Roles st={st} />
    </>
  );
}

/** Why the last action was refused. */
function Refused(): JSX.Element | null {
  const err = models.refused.value;
  if (!err) return null;
  return (
    <Banner tone="warn" action={t("settings.library.dismiss")} onAction={models.dismiss}>
      {errorText(err)}
    </Banner>
  );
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

/** The graphics card, the GPU pack and the models folder. */
function Cards({ st }: BodyProps): JSX.Element {
  const pack = packOf(st.models);
  const f = st.folder;
  return (
    <div class="models__cards">
      <div class="models__card">
        <span class="models__card-title">{t("models.card.gpu")}</span>
        <span>{st.features.card || t("about.unknown")}</span>
        <span class="models__mono-mute">
          {st.features.driver ? t("models.card.driver", { driver: st.features.driver }) : ""}
        </span>
      </div>
      <div class="models__card">
        <span class="models__card-title">
          {t("models.card.pack")}{" "}
          {pack?.state === "ready" ? <Status tone="ok">{t("models.status.ready")}</Status> : null}
        </span>
        <span>{pack?.name ?? t("about.unknown")}</span>
        <span class="models__mono-mute">{pack ? formatSize(pack.sizeBytes) : ""}</span>
      </div>
      <div class="models__card">
        <span class="models__card-line">
          <span class="models__card-title">{t("models.card.folder")}</span>
          <Button size="xs" variant="plain" onClick={() => void folder.choose(t("models.folder.pick"))}>
            {t("models.folder.change")}
          </Button>
        </span>
        <span class="ap-mono">{f.path || t("models.folder.none")}</span>
        <span class="models__mono-mute">{usageText(st)}</span>
      </div>
    </div>
  );
}

/** "5.7 GB used · 212 GB free". */
export function usageText(st: ModelsState): string {
  const used = formatSize(usedBytes(st.models));
  if (st.folder.freeBytes < 0) return t("models.folder.used", { used });
  return t("models.folder.usedFree", { used, free: formatSize(st.folder.freeBytes) });
}

/** The pack's download while it is under way (board 46). */
function PackRow(): JSX.Element | null {
  const pack = packOf(models.list());
  if (!pack || (!packBusy(models.list()) && !models.isWaiting(pack.id))) return null;
  return (
    <div class="models__role">
      <Heading level={4} title={t("models.pack.title")} note={t("models.pack.note")} />
      <ModelRow model={pack} role={null} />
    </div>
  );
}

/** The roles side by side, each with its models. */
function Roles({ st }: BodyProps): JSX.Element {
  return (
    <div class="models__roles">
      {ROLES.map((role) => (
        <RoleColumn key={role} role={role} st={st} />
      ))}
    </div>
  );
}

export interface RoleColumnProps extends BodyProps {
  role: Role;
}

/** One role: its name and use, its models, and a switch under way. */
function RoleColumn({ role, st }: RoleColumnProps): JSX.Element {
  const text = roleText(role);
  return (
    <div class="models__role">
      <Heading level={4} title={text.name} note={text.note} />
      {modelsIn(st.models, role).map((m) => (
        <ModelRow key={m.id} model={m} role={role} />
      ))}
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
      <span class="models__card-title">{t("models.switching.title", { name: next.name })}</span>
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
