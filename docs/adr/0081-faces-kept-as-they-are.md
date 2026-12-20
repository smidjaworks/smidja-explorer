# 0081: Faces kept as they are

Status: Accepted (the owner, 2026-12-14).

## Context

The owner asked to speed up naming, confirming and rejecting faces on the People page, measured first and only when the owner says so ([0039](0039-measuring-performance-on-request.md)), and for the export to carry tag pictures, answers about faces and "not a sequence". Two changes were merged without that measurement: one stopped regrouping before an answer returns and read only the people touched again, reversing [0070](0070-the-faces-view-and-groups-of-unnamed-faces.md) §5; the other put the owner's answers about faces into the export, reversing [0065](0065-recognising-a-person-by-face.md) §1 and 0070 §6. The owner asked for every change to faces made that day to be taken back.

## Decision

- **The People page and the face answers stay as 0070 §5 and [docs/faces.md](../faces.md) say**:
  - A Yes or a No is put into the census the page reads, and makes nothing again before it returns.
  - The answers that change the groups regroup at once: Name, This is someone else, Not the same person, Take back, a tag's switch, Not a face, hiding a group, and an undo.
  - After an answer, the page reads its list and set again; this is what keeps a face answered No from staying among the suggested.
- **Nothing of faces goes into the export**: not the faces found, their vectors or the groups, and not the owner's answers about them (who a face is, Not a face, the faces drawn, the groups kept apart or hidden). 0065 §1 and 0070 §6 stand. The guard test `TestNoFaceIsInTheExport` refuses any face, box or vector field in the format; the one box it allows is the part cut for a tag's picture ([0078](0078-a-picture-for-a-tag.md)).
- **The export carries a tag's picture** (0078) **and the pairs said not to be a sequence** ([0061](0061-sequences-and-metadata-files.md) §3), and the import brings them in ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4, §5).
- **A change to how faces are answered, grouped or read again comes after numbers**: measurements the owner asked for (0039), and seen working in the app before it merges. It is stated as a change to 0070, not made in passing. The reverted work stays in git's history, to be read again once there are numbers.

## Consequences

- Naming a face stays as slow as it is until it is measured.
- An export moved to another computer brings the person tags and their switch, but not the faces answered. There the owner answers the faces again, or restores a copy of the library, which carries everything.
