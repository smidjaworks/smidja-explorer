// Settings › Models (boards 9, 46, 84, 87, 98 and 99): the top kept as
// built (the heading with how many are installed, Check for new models,
// and four Cards: the graphics card, the GPU pack, the model server and the
// models folder); under it the purposes at a glance, then each purpose a
// level 2 Card with its status at the top right and its roles side by
// side, each role's active model first and the other choices folded;
// Describing pictures with the model server's block; and what is missing
// before any can run. With no usable NVIDIA card the catalogue is not
// shown at all. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type * as api from "../api";
import type { ModelsState } from "../api";
import { errorText, formatNumber, formatShortDateTime, formatSize, inside, t, textFor } from "../i18n";
import { featureLook, packBusy, packOf } from "../gpupack";
import { startDownload } from "../modelactions";
import { othersOpen, setOthersOpen } from "../modelfolds";
import {
  countOf,
  pendingIn,
  roleRows,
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
import { Banner, Button, Card, Facts, Heading, Progress, Status, TabState, type FactItem } from "../ui";
import { FeatureBanner, FolderBanner, FolderNotes, MoveDialog } from "./ModelBanners";
import { ModelDialogs } from "./ModelDialogs";
import { ModelRow } from "./ModelRow";
import { DescribeLibrary } from "./DescribeLibrary";
import { ModelServer, servedLook } from "./ModelServer";
import { ModelsNoCard } from "./ModelsNoCard";
import { RefusedBanner } from "./RefusedBanner";
import { TextModelHint } from "./TextModelHint";
import { roleText, sectionStatus, sectionText } from "./modelText";
import { TabFailed } from "./ToolTab";
import { SectionGuide } from "./LearnMore";

/** The section of Settings: read when it opens, then the top, what failed, and the rest. */
export function ModelsPage(): JSX.Element {
  useEffect(() => void models.load(), []);
  const st = models.state.value;
  const failed = models.failed.value;
  return (
    <section class="settings__section models__page" aria-label={t("models.title")}>
      <Top />
      <SectionGuide section="models" />
      {failed ? (
        <TabFailed
          title={t(st ? "models.failedAgain" : "models.failed")}
          error={failed}
          onRetry={() => void models.load()}
        />
      ) : null}
      {st ? <Body st={st} /> : failed ? null : <TabState title={t("models.loading")} />}
      <ModelDialogs />
      <MoveDialog />
    </section>
  );
}

/** The heading with the count installed, and "Check for new models" with when it last looked. */
function Top(): JSX.Element {
  const count = countOf(models.list());
  return (
    <Heading
      level={1}
      title={t("models.title")}
      count={t("models.count", count)}
      end={
        <span class="models__check">
          <Button size="sm" onClick={() => void models.check()}>
            {t("models.check")}
          </Button>
          <span class="hint">{checkedText()}</span>
        </span>
      }
    >
      {t("models.lead")}
    </Heading>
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

/** Everything under the heading: what is missing, the cards, the glance, the pack's download, and a card per purpose. */
function Body({ st }: BodyProps): JSX.Element {
  const look = featureLook(st.features);
  if (look === "noCard" || look === "noReading") {
    return <ModelsNoCard look={look} purposes={<ServedPurposes st={st} />} />;
  }
  return (
    <>
      <Refused />
      <FeatureBanner features={st.features} />
      <FolderBanner />
      <FolderNotes />
      <PackBanner />
      <Cards st={st} />
      <Glance st={st} />
      <PackRow />
      {sectionsOf(st.models).map((s) => (
        <PurposeCard key={s.id} section={s} st={st} />
      ))}
    </>
  );
}

/** The purposes a model server runs (describing, meaning), offered without a card once the owner's own server is set (board 175). */
function ServedPurposes({ st }: BodyProps): JSX.Element {
  return (
    <>
      <Refused />
      {sectionsOf(st.models)
        .filter((s) => SERVED.includes(s.id))
        .map((s) => (
          <PurposeCard key={s.id} section={s} st={st} />
        ))}
    </>
  );
}

/** The sections whose models run on a model server. */
const SERVED: readonly Section["id"][] = ["describing", "meaning"];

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

/** The graphics card, the GPU pack, the model server and the models folder, each a Card (board 99). */
function Cards({ st }: BodyProps): JSX.Element {
  const pack = packOf(st.models);
  const held = server.memoryMB();
  return (
    <div class="models__cards">
      <Card title={t("models.card.gpu")}>
        <span>{st.features.card || t("about.unknown")}</span>
        <span class="models__mono-mute">
          {st.features.driver ? t("models.card.driver", { driver: st.features.driver }) : ""}
        </span>
        {held > 0 ? (
          <span class="models__mono-mute">
            {t("models.card.serverMemory", { size: formatSize(held * 1024 * 1024) })}
          </span>
        ) : null}
      </Card>
      <Card
        title={t("models.card.pack")}
        end={pack?.state === "ready" ? <Status tone="ok">{t("models.status.ready")}</Status> : undefined}
      >
        <span>{pack?.name ?? t("about.unknown")}</span>
        <span class="models__mono-mute">{pack ? formatSize(pack.sizeBytes) : ""}</span>
      </Card>
      <ServerCard />
      <FolderCard st={st} />
    </div>
  );
}

/** The models folder (board 45 folded into the top, board 98): where it is, what it takes, Change, and Show in Explorer. */
function FolderCard({ st }: BodyProps): JSX.Element {
  const f = st.folder;
  const change = (
    <Button size="xs" variant="plain" onClick={() => void folder.choose(t("models.folder.pick"))}>
      {t("models.folder.change")}
    </Button>
  );
  const reveal = (
    <Button size="xs" variant="plain" onClick={() => void folder.reveal()}>
      {t("models.folder.reveal")}
    </Button>
  );
  return (
    <Card title={t("models.card.folder")} end={change} actions={reveal}>
      <span class="ap-mono">{f.path || t("models.folder.none")}</span>
      <span class="models__mono-mute">
        {f.default ? t("models.settings.default", { usage: usageText(st) }) : usageText(st)}
      </span>
    </Card>
  );
}

/** The model server's card (board 84): its state, what runs it, where it answers and its memory; the block below has the rest. */
function ServerCard(): JSX.Element {
  const st = server.status.value;
  const first = st?.kind === "app" ? (st.models.find((m) => m.state !== "stopped") ?? st.models[0]) : undefined;
  const look = first ? servedLook(first) : null;
  return (
    <Card title={t("models.card.server")} end={look ? <Status tone={look.tone}>{look.word}</Status> : undefined}>
      <span>{serverLine(st)}</span>
      <span class="models__mono-mute">{first ? serverFacts(first) : ""}</span>
    </Card>
  );
}

/** A purpose's status as a fact of the glance: idle says no tone. */
function glanceFact(section: Section, st: ModelsState): FactItem {
  const status = sectionStatus(sectionLook(st.models, section));
  const tone = status.tone === "idle" ? {} : { tone: status.tone };
  return { label: sectionText(section).title, value: status.word, note: status.detail, ...tone };
}

/** The purposes at a glance (board 99, rule 2): a fact per purpose, the same words as each card's Status. */
function Glance({ st }: BodyProps): JSX.Element {
  const items = sectionsOf(st.models).map((s) => glanceFact(s, st));
  return <Facts columns={items.length} items={items} />;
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
  // Not there yet, the banner above offers it: the row shows only while it is on its way, or failed.
  if (!pack || !(packBusy(models.list()) || models.isWaiting(pack.id))) return null;
  return (
    <div class="models__role">
      <Heading level={4} oneLine title={t("models.pack.title")} note={t("models.pack.note")} />
      <ModelRow model={pack} role={null} />
    </div>
  );
}

/** The purposes that say when the text model is missing (board 99, rule 9): the one that writes the descriptions, and the one that reads them. */
const HINTED: readonly Section["id"][] = ["describing", "meaning"];

export interface PurposeCardProps extends BodyProps {
  section: Section;
}

/** A purpose (board 99): a level 2 Card with what it gives and what waits without it, its status at the top right, its roles side by side. */
function PurposeCard({ section, st }: PurposeCardProps): JSX.Element {
  const text = sectionText(section);
  const status = sectionStatus(sectionLook(st.models, section));
  const lead = (
    <>
      <span class="models__line">{text.lead}</span>
      <span class="models__line">{text.waits}</span>
    </>
  );
  const end = (
    <Status tone={status.tone} detail={status.detail}>
      {status.word}
    </Status>
  );
  return (
    <section aria-label={text.title}>
      <Card level={2} title={text.title} lead={lead} end={end}>
        {HINTED.includes(section.id) ? <TextModelHint /> : null}
        <div class="models__roles">
          {rolesShown(st.models, section).map((role) => (
            <RoleColumn key={role} role={role} st={st} />
          ))}
          {section.id === "describing" ? <ModelServer /> : null}
        </div>
        {section.id === "describing" ? <DescribeLibrary /> : null}
      </Card>
    </section>
  );
}

export interface RoleColumnProps extends BodyProps {
  role: Role;
}

/** One role: its name and use, its active model and those under way, the other choices folded, and a switch under way. */
function RoleColumn({ role, st }: RoleColumnProps): JSX.Element {
  const text = roleText(role);
  const rows = roleRows(st.models, role);
  return (
    <div class="models__role">
      <Heading level={4} oneLine title={text.name} note={text.note} />
      {rows.shown.map((m) => (
        <ModelRow key={m.id} model={m} role={role} ground="panel" />
      ))}
      {rows.shown.length === 0 ? <span class="hint">{noModelText(role)}</span> : null}
      <OtherChoices role={role} others={rows.others} />
      <Switching role={role} />
    </div>
  );
}

/** What a role says while no model is offered for it: the description model's own words, a plain line for the others. */
const noModelText = (role: Role): string =>
  role.startsWith("captioner") ? t("models.role.captioner.none") : t("models.role.none");

export interface OtherChoicesProps {
  role: Role;
  others: readonly api.Model[];
}

/** "Other choices" (rule 5): a level 3 fold, flush, closed at first with how many and the first name; kept per role. */
function OtherChoices({ role, others }: OtherChoicesProps): JSX.Element | null {
  const first = others[0];
  if (!first) return null;
  const open = othersOpen(role);
  return (
    <>
      <Heading
        level={3}
        flush
        title={t("models.others")}
        open={open}
        onToggle={(next) => setOthersOpen(role, next)}
        toggleLabel={t(open ? "models.others.hide" : "models.others.show")}
        summary={t("models.others.summary", { count: others.length, name: first.name })}
      />
      {open ? others.map((m) => <ModelRow key={m.id} model={m} role={role} ground="panel" />) : null}
    </>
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
    <Card
      title={t("models.switching.title", { name: next.name })}
      actions={
        <Button size="sm" onClick={() => void models.cancelSwitch(role)}>
          {t("models.switching.cancel")}
        </Button>
      }
    >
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
    </Card>
  );
}
