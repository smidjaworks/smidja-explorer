// Browse › an extension's page (board 208): what it does (its README,
// read apart, or the list's about line), its level and its publisher's,
// Install (or how it stands here) with the download in its place (board
// 209), what it asks for, who signed it, what was checked, what it needs
// and its versions with their release notes. Read again whenever the installed list changes, so it
// says Installed after the review. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { MarketItemDetails } from "../api";
import * as x from "../extensions";
import { formatList, formatSize, t } from "../i18n";
import * as m from "../market";
import { dropFailed, failed, install, installing, isInstalling } from "../marketinstall";
import { idOf, listingState, trustLevel } from "../marketstate";
import {
  Banner,
  Button,
  ExtensionIcon,
  Heading,
  InlineError,
  isIconName,
  MenuButton,
  PermissionList,
  PropertyList,
  Status,
  TabState,
  TrustMark,
} from "../ui";
import { askedGroups, permissionWords, runtimeName } from "./extensionText";
import { MarkdownText } from "./MarkdownText";
import { MarketDownload, MarketDownloadFailed } from "./MarketParts";
import { MarketVersions } from "./MarketVersions";
import { aboutOf, checkFacts, levelText, levelWord, titleOf } from "./marketText";
import { RefusedBanner } from "./RefusedBanner";

export interface MarketItemPageProps {
  source: string;
  name: string;
}

/** The page of one listed extension; read again when the installed list changes. */
export function MarketItemPage({ source, name }: MarketItemPageProps): JSX.Element {
  const i = m.item.value;
  const installed = x.list.value;
  useEffect(() => {
    if (m.item.value !== null) void m.reloadItem(source, name);
  }, [installed, source, name]);
  useEffect(() => dropFailed, [source, name]);
  return (
    <div class="settings__part market__page">
      <div>
        <Button variant="plain" size="sm" icon="arrow-left" onClick={() => void m.backToList()}>
          {t("market.segment.browse")}
        </Button>
      </div>
      <RefusedBanner title={t("market.refused")} error={m.refused.value} onDismiss={m.dismiss} />
      {i === null ? <TabState state="loading" title={t("market.item.reading")} /> : <ItemBody i={i} />}
    </div>
  );
}

export interface ItemProps {
  i: MarketItemDetails;
}

/** The head, then the two columns. */
function ItemBody({ i }: ItemProps): JSX.Element {
  return (
    <>
      <ItemHead i={i} />
      {i.installed !== "" && i.from !== i.source ? (
        <Banner tone="warn">{t("market.item.elsewhere", { name: titleOf(i) })}</Banner>
      ) : null}
      {i.belowLevel && listingState(i) !== "installed" ? <BelowLevelBanner i={i} /> : null}
      <div class="market__columns">
        <div class="settings__part">
          <Heading level={2} title={t("market.item.about")} />
          <ItemAbout i={i} />
          <Heading level={2} title={t("market.item.asks")}>
            {t("market.item.asks.lead")}
          </Heading>
          <PermissionList
            groups={askedGroups(i.permissions)}
            words={permissionWords()}
            readOnly
            aria-label={t("market.item.asks.label", { name: titleOf(i) })}
          />
        </div>
        <div class="settings__part">
          <Heading level={2} title={t("market.item.signed")} />
          <PropertyList items={signedFacts(i)} />
          <ItemChecks i={i} />
          <Heading level={2} title={t("market.item.needs")} />
          <PropertyList items={needsFacts(i)} />
          {i.repository !== "" ? (
            <div>
              <Button variant="plain" size="sm" icon="external" onClick={() => void x.openPage(i.repository)}>
                {t("market.item.code")}
              </Button>
            </div>
          ) : null}
          <MarketVersions i={i} />
        </div>
      </div>
    </>
  );
}

/** About: the README once read, the list's about line before it, when there is none, or with Try again when it failed. */
function ItemAbout({ i }: ItemProps): JSX.Element {
  const r = m.readme.value;
  if (r.kind === "text") return <MarkdownText markdown={r.text} />;
  return (
    <>
      <p>{aboutOf(i)}</p>
      {r.kind === "failed" ? (
        <InlineError
          action={t("market.item.readme.retry")}
          onAction={() => void m.loadReadme(i.source, i.name, i.version)}
        >
          {t("market.item.readme.failed")}
        </InlineError>
      ) : null}
    </>
  );
}

/** What was checked before this version was listed, and who ran each check; the ids this app does not know are passed over. */
function ItemChecks({ i }: ItemProps): JSX.Element {
  const items = checkFacts(i.checks, i.sourceName);
  return (
    <>
      <Heading level={2} title={t("market.item.checks")}>
        {t("market.item.checks.lead")}
      </Heading>
      {items.length > 0 ? <PropertyList items={items} /> : <p class="hint">{t("market.item.checks.none")}</p>}
    </>
  );
}

/** The marks of the head: the version's level, and the publisher's when the marketplace verified it. */
function ItemMarks({ i }: ItemProps): JSX.Element {
  const level = levelText(i.level, i);
  const verified = level.level === "reviewed" && i.identities.length > 0;
  return (
    <div class="extensions__marks">
      <TrustMark
        level={level.level}
        label={level.label}
        title={level.title}
        detail={level.detail}
        mono={level.level === "signed"}
      />
      {verified ? (
        <TrustMark
          level="verified"
          label={t("ext.trust.verified")}
          title={t("ext.trust.verified.line")}
          detail={i.publisher.name}
        />
      ) : null}
    </div>
  );
}

