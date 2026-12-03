// The licences on the page "About and diagnostics" (board UiAbout): each
// part of the build that others made, with its version and licence, and the
// licence's text when its row is opened. The list comes from licences.ts;
// the only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { LicensedPart, Licences } from "../api";
import { t } from "../i18n";
import * as lic from "../licences";
import { Heading, TabState } from "../ui";
import { TabFailed } from "./ToolTab";
import { DownloadedLicences } from "./DownloadedLicences";

/** The card: a line on the app's own licence, then the components by part. */
export function LicencesCard(): JSX.Element {
  useEffect(() => void lic.load(), []);
  const list = lic.licences.value;
  const failed = lic.failed.value;
  return (
    <div class="about__card">
      <Heading title={t("about.licences")} />
      <p class="hint">{t("about.licences.hint")}</p>
      {failed ? <TabFailed title={t("about.licences.failed")} error={failed} onRetry={() => void lic.load()} /> : null}
      {list ? (
        lic.groups(list).map((g) => <LicenceGroup key={g.part} group={g} list={list} />)
      ) : failed ? null : (
        <TabState title={t("about.licences.loading")} />
      )}
      <DownloadedLicences />
    </div>
  );
}

export interface LicenceGroupProps {
  group: lic.LicenceGroup;
  list: Licences;
}

/** One part of the program: its heading and its components. */
function LicenceGroup({ group, list }: LicenceGroupProps): JSX.Element {
  return (
    <section class="licences__group" aria-label={group.title}>
      <Heading level={3} flush title={group.title} />
      {group.items.map((p) => (
        <LicenceRow key={`${p.name} ${p.version}`} item={p} text={lic.textOf(list, p)} />
      ))}
    </section>
  );
}

export interface LicenceRowProps {
  item: LicensedPart;
  text: string;
}

/** One component: its name, version and licence; opened, the licence's text. */
function LicenceRow({ item, text }: LicenceRowProps): JSX.Element {
  return (
    <details class="licences__row">
      <summary class="licences__summary">
        <span class="licences__name">{item.name}</span>
        <span class="about__value--mono">{item.version}</span>
        <span class="licences__licence">{item.licence}</span>
      </summary>
      <pre class="licences__text">{text}</pre>
    </details>
  );
}
