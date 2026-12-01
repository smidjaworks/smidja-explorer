# TODO

The next phase, proposed 2026-12-01. Nothing here is started. Add, drop or reorder freely.

Suggested order: first 1 (needs only the owner's folder), with 5 and 7 (no design needed); then one design round for the boards of 2, 3 and 4, built in parallel once agreed; 6 after 1.

## 1. Check AI-generated on real pictures (needs the owner)

- The owner names a folder with a mix of AI-made and hand-drawn art.
- About 200 pictures are copied to a scratch folder; only the copies are used. The library, the data folder and the originals are not touched.
- A page shows the model's picks, sorted into AI-generated and Illustration; the owner marks the wrong ones.
- The copies are deleted afterwards.
- Result: how far to trust the suggestions, and whether the medium needs tuning.

## 2. Photo vs art you can see (rest of list item 15; board first)

- A Photo / Art / AI-generated filter in the sidebar or search. Today Medium is only searchable by typing `medium:…`.
- A small badge on tiles.

## 3. A setting for which tags show (list item 13b; board first)

- Per kind, confirmed or suggested too, on tiles and in the viewer.
- Today's fix only added suggested tags to the sidebar's "Tags in this view".

## 4. Reopen an import's result (board first)

- For example "Show the result" on the import's History row or on its toast. Today the result is gone once its dialog and toast close.

## 5. Remaining slow spots (from the Go performance review)

- Duplicates screen: each answer recomputes every group, about 0.25 s.
- Look-alike Tighter / Looser / Not alike rebuild everything while the owner waits, under the build's lock.
- Classifier and Describe write evidence one transaction per file; the classifier re-reads every rule each 256 files.
- Scanner and hasher read more than they need (full rows to find gone files; the hasher re-lists every unhashed file on each kick).
- Then, only on the owner's request: one timing run on the generated 150k library at `J:\reflib-perf` to confirm the gains.

## 6. Classifier refinement

- A noisy medium description still holds back what the owner's examples teach; learning a weight for the description (a third Platt parameter) would fix it.
- "Find images for this tag" shows the rule's own probability for a taught medium, not its share among the media.

## 7. Cleanup

- Remove the unused `NotTheSamePicture` API call left after the "Not a duplicate" rename.
- Undoing an import from Settings (`api.undoStep`) does not refresh an open Duplicates screen.
- `Counts.Start` calls `hidden()` while holding its lock; safe today, a deadlock if the scanner ever takes a lock there.
- Old worktree folders under `.claude/worktrees/` that Windows would not let git delete.

## 8. Push to GitHub when the owner says

- Today's work is merged into `main` locally, not pushed.
