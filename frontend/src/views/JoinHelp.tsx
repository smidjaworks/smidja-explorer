// When to merge two tags and when to add an other name (board 49): one
// line under the actions, always shown, and the Disclosure "Merge or other
// name?", which explains both with an example. It is closed at first and
// stays as the owner last left it, in the tag manager and in Review alike.
// The only markup written here is layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as meta from "../metadata";
import { Disclosure, Heading, PropertyList } from "../ui";

export interface JoinHelpProps {
  /** The line that says when to use which, in the words of the place. */
  hint: string;
}

export interface JoinPartProps {
  title: string;
  body: string;
  before: string;
  after: string;
}

/** One of the two ways: what it does, and an example before and after. */
function JoinPart({ title, body, before, after }: JoinPartProps): JSX.Element {
  const example = [
    { label: t("tagman.join.before"), value: before },
    { label: t("tagman.join.after"), value: after },
  ];
  return (
    <div class="join-help__part">
      <Heading level={3} flush title={title} />
      <span>{body}</span>
      <PropertyList items={example} />
    </div>
  );
}

/** The line, and "Merge or other name?" with both ways side by side. */
export function JoinHelp({ hint }: JoinHelpProps): JSX.Element {
  return (
    <div class="join-help">
      <span class="hint">{hint}</span>
      <Disclosure
        title={t("tagman.join.title")}
        summary={t("tagman.join.summary")}
        open={meta.panel.value.mergeHelp}
        onToggle={(open) => meta.setOpen("mergeHelp", open)}
      >
        <div class="join-help__parts">
          <JoinPart
            title={t("tagman.join.merge")}
            body={t("tagman.join.mergeBody")}
            before={t("tagman.join.mergeBefore")}
            after={t("tagman.join.mergeAfter")}
          />
          <JoinPart
            title={t("tagman.join.alias")}
            body={t("tagman.join.aliasBody")}
            before={t("tagman.join.aliasBefore")}
            after={t("tagman.join.aliasAfter")}
          />
        </div>
      </Disclosure>
    </div>
  );
}
