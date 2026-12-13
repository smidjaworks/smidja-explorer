// The screens that open in a tab, loaded for their effect: each registers
// with tabs.ts what its tab does (`screen`), and the viewer how it closes
// (`over`). tabs.ts imports no screen, so this is where they are loaded
// before a tab opens: app.tsx imports it, and so does a test that opens a
// tool's tab without drawing its view. A new screen with a tab is added
// here; tabs.test.ts fails when a kind of tab has no screen.

import "./batchlist";
import "./descriptionstab";
import "./duplicates";
import "./extensionsview";
import "./faceview";
import "./filelogview";
import "./guide";
import "./lookalikes";
import "./queuenav";
import "./review";
import "./seqlist";
import "./similar";
import "./tagmanager";
import "./tagmatch";
import "./viewer";
