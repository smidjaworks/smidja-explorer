// The last thing that went wrong, as a banner. The browser and the viewer
// both show it, each over its own content.

import type { JSX } from "preact";
import { errorText } from "../i18n";
import * as problem from "../problem";
import { Banner } from "../ui";

/** The last error, until the next navigation clears it. */
export function Problem(): JSX.Element | null {
  const err = problem.problem.value;
  if (!err) return null;
  return (
    <div class="panel notice">
      <Banner tone="danger">{errorText(err)}</Banner>
    </div>
  );
}
