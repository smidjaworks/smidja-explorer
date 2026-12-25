// Settings › Privacy, board 106: the folders and tags never sent to an
// assistant, how many files they keep back, and what was sent lately, with
// the switch for fetching a picture a web browser drags in as its address
// (board 136). Go builds the rules into every call and checks each answer
// again; the only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { NeverSend, NeverSendFolder, SentHost, SentRequest, SentSummary } from "../api";
import * as x from "../extensions";
import * as as from "../assistants";
import * as set from "../settings";
import { formatDateTime, formatList, formatNumber, t, textFor } from "../i18n";
import { Button, Chip, Heading, PropertyList, SettingRow, Switch, Table } from "../ui";
import type { TableColumn, TableRow } from "../ui";
import { RefusedBanner } from "./RefusedBanner";
import { TagField } from "./TagField";
import { shownTagName } from "../shipped";
import { SectionGuide } from "./LearnMore";
import { TabFailed } from "./ToolTab";

/** The section: read when it opens, with the extensions' names for the sent list. */
export function PrivacySection(): JSX.Element {
  useEffect(() => void Promise.all([as.loadPrivacy(), x.load()]), []);
  const rules = as.rules.value;
  const sent = as.sent.value;
  const failed = as.privacyFailed.value;
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.privacy")}>
        {t("privacy.lead")}
      </Heading>
      <SectionGuide section="privacy" />
      <RefusedBanner title={t("assistants.refusedChange")} error={as.refused.value} onDismiss={as.dismiss} />
      {failed ? <TabFailed title={t("privacy.failed")} error={failed} onRetry={() => void as.loadPrivacy()} /> : null}
      {rules !== null ? <Never rules={rules} /> : null}
      {sent !== null ? <Sent sent={sent} /> : null}
    </section>
  );
}

export interface NeverProps {
  rules: NeverSend;
}

/** The never-send folders and tags, and how many files they keep back. */
function Never({ rules }: NeverProps): JSX.Element {
  return (
    <div class="settings__part settings__part--ruled">
      <Heading level={2} title={t("privacy.never")}>
        {t("privacy.never.lead")}
      </Heading>
      <Folders folders={rules.folders} />
      <Heading level={3} flush title={t("privacy.tags")} count={formatNumber(rules.tags.length)} />
      <div class="settings__chips">
        {rules.tags.map((tag) => (
          <Chip
            key={tag.tag}
            kind={tag.kind}
            count={formatNumber(tag.files)}
            onRemove={() => void as.removeTag(tag.tag)}
            removeLabel={t("privacy.tags.remove", { name: shownTagName({ name: tag.name, type: tag.kind }) })}
          >
            {shownTagName({ name: tag.name, type: tag.kind })}
          </Chip>
        ))}
      </div>
      <span class="hint">{t("privacy.nsfw")}</span>
      <div class="privacy__field">
        <TagField
          on={new Set(rules.tags.map((x) => x.tag))}
          onAdd={(tag) => typeof tag !== "string" && void as.addTag(tag.id)}
          allowNew={false}
          icon="tag"
          placeholder={t("privacy.tags.add")}
          label={t("privacy.tags.add")}
        />
      </div>
      <span class="hint">{t("privacy.files", { count: rules.files })}</span>
    </div>
  );
}

type FolderColumn = "folder" | "files";

const folderColumns = (): readonly TableColumn<FolderColumn>[] => [
  { key: "folder", label: t("privacy.folders.col.folder"), mono: true },
  { key: "files", label: t("privacy.folders.col.files"), width: "10ch", align: "end", mono: true },
];

/** One folder's row; one renamed or moved outside the app is not found, and its rule keeps nothing. */
const folderRow = (f: NeverSendFolder): TableRow => ({
  key: f.path,
  cells: [f.shown, f.missing ? t("privacy.folders.missing") : formatNumber(f.files)],
});

export interface FoldersProps {
  folders: readonly NeverSendFolder[];
}

/** The folders never sent, one chosen to take off the list. */
function Folders({ folders }: FoldersProps): JSX.Element {
  const [chosen, choose] = useState<string>("");
  const remove = (): void => {
    if (chosen !== "") void as.removeFolder(chosen).then(() => choose(""));
  };
  return (
    <>
      <Heading
        level={3}
        flush
        title={t("privacy.folders")}
        count={formatNumber(folders.length)}
        action={t("privacy.folders.add")}
        onAction={() => void as.addFolder(t("privacy.folders.pick"))}
      />
      <Table
        aria-label={t("privacy.folders.table")}
        columns={folderColumns()}
        rows={folders}
        draw={folderRow}
        {...(chosen !== "" ? { chosen } : {})}
        onChoose={(f) => choose(f.path)}
        empty={{ title: t("privacy.folders.none") }}
      />
      <div>
        <Button size="sm" disabled={chosen === ""} onClick={remove}>
          {t("privacy.folders.remove")}
        </Button>
      </div>
    </>
  );
}

