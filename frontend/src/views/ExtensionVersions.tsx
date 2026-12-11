// An extension's versions (board 192): the update review of a package of
// one installed (only what changed), Go back's question, and the Version
// part of its page with the update waiting. The only markup written here
// is layout.

import type { JSX } from "preact";
import type { Extension, ExtensionReview } from "../api";
import * as x from "../extensions";
import { groupedKey } from "../extensionstate";
import * as v from "../extensionupdates";
import type { BackDialog, UpdateDialog } from "../extensionupdates";
import { formatList, t } from "../i18n";
import { Banner, Button, Dialog, Facts, Heading, PermissionList, Status } from "../ui";
import type { FactItem } from "../ui";
import { openLevelSetting } from "../market";
import { FOLD_AT, newPermissionGroups, newPermissionSummary, permissionWords, underAsks } from "./extensionText";
import { levelWord } from "./marketText";
import { MarketCameFrom, MarketChecks, sourceNameOf } from "./MarketReviewParts";

/** The dialog of a version open, if any. */
export function VersionDialogs(): JSX.Element | null {
  const d = v.versionDialog.value;
  if (d === null) return null;
  return d.kind === "update" ? <UpdateDialogView d={d} /> : <BackDialogView d={d} />;
}

export interface UpdateDialogViewProps {
  d: UpdateDialog;
}

/** The case's line: older, the same version or versions that do not compare; nothing for a plain update. */
function CaseBanner({ r }: ReviewPartProps): JSX.Element | null {
  switch (r.case) {
    case "older":
      return <Banner tone="warn">{t("ext.update.older", { installed: r.installed })}</Banner>;
    case "same":
      return <Banner>{t("ext.update.same", { version: r.version })}</Banner>;
    case "replace":
      return <Banner>{t("ext.update.replace", { installed: r.installed, version: r.version })}</Banner>;
    default:
      return null;
  }
}

export interface ReviewPartProps {
  r: ExtensionReview;
}

/** Who signed it, against the key remembered. */
function KeyLine({ r }: ReviewPartProps): JSX.Element {
  if (r.signer === "") return <Status tone="warn">{t("ext.update.key.none")}</Status>;
  if (r.newKeyOf !== "") return <Status tone="ok">{t("market.all.newKey", { publisher: r.newKeyOf })}</Status>;
  if (r.before === "") return <Status tone="ok">{t("ext.update.key.first", { signer: groupedKey(r.signer) })}</Status>;
  return <Status tone="ok">{t("ext.update.key.same")}</Status>;
}

/** Below the least level to install (board 211): said, Update not offered, and the setting a press away. */
function BelowLevel({ r }: ReviewPartProps): JSX.Element | null {
  if (r.minLevel === "") return null;
  return (
    <Banner
      tone="warn"
      action={t("market.level.openSetting")}
      onAction={() => {
        v.cancelUpdate();
        openLevelSetting();
      }}
    >
      {t("market.level.belowFile", {
        name: x.ownText(r.name, r.id),
        version: r.version,
        level: levelWord(r.level),
        least: levelWord(r.minLevel),
      })}
    </Banner>
  );
}

/** The services it names anew, and its commands new; one line each when nothing is new. */
function NewParts({ r }: ReviewPartProps): JSX.Element {
  const hosts = r.newSourceHosts ? [...r.newHosts, t("ext.contacts.sourceSites")] : r.newHosts;
  return (
    <>
      <Heading level={3} flush title={t("ext.review.contacts")} />
      <p>{hosts.length > 0 ? t("ext.update.hostsNew", { hosts: formatList(hosts) }) : t("ext.update.hostsSame")}</p>
      {r.newCommands.length > 0 ? (
        <p>
          {t("ext.update.commandsNew", {
            commands: formatList(r.newCommands.map((c) => x.sentText(c.label, c.id))),
          })}
        </p>
      ) : null}
      <p>{t(r.runChanged ? "ext.update.runChanged" : "ext.update.runSame")}</p>
      {r.iconFallback ? <p class="hint">{t("ext.update.iconFallback")}</p> : null}
    </>
  );
}

