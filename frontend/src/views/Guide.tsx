// The Guide tab (boards 139, 141 and 142): the contents or the search's
// results at the left, the article at the reading width in the middle, On
// this page and the article's facts at the right; under the medium
// breakpoint a Contents picker and the search's icon over the article. F1 on
// every screen opens it at the article for where you are (board 138, D3).
// The only markup written here is layout.

import type { JSX } from "preact";
import { handle, run } from "../commands";
import * as g from "../guide";
import { guideHere } from "../guidelinks";
import { t } from "../i18n";
import { commandFor } from "../keymap";
import { closeGuide, guideShown, openGuide } from "../tabs";
import { KeyHints, TabState, useNarrow, useWindowKey } from "../ui";
import { keyHintsOf } from "./guideKeys";
import { GuideArticle } from "./GuideArticle";
import { GuidePicker, GuideRail } from "./GuideRail";
import { GuideSide } from "./GuideSide";
import { ToolFailed, ToolTab } from "./ToolTab";
import { pressesButton, questionAsked, toolKeys } from "./takesKeys";

/** The window under this is narrow: the side columns go (board 139, D5). */
const MEDIUM = 900;

handle("guideKey", { open: () => openGuide(guideHere()) });

handle("guide", {
  find: () => g.findFocus.value++,
  back: () => g.step("back"),
  forward: () => g.step("forward"),
  previous: () => g.stepArticle(-1),
  next: () => g.stepArticle(1),
  open: () => g.openHit(),
  nextMatch: () => g.stepMatch(1),
  previousMatch: () => g.stepMatch(-1),
});

/** F1 on every screen, unless a question is asked. */
function onHelpKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || commandFor("guideKey", event) !== "open" || questionAsked()) return;
  event.preventDefault();
  run("guideKey", "open");
}

/** Escape empties the search first, and closes the tab after. */
const close = (): void => {
  if (g.hits.value !== null) g.clearSearch();
  else closeGuide();
};

/** A key of the tab: the guide's own, Ctrl+F, F3 and Escape from its search field too. */
const onKey = toolKeys({
  close,
  act: (event) => {
    if (event.key === "Escape") {
      event.preventDefault();
      close();
      return;
    }
    const command = commandFor("guide", event);
    if (command === undefined || pressesButton(event)) return;
    event.preventDefault();
    run("guide", command);
  },
  inField: (event) => {
    if (event.key === "Escape") return true;
    const command = commandFor("guide", event);
    return command === "find" || command === "nextMatch" || command === "previousMatch" || command === "open";
  },
});

/** The Guide tab while it is shown, and F1 always. */
export function Guide(): JSX.Element | null {
  useWindowKey(onHelpKey);
  return guideShown() ? <OpenGuide /> : null;
}

/** The open tab: three columns, or the picker over the article when the window is narrow. */
function OpenGuide(): JSX.Element {
  const [root, narrow] = useNarrow<HTMLDivElement>(MEDIUM);
  return (
    <ToolTab name="guide" onKey={onKey}>
      <div class="guide" ref={root}>
        {narrow ? <GuidePicker /> : <GuideRail />}
        <GuideMiddle />
        {narrow ? null : <GuideSide />}
      </div>
      <KeyHints items={keyHintsOf()} aria-label={t("guide.keys")} />
    </ToolTab>
  );
}

/** The article, or what stands in for it: a read that failed, an article this version lacks, the read under way. */
function GuideMiddle(): JSX.Element {
  if (g.failed.value) {
    return <ToolFailed title={t("guide.loadFailed")} error={g.failed.value} onRetry={() => void g.open()} />;
  }
  if (g.missing.value) {
    return (
      <div class="panel guide__article">
        <TabState state="empty" title={t("guide.missing", { version: g.contents.value?.version ?? "" })}>
          {t("guide.missing.hint")}
        </TabState>
      </div>
    );
  }
  return g.article.value ? <GuideArticle article={g.article.value} /> : <div class="panel guide__article" />;
}
