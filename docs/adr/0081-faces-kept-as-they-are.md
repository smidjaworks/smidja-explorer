# 0081: Faces kept as they are

Status: Accepted (the owner, 2026-12-14).

## Context

The owner's list of 2026-12-14 asked to speed up naming, confirming and rejecting faces on the People page. It said to measure first, and only when the owner says so (ADR 0039). The same list asked for the export to carry tag pictures, "answers about faces" and "not a sequence".

Two branches were built and merged that day without that measurement:

- **`perf/faces-answer-fast`.** Name… and This is someone else… stopped making the groups again before they return. The page moved the faces before Go stored the answer. After an answer, only the rows of the people touched were read again. This reversed two decisions of 2026-12-13:
  - The answers that change the groups themselves regroup at once (ADR 0070 §5).
  - After an answer the page reads its list and set again. This fixed a face answered No staying among the suggested, found twice in the running app (commits f5dbb482, 10032250) after the unit tests had passed.
- **`feat/export-answers`.** The owner's Yes and No for faces, the faces marked not a face, and the faces drawn went into the export, each by its box. This reversed ADR 0065 §1 and ADR 0070 §6: nothing of faces leaves the computer.

The owner asked for every change to faces made that day to be taken back. Faces stay as they were before it.

## Decision

- **The People page and the face answers stay as built on 2026-12-13** (main at 1f6ba043). ADR 0070 §5 and `docs/faces.md` stand unchanged:
  - A Yes or a No is put into the census the page reads, and makes nothing again before it returns.
  - The answers that change the groups regroup at once: Name, This is someone else, Not the same person, Take back, a tag's switch, Not a face, hiding a group, and an undo.
  - After an answer, the page reads its list and set again.
- **The merge of `perf/faces-answer-fast` is reverted.** Its commits stay on the branch of that name, not merged.
- **Nothing of faces goes into the export.** This holds for the faces found, their vectors and the groups. It also holds for the owner's answers about them: who a face is, Not a face, the faces drawn, the groups kept apart or hidden. ADR 0065 §1 and ADR 0070 §6 stand. The guard test `TestNoFaceIsInTheExport` again refuses any face, box or vector field in the format. The one box it allows is the part cut for a tag's picture (ADR 0078).
- **The rest of `feat/export-answers` stays.** The export carries a tag's picture (ADR 0078) and the pairs said not to be a sequence (ADR 0061 §3), and the import brings them in (ADR 0046 §4, §5).
- **A change to how faces are answered, grouped or read again comes in a later change, after numbers.** It needs measurements the owner asked for (ADR 0039), and it is seen working in the app before it merges. It is stated as a change to ADR 0070, not made in passing.

## Consequences

- Naming a face stays as slow as it was on 2026-12-13, until it is measured.
- An export moved to another computer brings the person tags and their switch, but not the faces answered. On the other computer the owner answers the faces again, or restores a copy of the library, which carries everything.
- The work of `perf/faces-answer-fast` is kept on its branch. Once the owner has numbers, it can be read again, and the parts the numbers justify taken.
