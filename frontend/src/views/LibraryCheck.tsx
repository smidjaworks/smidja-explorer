// "Check the library" in Settings › About and diagnostics (design board 44,
// 7): the full check of library.db on request, as a job with progress, and
// what the last check said. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { LibraryHealth } from "../api";
import { errorText, formatPercent, formatShortDateTime, t } from "../i18n";
import * as integrity from "../integrity";
import { Banner, Button, Progress, Status } from "../ui";

/** The card: what the check is, the last result, the button, and the bar while it runs. */
export function LibraryCheckCard(): JSX.Element {
  useEffect(() => {
    void integrity.load();
    return integrity.stopFollowing;
  }, []);
  const h = integrity.health.value;
  const failed = integrity.failed.value;
  return (
    <div class="about__card">
      <div class="about__check">
        <div class="about__check-text">
          <span>{t("about.check.title")}</span>
          <span class="hint">{t("about.check.hint")}</span>
          {h ? <LastResult health={h} /> : null}
        </div>
        <Button size="sm" disabled={!h || h.running} onClick={() => void integrity.checkNow()}>
          {t("about.check.now")}
        </Button>
      </div>
      {h?.running ? (
        <Progress
          value={integrity.share(h) * 100}
          label={t("about.check.running", { percent: formatPercent(integrity.share(h)) })}
        />
      ) : null}
      {failed ? <Banner tone="warn">{errorText(failed)}</Banner> : null}
    </div>
  );
}

export interface LastResultProps {
  health: LibraryHealth;
}

/** What the last check said, and when. */
function LastResult({ health }: LastResultProps): JSX.Element {
  const last = integrity.lastCheck(health);
  if (last.kind === "never") return <Status tone="idle">{t("about.check.never")}</Status>;
  const when = formatShortDateTime(last.atMs);
  return (
    <span class="about__check-last">
      {last.kind === "ok" ? (
        <Status tone="ok">{t("about.check.ok")}</Status>
      ) : (
        <Status tone="danger">{t("about.check.damaged")}</Status>
      )}
      <span class="about__value about__value--mono">
        {last.check === "full" ? t("about.check.full", { when }) : t("about.check.quick", { when })}
      </span>
    </span>
  );
}
