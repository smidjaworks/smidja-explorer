// The section "Data and thumbnails" of the settings (design board 7), as
// far as it is built: where the data folder is, how much it holds, and the
// button that opens it. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import * as api from "../api";
import { formatSize, t } from "../i18n";
import { Button } from "../ui";

/** The data folder: its path and size, and the way to open it. */
export function DataSection(): JSX.Element {
  const [info, setInfo] = useState<api.DataFolderInfo | null>(null);
  useEffect(() => {
    api.dataFolder().then(setInfo, () => setInfo(null));
  }, []);
  return (
    <section class="settings__section settings__section--wide">
      <h2 class="settings__heading">{t("settings.data.title")}</h2>
      <div class="settings__row">
        <span class="settings__data">
          <span>{t("settings.data.folder")}</span>
          <span class="settings__count">
            {info ? t("settings.data.where", { path: info.path, size: formatSize(info.bytes) }) : null}
          </span>
        </span>
        <Button variant="quiet" size="sm" onClick={() => void api.openDataFolder()}>
          {t("settings.data.open")}
        </Button>
      </div>
      <p class="hint">{t("settings.data.hint")}</p>
    </section>
  );
}
