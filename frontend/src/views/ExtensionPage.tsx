// An extension's page in Settings › Extensions (board 191): the head with
// its switch and Remove, the notice of a state that needs the owner (board
// 193), Overview, Permissions and scope, Activity (its latest calls) and
// Check (Test, board 194). The only markup written here is layout.

import type { JSX } from "preact";
import type { Extension } from "../api";
import * as x from "../extensions";
import { formatDateTime, t } from "../i18n";
import { Button, ExtensionIcon, Facts, Heading, PermissionList, Switch } from "../ui";
import type { FactItem } from "../ui";
import { ExtensionActivity, ExtensionCheck } from "./ExtensionActivity";
import {
  Contacts,
  ExtensionStatus,
  ExtensionTrust,
  iconOf,
  WhatItStarts,
  type ExtensionPartProps,
} from "./ExtensionParts";
import { ExtensionBackground } from "./ExtensionBackground";
import { ExtensionScope } from "./ExtensionScope";
import { ExtensionSettingsPlace } from "./ExtensionSettingsPlace";
import { ExtensionStateBanner } from "./ExtensionStateBanner";
import { ExtensionVersion } from "./ExtensionVersions";
import { FOLD_AT, permissionGroups, permissionSummary, permissionWords } from "./extensionText";
import { RefusedBanner } from "./RefusedBanner";

export interface ExtensionPageProps {
  e: Extension;
}

/** The page of one extension, in place of the list. */
export function ExtensionPage({ e }: ExtensionPageProps): JSX.Element {
  return (
    <>
      <Button variant="plain" size="sm" icon="arrow-left" onClick={() => void x.back()}>
        {t("ext.back")}
      </Button>
      <PageHead e={e} />
      <div class="extensions__marks">
        <ExtensionTrust e={e} />
        <ExtensionStatus e={e} />
      </div>
      <RefusedBanner title={t("ext.refused")} error={x.refused.value} onDismiss={x.dismiss} />
      <ExtensionStateBanner e={e} />
      <Overview e={e} />
      <Permissions e={e} />
      <ExtensionSettingsPlace e={e} />
      <ExtensionVersion e={e} />
      <ExtensionActivity e={e} />
      <ExtensionCheck e={e} />
    </>
  );
}

/** The head: the mark at 32 px, the name with its version and form, the switch On, Remove…. */
function PageHead({ e }: ExtensionPartProps): JSX.Element {
  const allOn = x.allOn.value;
  return (
    <div class="extensions__head">
      <ExtensionIcon name={iconOf(e)} size={32} />
      <Heading level={1} title={x.nameOf(e)} meta={sourceMeta(e)} />
      <Switch
        label={t("ext.on")}
        checked={e.on}
        disabled={!allOn || e.off === "revoked"}
        onChange={(on) => void x.switchOne(e.id, on)}
      />
      <Button size="sm" onClick={() => x.startRemove(e.id)}>
        {t("ext.remove")}
      </Button>
    </div>
  );
}

/** Its form as one of the three words: a folder, a file unpacked, an address. */
/** Where it came from, with its version: the market source by name, else a folder, a file or an address. */
const sourceMeta = (e: Extension): string =>
  e.source !== "" && e.sourceName !== ""
    ? t("ext.source.market", { source: e.sourceName, version: e.version })
    : t(`ext.source.${formOf(e)}`, { version: e.version });

const formOf = (e: Extension): "folder" | "archive" | "address" =>
  e.form === "address" ? "address" : e.form === "archive" ? "archive" : "folder";

/** Where it is, the services it names, its homepage and when it was added and last answered. */
function overviewFacts(e: Extension): FactItem[] {
  const where = e.form === "address" ? e.address : e.path;
  const out: FactItem[] = [{ label: t(`ext.fact.where.${formOf(e)}`), value: where === "" ? "—" : where }];
  out.push({
    label: t("ext.fact.contacts"),
    value: <Contacts e={e} />,
    note: t("ext.fact.contactsNote"),
  });
  if (e.homepage !== "") out.push({ label: t("ext.fact.homepage"), value: e.homepage });
  out.push({ label: t("ext.fact.added"), value: formatDateTime(e.addedMs) });
  out.push({ label: t("ext.fact.seen"), value: e.seenMs > 0 ? formatDateTime(e.seenMs) : t("ext.fact.seenNever") });
  return out;
}

/** Overview: what it is, and its facts. */
function Overview({ e }: ExtensionPartProps): JSX.Element {
  return (
    <div class="settings__part">
      <Heading level={2} title={t("ext.overview")}>
        {x.ownText(e.about)}
      </Heading>
      <Facts items={overviewFacts(e)} columns={4} />
    </div>
  );
}

/** Permissions and scope: what it is given, editable (each change a Grant), which files it may see, and its background line; only read while it awaits the review, which the notice above opens. */
function Permissions({ e }: ExtensionPartProps): JSX.Element {
  const locked = x.awaitsReview(e);
  const granted = x.grantedNow(e);
  return (
    <div class="settings__part settings__part--ruled">
      <Heading level={2} title={t("ext.permissions")}>
        {t("ext.permissions.lead")}
      </Heading>
      <PermissionList
        groups={permissionGroups(e, granted)}
        words={permissionWords()}
        foldAt={FOLD_AT}
        {...permissionSummary(e, granted)}
        findLabel={t("ext.perm.find")}
        aria-label={t("ext.permissions.label", { name: x.nameOf(e) })}
        readOnly={locked}
        {...(locked ? {} : { onChange: (name: string, on: boolean) => void x.grantOne(e, name, on) })}
      />
      <ExtensionScope e={e} />
      <ExtensionBackground e={e} />
      <WhatItStarts run={e.run} />
    </div>
  );
}
