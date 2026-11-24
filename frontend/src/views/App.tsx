// The whole window: the browser, and what lies over it: the viewer while a
// file is open, the settings, and the question before a delete.

import type { JSX } from "preact";
import { Browser } from "./Browser";
import { DeleteDialog } from "./DeleteDialog";
import { Settings } from "./Settings";
import { Viewer } from "./Viewer";

/** The browser, with the viewer or the settings over it, and the question before a delete over all. */
export function App(): JSX.Element {
  return (
    <>
      <Browser />
      <Viewer />
      <Settings />
      <DeleteDialog />
    </>
  );
}
