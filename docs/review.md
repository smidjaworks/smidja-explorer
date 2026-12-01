# Design review: open findings

What the design reviews found that is still open. Fixed and settled findings are not listed; the ids are kept so references stay valid.

## Decisions needed from the owner

2. **Which formats are in the collection.** Decides whether the libvips build is enough.
3. **Which of the over-design items to cut** (last section).

## Gaps

Each needs a short design before the phase that uses it.

| # | Gap | Phase | Proposed direction |
|---|---|---|---|
| G10 | Switching the embedding model: who queues the re-embed, whether both models fit in GPU memory, how to cancel | 4 | Decide together with the over-design item on pending and active models |
| G11 | Identical files are processed separately, and move detection is ambiguous when two rows share a hash | 2 | Reuse results by MD5; define the move rule for duplicates |

## Open questions

| Question | Blocks | Who |
|---|---|---|
| Which libvips build, and so which formats | Phase 0 | Once the formats in the collection are known |
| How long a 150,000-ID call takes; the real scroll-height limit | Phase 0 | Measurement |
| File identity after a move when several rows match size and hash, including merging two rows | Phase 2 | Design |
| Near-duplicate threshold | Phase 2 | Measurement on the real collection |
| Confidence formula and thresholds for the merge | Phase 3 | The owner, on the proposal in [ADR 0045](adr/0045-phase-3-merge-review-and-search.md) |
| Embedding model, vector precision, clustering method, batch sizes | Phase 4 | Measurement |
| Which Go tokenizer; some text models need two input tensors and the ONNX shim passes one | End of phase 4 | Design ([ADR 0007](adr/0007-ml-runtime-without-python.md)) |

## Possibly over-designed for a single-user tool

Not applied to the plan; they change scope, so they wait for the owner.

| Item | Suggestion | View |
|---|---|---|
| Three sources of truth for the protocol, plus fuzzing and a soak test | Keep the transcripts; treat the schema as optional | Agree; the schema costs nothing to keep, but must not block anything |
| Privacy rules per producer, folder and kind, with a sent log | A master switch and per-producer toggles until phase 5 | Agree |
| Extractor and aggregator interfaces and video and document kinds from the first version | Keep the columns, postpone the interfaces | Agree |
| Pending and active embedding model with a background swap | A plain re-embed | Agree for a first version |
| Generators and a CI check for the lock file | Hand-maintained pins | Agree |
| Ten items in phase 3 | Split it: phase 3 keeps tags, the merge, review, search and the tag manager; phase 3b takes saved views, undo, export and the update path | Applied: the owner decided the split ([plan](plan.md#phase-3b-views-undo-and-export)) |

## Designs against the documents

| # | Finding | State |
|---|---|---|
| 9 | The Tabs component closes only the active tab | Open |
| 10 | The four browser boards have three different toolbars | Open: one toolbar to be settled |
| 17 | Four text links act as buttons; Dialog has two actions where the unreachable-folder dialog needs three | Skipped for now: Dialog keeps two actions |
| 18 | Tables and rows on Queue, Tags, Settings, Review and the viewer are laid out by hand | Open: needs a table component in the design system |
| 22 | Some props the screens use are not in the typings or the component pages | Closed in the final sweep (item 15): the typings and pages of Button, Field, Chip, SidebarRow, GridTile, Picker and IconPicker list every prop `frontend/src/ui` takes; only the controlled props (`defaultChecked`) and Popover's `at` and `closable` differ, as `frontend/src/ui/README.md` says |
| 23, 24 | "Cut" tile state reused for an offline folder; Flip and Grey drawn as exclusive choices | Open, low |

## The owner's answers against the documents

| # | Finding | State |
|---|---|---|
| 14 | No methods yet for duplicates, saved views, undo, export, clusters, the sent list, backup and restore | Open: added with the phase that builds each |
| 16 | Older documents (build.md, worker.md, ADRs 0001 to 0018) were only searched for stale terms, not re-read | Not checked |
