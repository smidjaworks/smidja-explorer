// The line of an empty view while NSFW files are hidden (board 233): what
// is not here may be hidden, and the button that shows it. Every view's
// empty state has it first, before its own words; nothing while they show.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as hiding from "../nsfwhiding";
import { shown } from "../nsfwshown";
import { Button } from "../ui";

/** "NSFW files are hidden." and Show them; nothing while they are shown. */
export function NsfwHidden(): JSX.Element | null {
  if (shown()) return null;
  return (
    <span class="nsfw-line">
      <span>{t("nsfw.hidden.line")}</span>
      <Button size="xs" onClick={hiding.show}>
        {t("nsfw.hidden.show")}
      </Button>
    </span>
  );
}
