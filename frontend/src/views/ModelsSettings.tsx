// Settings › Models (board 45): where the models and the GPU pack go, the
// default beside the app, changing the folder (which moves them), showing
// it in Explorer, what is kept inside, and the way to the Models tab. The
// only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import { t } from "../i18n";
import * as models from "../models";
import * as folder from "../modelsfolder";
import { openModels } from "../tabs";
import { Button, PropertyList, Heading } from "../ui";
import { FolderBanner, FolderNotes, MoveDialog } from "./ModelBanners";
import { usageText } from "./Models";

/** The section: the folder, what it holds, and Open Models. */
export function ModelsSection(): JSX.Element {
  useEffect(() => void models.load(), []);
  const st = models.state.value;
  const f = st?.folder;
  return (
    <section class="settings__section settings__section--wide">
      <Heading level={1} title={t("settings.section.models")} />
      <p class="hint">{t("models.settings.lead")}</p>
      <FolderBanner />
      <FolderNotes />
      <div class="models__folder">
        <span class="models__folder-text">
          <span class="models__card-title">{t("models.card.folder")}</span>
          <span class="ap-mono">{f?.path || t("models.folder.none")}</span>
          <span class="hint">
            {st ? (f?.default ? t("models.settings.default", { usage: usageText(st) }) : usageText(st)) : ""}
          </span>
        </span>
        <Button size="sm" onClick={() => void folder.choose(t("models.folder.pick"))}>
          {t("models.folder.change")}
        </Button>
        <Button size="sm" variant="plain" onClick={() => void folder.reveal()}>
          {t("models.folder.reveal")}
        </Button>
      </div>
      <p class="hint">{t("models.settings.copy")}</p>
      <PropertyList
        items={[
          { label: t("models.settings.inside.models"), value: t("models.settings.inside.modelsText") },
          { label: t("models.settings.inside.runtime"), value: t("models.settings.inside.runtimeText") },
        ]}
      />
      <div class="settings__row">
        <span class="models__folder-text">
          <span>{t("models.settings.open.title")}</span>
          <span class="hint">{t("models.settings.open.body")}</span>
        </span>
        <Button size="sm" onClick={openModels}>
          {t("models.settings.open")}
        </Button>
      </div>
      <MoveDialog />
    </section>
  );
}