/** The update review (board 192, 1): only what changed; Cancel keeps the update waiting. */
function UpdateDialogView({ d }: UpdateDialogViewProps): JSX.Element {
  const r = d.review;
  const name = x.ownText(r.name, r.id);
  return (
    <Dialog
      title={t("ext.update.title", { name, version: r.version })}
      confirm={t("ext.update.confirm")}
      confirmDisabled={d.busy || r.minLevel !== ""}
      cancel={t("ext.cancel")}
      width={820}
      onConfirm={() => void v.confirmUpdate()}
      onCancel={v.cancelUpdate}
    >
      <UpdateLead d={d} />
      <CaseBanner r={r} />
      <BelowLevel r={r} />
      <KeyLine r={r} />
      <Heading level={3} flush title={t("ext.review.asks")} />
      {r.newPermissions.length > 0 ? (
        <PermissionList
          groups={underAsks(newPermissionGroups(r.newPermissions, d.ticked))}
          words={permissionWords()}
          foldAt={FOLD_AT}
          {...newPermissionSummary(r.newPermissions, d.ticked)}
          findLabel={t("ext.perm.find")}
          aria-label={t("ext.review.asksLabel", { name })}
          onChange={v.tickUpdate}
        />
      ) : (
        <p>{t("ext.update.permsSame", { installed: r.installed })}</p>
      )}
      <NewParts r={r} />
      {d.market !== null ? <MarketOrigin d={d} source={d.market.source} /> : null}
    </Dialog>
  );
}

/** The review's first line: the file it was read from, or for a download the version installed alone; where it came from follows below. */
function UpdateLead({ d }: UpdateDialogViewProps): JSX.Element {
  const r = d.review;
  if (d.market !== null) return <p>{t("ext.update.leadMarket", { installed: r.installed })}</p>;
  return <p>{t("ext.update.lead", { file: r.file, installed: r.installed })}</p>;
}

export interface MarketOriginProps extends UpdateDialogViewProps {
  source: string;
}

/** Where an update from a source was downloaded from, and what was checked before it was listed (boards 209, 210). */
function MarketOrigin({ d, source }: MarketOriginProps): JSX.Element {
  return (
    <>
      <MarketCameFrom source={source} signer={d.review.signer} />
      <MarketChecks checks={d.review.checks} sourceName={sourceNameOf(source)} level={3} />
    </>
  );
}

export interface BackDialogViewProps {
  d: BackDialog;
}

/** Go back (board 192): the version kept comes back; the one in use is kept in its place. */
function BackDialogView({ d }: BackDialogViewProps): JSX.Element {
  return (
    <Dialog
      title={t("ext.goBack.title", { version: d.to })}
      confirm={t("ext.goBack.confirm")}
      cancel={t("ext.cancel")}
      onConfirm={() => void v.confirmBack()}
      onCancel={v.closeVersionDialog}
    >
      <p>{t("ext.goBack.lead", { name: d.name, from: d.from, to: d.to })}</p>
    </Dialog>
  );
}

export interface ExtensionVersionProps {
  e: Extension;
}

/** The version's facts: in use, the one kept, the folder. */
function versionFacts(e: Extension): FactItem[] {
  return [
    { label: t("ext.version.installed"), value: e.version, mono: true },
    { label: t("ext.version.previous"), value: e.previous === "" ? t("ext.version.none") : e.previous, mono: true },
    { label: t("ext.version.folder"), value: e.path, mono: true },
  ];
}

/** The update waiting on the page (board 192): Review and Forget. */
function Waiting({ e }: ExtensionVersionProps): JSX.Element | null {
  if (e.waiting === "") return null;
  return (
    <Banner
      tone="warn"
      title={t("ext.update.waiting.title", { version: e.waiting })}
      action={t("ext.update.review")}
      primary
      onAction={() => void v.reviewWaiting(e.id)}
    >
      {t("ext.update.waiting", { version: e.version })}
    </Banner>
  );
}

/** The Version part of a package's page (board 192, 2): the facts, the update waiting, Go back. */
export function ExtensionVersion({ e }: ExtensionVersionProps): JSX.Element | null {
  if (e.form !== "archive") return null;
  const name = x.nameOf(e);
  return (
    <div class="settings__part settings__part--ruled">
      <Heading level={2} title={t("ext.version")}>
        {t("ext.version.lead")}
      </Heading>
      <Waiting e={e} />
      <Facts items={versionFacts(e)} columns={3} />
      <div class="extensions__marks">
        {e.previous !== "" ? (
          <Button size="sm" onClick={() => v.startBack(e.id, name, e.version, e.previous)}>
            {t("ext.goBack.button", { version: e.previous })}
          </Button>
        ) : null}
        {e.waiting !== "" ? (
          <Button size="sm" variant="plain" onClick={() => void v.forgetUpdate(e.id)}>
            {t("ext.update.forget", { version: e.waiting })}
          </Button>
        ) : null}
      </div>
    </div>
  );
}
