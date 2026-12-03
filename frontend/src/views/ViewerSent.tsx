// The part "Sent to assistants" of the viewer's panel (board 106): only when
// something of the file was sent; folded at first; one row per call, newest
// first: which program, when, and what.

import type { JSX } from "preact";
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
  const items = sent.lines.map((line) => ({
    label: t("viewer.sent.when", { host: line.host, when: whenText(line.atMs) }),
    value: t("viewer.sent.what", { parts: partsText(line.what ?? []) }),
  }));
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
