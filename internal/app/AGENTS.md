# internal/app

The services registered with Wails, the background jobs and the features (ADR 0069). Each package below has a doc comment that lists its files: `go doc ./internal/app/<pkg>`. `CLAUDE.md` is a link to this file.

## How it is cut

Drawn in [packages.svg](../../docs/diagrams/packages.svg).

- **The assembly**, `internal/app` itself: `Core`, the services that stay here (`LibraryService` for good, `WorkService`, `SettingsService`, ...), and the wiring of each feature in `<feature>use.go` (`browseuse.go`, `thumbworkuse.go`, `undouse.go`, ...). `forwards.go` keeps the leaves' names as this package calls them until a file moves to its feature; the tests' are `forwards_test.go`.
- **The leaves**, which import nothing of `internal/app` (depguard `app-leaves`): `event` (how an event reaches the UI), `setting` (one stored setting, typed), `apierr` (the UI's errors; a refusal of one feature is declared in that feature).
- **Below the features** (depguard `app-job`): `job` (`Job`, the loops, the one `JobRunner` and its plan, the Queue's board, the work log), `scans` (walks and watches), `counts` (the held counts).
- **`base`**: what every feature is given (depguard `app-base`): the stores and the machine, the events, the jobs, and what more than three features use. It names no feature's type; what it needs of one is handed as a func.
- **`feature/<name>`**, one package each (depguard `app-features`): `browse`, `datafolder`, `duplicates`, `exchanges`, `extensionmarket` (the marketplace's sources, over the registry `extensions`), `extensions`, `filegrouping`, `folderimport`, `governor`, `guidetab` (the user guide in its tab), `layouts`, `lookalikes`, `metafiles`, `modelmanager`, `origins`, `outside`, `palettes`, `sequencing`, `thumbwork`, `undo`, `updates`, `window`. Four need no base and do not import it: `governor`, `guidetab`, `layouts` and `modelmanager`.
- **`apptest`**: what the tests share (depguard `test-support`). A test inside `job`, `scans`, `counts`, the leaves or the base cannot import it, as depguard holds them below it (`app-job`, `app-leaves`, `app-base`): it takes `internal/testkit`, the helpers every package's tests share, which `apptest` names too.

## Rules

- A feature imports the leaves, `job`, `scans`, `counts` and `base`, never the assembly and never another feature. What it needs of another is handed to it as a func by the assembly, in its `*use.go`.
- A background job is a `Job` of `internal/app/job`, registered with the one `JobRunner` (`Core.Runner`). A new job gets a row in the plan (`job/jobplan.go`) and passes the suite of `jobsuite_test.go`.
- A job takes the stores it uses, not the whole library. Its field is the `contracts` store interface it calls (`c.PaletteStore`), or, for several, a small unexported interface beside it that embeds exactly those (`hasherStores`); the constructor takes the same, and the library fits each. Where a wide store has a named part for its readers (`c.FileLookup` of `FileStore`; `c.TagNames` and `c.TagAnswers` of `TagStore`), a job that uses only the part takes the part; a new part is cut only for two readers or more. A job that reads and writes most of the library stays on `c.Library` (`Describe`).
- A file moved into a feature takes its line out of `forwards.go` when nothing calls the old name any more; the feature's doc comment lists the new file.

## The root package's files by topic

Not every file, only the ones other packages' docs point to:

- Faces: `describefaces.go` (Find faces, Read faces on the scheduler), `facematch.go` (the match in the classifier's pass), `facescoring.go`, `facesapi.go`, `facetaken.go`, `facemarks.go`, `facecensus.go` (`facesLookedFor`, the one gate of looking for faces), `facegroupsjob.go`, `facesaid.go` (a Yes or a No put into the census the view reads, and the persons whose suggestions are being made again), `facesview.go`, `facesanswers.go`, `facesnotface.go` (Not a face on the People page, board 212), `facesmatching.go` (the persons whose match is due, board 214).
- The assistants and `smidja`: `assistant*.go` implements `mcp.Library` (the scope and the never-send rules: `assistantscope.go`), `assistants.go` and `privacy.go` the services, `commandline.go` answers `smidja`'s commands (`commandrestore.go` its restore, `commandextensions.go` the extensions and the call an extension runs `smidja` in, `SMIDJA_CALL`).
- The settings: `settingsparts.go` is the one table of those `SettingsService.Change` stores, part by part; a new setting without a call of its own gets its row there. `tagmergesent.go` keeps the never-send rules across a merge and a split of tags.
- Files and folders marked NSFW (ADR 0079): `nsfw.go` (`NsfwService`), `nsfwhides.go` (the Queue's lists), `facesshown.go`; the filter every read for the window asks is `base/nsfw.go`. `nsfwleak*_test.go` walks every method of every registered service: a new one is called in `nsfwleakwalk_test.go` or named in `leftOut` with its reason.
- The classifier: `classify.go` its pass, `classifywords.go` the words a tag is scored by before it has examples (ADR 0085); the owner's rules that put tags on are carried out by `merge.go`, and what the tag manager calls of them is `tagrules.go`. `scorequeue.go` is the queues of the scorers (the classifier, the match by face, the descriptions' match): what waited outlives the app.
- `facts.go` builds `internal/exchange/facts`; `tagpicture.go` is the picture of a tag (ADR 0078): the file on disk held, the cut asked of the worker, the two routes; `captionmatch*.go` is the descriptions' match against the tags (`internal/tags/tagtext`); `routes.go` the asset routes (`/anim/` among them, the thumbnail route measured); `metrics.go` the card Measured on this computer of About and diagnostics (board 218, ADR 0075); `libdelete.go` `LibraryService.Delete`; `pauses.go` and `settingslimits.go` the governor's stored settings.
