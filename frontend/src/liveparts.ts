// The modules that are kept up to date with Go, loaded for their effect:
// each registers with live.ts what it starts, how it listens and how it
// reads again after a missed event. app.tsx imports this, so every one of them is
// registered before the list is walked. A new module with a `listen` is
// added here; live.test.ts fails when one is not registered.

import "./animations";
import "./batchlist";
import "./clipboard";
import "./collections";
import "./copies";
import "./copyup";
import "./datafolder";
import "./describing";
import "./faces";
import "./faceview";
import "./descriptionslook";
import "./descriptionstab";
import "./duplicates";
import "./exchange";
import "./extensiondrop";
import "./extensionruns";
import "./extensions";
import "./filedrag";
import "./filelog";
import "./filemodels";
import "./filesource";
import "./findsimilar";
import "./folderimport";
import "./integrity";
import "./jobs";
import "./library";
import "./limits";
import "./lookalikes";
import "./marketinstall";
import "./marketupdates";
import "./medium";
import "./metadata";
import "./missing";
import "./models";
import "./modelwork";
import "./outside";
import "./palettes";
import "./personfaces";
import "./photorules";
import "./pins";
import "./queuelines";
import "./review";
import "./rows";
import "./savedviews";
import "./searching";
import "./seqlist";
import "./sequences";
import "./sources";
import "./state";
import "./suggesting";
import "./suggestions";
import "./tagging";
import "./tagmanager";
import "./tagscoring";
import "./tilesize";
import "./gridspacing";
import "./transfers";
import "./undo";
import "./updates";
import "./viewer";