/** The mark, the title with its publisher and version, what it does, the marks; Install or how it stands, at the end. */
function ItemHead({ i }: ItemProps): JSX.Element {
  return (
    <div class="market__head">
      <ExtensionIcon {...(isIconName(i.icon) ? { name: i.icon } : {})} size={48} />
      <div class="market__title">
        <Heading
          level={1}
          title={titleOf(i)}
          meta={t("market.item.meta", { publisher: i.publisher.name, version: i.version })}
        />
        <ItemMarks i={i} />
      </div>
      <ItemAction i={i} />
    </div>
  );
}

/** Below the least level (board 209): Install is off, and the setting a press away. */
function BelowLevelBanner({ i }: ItemProps): JSX.Element {
  return (
    <Banner tone="warn" action={t("market.level.openSetting")} onAction={() => m.openLevelSetting()}>
      {t("market.level.below", {
        name: titleOf(i),
        version: i.version,
        level: levelWord(i.level),
        least: levelWord(x.list.value?.minLevel ?? "any"),
      })}
    </Banner>
  );
}

/** Install, Update, Installed, or what it needs; the download in its place while it runs, and where it stopped short (board 209). */
function ItemAction({ i }: ItemProps): JSX.Element {
  const d = installing.value;
  const f = failed.value;
  const name = `${i.name} ${i.version}`;
  if (d !== null && isInstalling(i.source, i.name)) {
    return (
      <div class="market__action">
        <MarketDownload name={name} size={i.size} got={d.got} />
      </div>
    );
  }
  if (f !== null && f.source === i.source && f.name === i.name) {
    return (
      <div class="market__action">
        <MarketDownloadFailed name={name} f={{ ...f, size: i.size }} />
      </div>
    );
  }
  return <div class="market__action">{actionOf(i)}</div>;
}

/** What the head's end holds by how it stands here. */
function actionOf(i: MarketItemDetails): JSX.Element {
  const state = listingState(i);
  if (state === "installed") {
    return (
      <>
        <Status tone="ok" detail={t("market.item.installedFrom", { version: i.installed, source: i.sourceName })}>
          {t("market.card.installed")}
        </Status>
        <Button onClick={() => m.openInstalled(idOf(i))}>{t("market.item.openInstalled")}</Button>
      </>
    );
  }
  if (!i.fits) {
    return (
      <Status tone="warn" detail={t("market.item.needsApp.detail")}>
        {t("market.item.needsApp", { requires: i.requires })}
      </Status>
    );
  }
  const update = state === "update";
  return (
    <>
      <Button variant="primary" icon="download" disabled={i.belowLevel} onClick={() => void install(i.source, i.name)}>
        {t(update ? "market.item.update" : "market.item.install", { version: i.version })}
      </Button>
      <span class="hint">{t("market.item.size", { size: formatSize(i.size) })}</span>
      <FromMenu i={i} />
    </>
  );
}

/** From: the other sources listing the same extension, from Browse's list; nothing when it is listed once. */
function FromMenu({ i }: ItemProps): JSX.Element | null {
  const others = (m.items.value ?? []).filter((o) => o.name === i.name);
  if (others.length < 2) return null;
  return (
    <MenuButton
      size="sm"
      align="end"
      label={t("market.from")}
      value={i.sourceName}
      items={others.map((o) => ({
        value: o.source,
        label: o.sourceName,
        checked: o.source === i.source,
        hint: t("market.item.fromHint", { version: o.version, level: t(`ext.trust.${trustLevel(o.level)}`) }),
      }))}
      onSelect={(source) => void m.openItem(source, i.name)}
    />
  );
}

/** Who signed it: the publisher, what it proved, its key, and who lists it. */
function signedFacts(i: MarketItemDetails): { label: string; value: string; mono?: boolean }[] {
  return [
    {
      label: t("market.item.publisher"),
      value: t("market.item.publisher.value", { name: i.publisher.name, id: i.publisher.id }),
    },
    ...(i.identities.length > 0 ? [{ label: t("market.item.proved"), value: formatList(i.identities) }] : []),
    { label: t("market.fact.key"), value: i.key, mono: true },
    {
      label: t("market.item.listedBy"),
      value: t(i.sourceKind === "marketplace" ? "market.item.listedBy.marketplace" : "market.item.listedBy.static", {
        source: i.sourceName,
      }),
    },
  ];
}

/** What it needs: its runtime, the hosts it declares, the app's version, its licence, its source code. */
function needsFacts(i: MarketItemDetails): { label: string; value: string; mono?: boolean }[] {
  return [
    ...(i.runtime !== "" ? [{ label: t("market.item.runtime"), value: runtimeName(i.runtime) }] : []),
    { label: t("market.item.hosts"), value: i.hosts.length > 0 ? formatList(i.hosts) : t("market.item.hosts.none") },
    ...(i.requires !== "" ? [{ label: t("market.item.app"), value: i.requires, mono: true }] : []),
    ...(i.license !== "" ? [{ label: t("market.item.licence"), value: i.license }] : []),
    ...(i.repository !== "" ? [{ label: t("market.item.repository"), value: i.repository, mono: true }] : []),
  ];
}
