// The modules that are kept up to date with Go, loaded for their effect:
// each registers with live.ts how it starts listening and how it reads
// again after a missed event. app.tsx imports this, so every one of them is
// registered before the list is walked. A new module with a `listen` is
// added here; live.test.ts fails when one is not registered.

import "./animations";
import "./batchlist";
import "./collections";
import "./copies";
import "./copyup";
import "./describing";
import "./faces";
import "./descriptionsview";
import "./duplicates";
import "./exchange";
import "./filedrag";
import "./filelog";
import "./filemodels";
import "./filesource";
import "./findsimilar";
import "./folderimport";
import "./jobs";
import "./lookalikes";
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
import "./transfers";
import "./undo";
import "./updates";
import "./viewer";
