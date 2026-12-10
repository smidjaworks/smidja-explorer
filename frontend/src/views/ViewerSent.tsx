// The part Sent of the viewer's panel (boards 106 and 196, D5): only when
// something of the file was sent to an assistant or given to an extension;
// folded at first; one row per call, newest first: which program, when, and
// what. A row of an extension says what it was given, by its name.

import type { JSX } from "preact";
import { byId, nameOf } from "../extensions";
import { t } from "../i18n";
import { Disclosure, PropertyList } from "../ui";
import { sentTo } from "../viewer";
import { partsText } from "./assistantText";
import { whenText } from "./stepText";

export interface ViewerSentProps {
  /** The file shown: a list read for another file is not drawn. */
  id: number;
}

/** What assistants were sent of the file, or nothing when nothing was. */
export function ViewerSent({ id }: ViewerSentProps): JSX.Element | null {
  const sent = sentTo.value;
  if (sent === null || sent.file !== id || sent.lines.length === 0) return null;
  const items = sent.lines.map((line) => {
    const parts = partsText(line.what ?? []);
    const ext = line.extension ? byId(line.host) : undefined;
    const host = ext === undefined ? line.host : nameOf(ext);
    return {
      label: t("viewer.sent.when", { host, when: whenText(line.atMs) }),
      value: line.extension ? t("viewer.sent.given", { name: host, parts }) : t("viewer.sent.what", { parts }),
    };
  });
  return (
    <Disclosure
      title={t("viewer.sent")}
      summary={t("viewer.sent.times", { count: sent.lines.length })}
      defaultOpen={false}
    >
      <PropertyList items={items} />
    </Disclosure>
  );
}
