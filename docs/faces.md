# How faces are found and matched

A plain, step-by-step account of what happens to a photo when a person tag has **Recognise by face** on. The decisions are in [ADR 0065](adr/0065-recognising-a-person-by-face.md) (what is recognised and when), [ADR 0070](adr/0070-the-faces-view-and-groups-of-unnamed-faces.md) (groups of unnamed faces) and [ADR 0074](adr/0074-the-face-pipeline.md) (the pipeline below, proposed).

![The face pipeline: detection, embedding and matching](diagrams/faces.svg)

## The idea in one paragraph

Two models do the hard work: a **detector**, which finds faces in a picture, and a **recogniser**, which turns one face into a list of numbers (a *vector*) that lies close to the vectors of the same person and far from everyone else's. Everything around them is ordinary Go code, the same for every model the catalogue offers. A model is only ever asked one small question at a time: "find the faces in this view" or "give me the vector of this face". Go decides where to look, what to keep, how to combine the answers and what they mean for a tag. So a better detector or recogniser can be dropped in, and the steps around it improve every model at once.

Each step below is marked **today** (built) or **planned** (ADR 0074, not built yet).

## Part 1: finding the faces (detection)

**Step 1, plan the views.** A detector looks at a small square, 640 px for YuNet. A photo of 6000 px shrunk to that size makes a face of 80 px only 8 px wide, which is too small to find. So Go first decides which parts of the picture the detector looks at, and how large:

- **Whole**: the whole picture, shrunk to fit. *Today.*
- **Tiles**: on a large picture, a few overlapping squares as well, each shrunk less, so small faces stay large enough to find. *Planned.*
- **Turns**: when nothing was found, the picture turned 90° and 270°, for a face lying down or a photo saved on its side. *Planned.*
- **Region**: the square around a box the owner drew by hand, to find that face's eyes and mouth. *Today.*

Each view is just a *warp matrix*: a recipe for cutting, scaling and turning part of the picture into the model's square.

**Step 2, look.** The detector runs once for each view, inside the worker (`rlworker.exe`, ONNX Runtime on the graphics card). For each face it gives a box, a score of how sure it is, and five points: the two eyes, the nose and the two corners of the mouth. *Today, for one view at a time.*

**Step 3, join.** The boxes from all views are moved back onto the whole picture. A face that two tiles both saw is kept once. A face cut in half by a tile's edge gives way to the same face seen whole in another view. *Planned; today only the overlaps of the single view are dropped.*

**Step 4, filter.** A chain of checks, in order. Each face either passes or is dropped with a reason, which the tag's panel can show:

1. **Score**: the detector is sure enough. *Today, at 0.6; to be set from measurements.*
2. **Shape**: the five points look like a face, with eyes above the mouth, the nose between them and a sensible distance between the eyes. This removes most boxes on patterns, fabric and drawn faces. *Planned.*
3. **Size**: the face is at least 40 px tall and wide in the picture, so the recogniser has enough to read. *Today.*
4. **Largest**: at most the twenty largest faces of a picture. *Today.*

The owner's own marks still win: a face marked **Not a face** is dropped, and a face drawn by hand is added. The faces that pass are stored in `vectors.db`.

## Part 2: describing each face (embedding)

**Step 5, align.** The five points are used to turn and scale the face so the eyes and mouth land where the recogniser expects them, upright and centred. *Today.*

**Step 6, embed views.** The recogniser is shown the aligned face and, *planned*, also its mirror image. A face looks about the same mirrored, so the two answers together are steadier than one.

**Step 7, embed.** The recogniser runs in the worker, once per view, and gives a vector for each. *Today.*

**Step 8, combine.** The vectors of one face are averaged and scaled to length 1, so every face ends with **one vector**. This is what is stored, grouped in the Faces view and searched by **Find pictures with this face**. *Today, with one view.*

## Part 3: who is it? (matching)

**Step 9, examples.** For a person tag, Go gathers example faces:

- the faces the owner said are this person (**This is…**) come first;
- in a confirmed picture with one face, that face;
- in a confirmed picture with several faces, the one clearly nearest the other examples.

Faces the owner said are *not* this person are kept as counter-examples. *Today.*

**Step 10, fit a rule.** From five examples, Go makes a rule for the tag:

- **Centroid**: the average of the examples. *Today.*
- **Linear**: the average nudged away from the counter-examples, so a look-alike the owner rejected stays out. *Today.*
- **Several centres**: when the examples fall into clearly different looks (costumes, make-up, years apart), one centre for each look, and a face is compared with the nearest. *Planned.*

**Step 11, score.** A face's score is how close its vector is to the rule (the *cosine*), turned into a probability by the recogniser's own calibration. It never depends on how many other people are in the library. A picture's score is the score of its best face. *Today.*

**Step 12, evidence.** A score of 0.5 or more is written as `face_match` evidence, with the box of the face that gave it. The merge joins it with the other evidence, so a face match alone becomes a suggestion from about 0.71 and is otherwise Not sure. The suggestion then waits in **Review**, where **Why** shows the matched face. *Today.*

## What runs again when something changes

Each part remembers the names and versions of the steps it used. Changing a step re-runs only its part:

| Change | Runs again |
|---|---|
| A view or a filter, or another detector | Part 1 for every photo, then parts 2 and 3 for faces that changed |
| An embed view, or another recogniser | Part 2 for every face, then part 3 |
| The rule's kind or calibration | Part 3 only: every tag with the switch on is fitted again |
| An answer in Review or on a face | Part 3 for that tag |

## What it never does

- Nothing is looked at until a tag asks. Then only photos are looked at, plus every picture the owner confirmed for that tag, so an example is never lost to a wrong guess that it is a drawing.
- It never names someone the owner did not name.
- Nothing leaves the computer: no face, box or vector is exported or sent ([ADR 0065](adr/0065-recognising-a-person-by-face.md) §1).

## How a step is judged

A planned step is kept only if it beats the step before it on public photo sets in a scratch folder, never the owner's photos:

- **Missed faces**: how many faces are found, by size.
- **False faces**: boxes on photos with no face there, and on drawings.
- **Matches**: how many of a person's other photos are found, while **no** photo of another person is named.

See [ADR 0074](adr/0074-the-face-pipeline.md) for the order of work.