export interface SentProps {
  sent: SentSummary;
}

/** One program's count: sent to an assistant, or given to an extension, by its name (ADR 0072). */
function sentHostText(h: SentHost): string {
  if (!h.extension) return t("privacy.sent.host", { count: h.files, host: h.host });
  return t("privacy.sent.given", { count: h.files, name: x.nameById(h.host) });
}

/** What was sent to each assistant and given to each extension in the last days, and where it is kept. */
function Sent({ sent }: SentProps): JSX.Element {
  const hosts = sent.hosts.map(sentHostText);
  return (
    <div class="settings__part settings__part--ruled">
      <Heading level={2} title={t("privacy.sent")}>
        {t("privacy.sent.lead", { days: sent.days })}
      </Heading>
      <PropertyList
        items={[
          {
            label: t("privacy.sent.last", { days: sent.days }),
            value: hosts.length > 0 ? formatList(hosts) : t("privacy.sent.none"),
          },
          { label: t("privacy.sent.kept"), value: t("privacy.sent.kept.value") },
        ]}
      />
      <Requests requests={sent.requests} days={sent.days} most={sent.most} />
      <SettingRow
        title={t("privacy.fetch.switch")}
        hint={t("privacy.fetch.hint")}
        controlId="privacy-fetch"
        control={<Switch checked={set.fetchDropped()} onChange={(on) => void set.setFetchDropped(on)} />}
      />
    </div>
  );
}

export interface RequestsProps {
  requests: readonly SentRequest[];
  days: number;
  /** How many the list keeps at most. */
  most: number;
}

type RequestColumn = "when" | "what" | "host" | "got";

const requestColumns = (): readonly TableColumn<RequestColumn>[] => [
  { key: "when", label: t("privacy.requests.col.when"), width: "18ch" },
  { key: "what", label: t("privacy.requests.col.what"), width: "minmax(0, 1fr)" },
  { key: "host", label: t("privacy.requests.col.host"), width: "minmax(0, 1.4fr)", mono: true },
  { key: "got", label: t("privacy.requests.col.got"), width: "minmax(0, 1fr)" },
];

/** What a request got, in words: a failure, the version found, the catalogue, the type of a picture fetched, or the file downloaded. */
function gotText(r: SentRequest): string {
  if (r.got === "bad_reply" && r.what === "update_check") return t("privacy.requests.got.noReleaseOfApp");
  const failure = r.got === "" ? undefined : textFor(`privacy.requests.got.${r.got}`);
  if (failure) return failure;
  if (r.what === "update_check") {
    return r.got === "" ? t("privacy.requests.got.noRelease") : t("privacy.requests.got.version", { version: r.got });
  }
  if (r.what === "web_picture") return t("privacy.requests.picture", { type: r.got.toUpperCase() });
  return r.what === "catalogue" ? t("privacy.requests.got.catalogue") : r.got;
}

/** The host asked, and the one that answered after a redirect. */
const hostText = (r: SentRequest): string => (r.via ? t("privacy.requests.via", { host: r.host, via: r.via }) : r.host);

/** A request as a row: when, what, to whom, what it got. */
const requestRow = (r: SentRequest, i: number): TableRow => ({
  key: `${r.atMs}-${i}`,
  cells: [formatDateTime(r.atMs), textFor(`privacy.requests.what.${r.what}`) ?? r.what, hostText(r), gotText(r)],
  ...(r.got !== "" && textFor(`privacy.requests.got.${r.got}`) ? { tone: "warn" as const } : {}),
});

/** Every request to the internet in the last days (board 131): update checks and downloads, the models' list and files, pictures a browser dragged in as their address (board 136), newest first. */
function Requests({ requests, days, most }: RequestsProps): JSX.Element {
  const rows = requests.map((r, i) => ({ r, i }));
  return (
    <>
      <Heading level={3} flush title={t("privacy.requests")} count={formatNumber(requests.length)}>
        {t("privacy.requests.lead", { days, most: formatNumber(most) })}
      </Heading>
      <Table
        aria-label={t("privacy.requests")}
        columns={requestColumns()}
        rows={rows}
        draw={({ r, i }) => requestRow(r, i)}
        empty={{ title: t("privacy.requests.none", { days }) }}
      />
      <p class="hint">{t("privacy.measured")}</p>
    </>
  );
}
