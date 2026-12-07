// Settings › Privacy, board 106: the folders and tags never sent to an
// assistant, how many files they keep back, and what was sent lately; the
// switch for fetching a picture a web browser drags in as its address, and
// the fetches (board 136). Go
// builds the rules into every call and checks each answer again; the only
// markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { NeverSend, NeverSendFolder, SentRequest, SentSummary } from "../api";
import * as as from "../assistants";
import * as set from "../settings";
import { formatDateTime, formatList, formatNumber, t, textFor } from "../i18n";
import { Button, Chip, Heading, PropertyList, Switch, Table } from "../ui";
import type { TableColumn, TableRow } from "../ui";
import { RefusedBanner } from "./RefusedBanner";
import { TagField } from "./TagField";
import { shownTagName } from "../shipped";

/** The section: read when it opens. */
export function PrivacySection(): JSX.Element {
  useEffect(() => void as.loadPrivacy(), []);
  const rules = as.rules.value;
  const sent = as.sent.value;
  return (
    <section class="settings__section">
      <Heading level={1} title={t("settings.section.privacy")}>
        {t("privacy.lead")}
      </Heading>
      <RefusedBanner title={t("assistants.refusedChange")} error={as.refused.value} onDismiss={as.dismiss} />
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

const folderRow = (f: NeverSendFolder): TableRow => ({ key: f.path, cells: [f.shown, formatNumber(f.files)] });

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

/** What was sent to each program in the last days, and where it is kept. */
function Sent({ sent }: SentProps): JSX.Element {
  const hosts = sent.hosts.map((h) => t("privacy.sent.host", { count: h.files, host: h.host }));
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
      <Requests requests={sent.requests.filter((r) => r.what !== WEB_PICTURE)} days={sent.days} />
      <Fetched requests={sent.requests.filter((r) => r.what === WEB_PICTURE)} days={sent.days} />
    </div>
  );
}

/** A picture fetched from the address a web browser dragged in (board 136): SentRequest.what. */
const WEB_PICTURE = "web_picture";

/** What a fetch got, in words: why it gave no picture, or the picture's type. */
const fetchedText = (got: string): string =>
  textFor(`toast.web.${got}`) ?? t("privacy.fetch.picture", { type: got.toUpperCase() });

/** The switch for fetching a dragged picture's address, and the newest fetch in full with how many in the last days (board 136). */
function Fetched({ requests, days }: RequestsProps): JSX.Element {
  const last = requests[0];
  return (
    <>
      <Heading level={3} flush title={t("privacy.fetch")} count={formatNumber(requests.length)} />
      <Switch
        label={t("privacy.fetch.switch")}
        checked={set.fetchDropped()}
        onChange={(on) => void set.setFetchDropped(on)}
      />
      <p class="hint">{t("privacy.fetch.hint")}</p>
      {last ? (
        <>
          <PropertyList
            items={[
              { label: t("privacy.sent.update.when"), value: formatDateTime(last.atMs) },
              { label: t("privacy.sent.update.to"), value: last.host },
              { label: t("privacy.sent.update.got"), value: fetchedText(last.got) },
            ]}
          />
          <span class="hint">{t("privacy.sent.updates.count", { count: requests.length, days })}</span>
        </>
      ) : null}
    </>
  );
}

export interface RequestsProps {
  requests: readonly SentRequest[];
  days: number;
}

/** What a request got, in words: a failure, the version found, none, or the file downloaded. */
function gotText(r: SentRequest): string {
  const failure = r.got === "" ? undefined : textFor(`privacy.sent.update.got.${r.got}`);
  if (failure) return failure;
  if (r.what === "update_download") return r.got;
  return r.got === "" ? t("privacy.sent.update.noRelease") : t("privacy.sent.update.gotVersion", { version: r.got });
}

/** The update checks and downloads (board 120, 12): the newest in full, and how many in the last days; nothing when there were none. */
function Requests({ requests, days }: RequestsProps): JSX.Element | null {
  const last = requests[0];
  if (!last) return null;
  const got = gotText(last);
  return (
    <>
      <Heading level={3} flush title={t("privacy.sent.updates")} count={formatNumber(requests.length)} />
      <PropertyList
        items={[
          { label: t("privacy.sent.update.when"), value: formatDateTime(last.atMs) },
          { label: t("privacy.sent.update.to"), value: t("privacy.sent.update.toValue", { host: last.host }) },
          {
            label: t("privacy.sent.update.what"),
            value:
              last.what === "update_download"
                ? t("privacy.sent.update.what.download")
                : t("privacy.sent.update.what.check"),
          },
          { label: t("privacy.sent.update.got"), value: got },
        ]}
      />
      <span class="hint">{t("privacy.sent.updates.count", { count: requests.length, days })}</span>
    </>
  );
}
