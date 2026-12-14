# How faces are found and matched

A plain, step-by-step account of what happens to a photo when a person tag has **Recognise by face** on. The decisions are in [ADR 0065](adr/0065-recognising-a-person-by-face.md) (what is recognised and when), [ADR 0070](adr/0070-the-faces-view-and-groups-of-unnamed-faces.md) (groups of unnamed faces) and [ADR 0074](adr/0074-the-face-pipeline.md) (the pipeline below, with its measurements).

![The face pipeline: detection, embedding and matching](diagrams/faces.svg)

## The idea in one paragraph

Two models do the hard work: a **detector**, which finds faces in a picture, and a **recogniser**, which turns one face into a list of numbers (a *vector*) that lies close to the vectors of the same person and far from everyone else's. Everything around them is ordinary Go code, the same for every model the catalogue offers. A model is only ever asked one small question at a time: "find the faces in this view" or "give me the vector of this face". Go decides where to look, what to keep, how to combine the answers and what they mean for a tag. So a better detector or recogniser can be dropped in, and the steps around it improve every model at once.

Every step below is built. Some are **on** for YuNet and SFace, the models the app offers; others are **off**: they are there for a model that needs them, and stay off because they did not measure better (see the end).

## Part 1: finding the faces (detection)

**Step 1, plan the views.** A detector looks at a small square, 640 px for YuNet. A photo of 6000 px shrunk to that size makes a face of 80 px only 8 px wide, which is too small to find. So Go first decides which parts of the picture the detector looks at, and how large:

- **Whole**: the whole picture, shrunk to fit. Always first. *On.*
- **Tiles**: on a large picture, a few overlapping squares as well, each shrunk less, so small faces stay large enough to find. Tiles are added only when a 40 px face would come out under 16 px in the whole view; there are at most six, overlapping by a quarter. *On.*
- **Turns**: when nothing was found, the picture turned a quarter each way, for a face lying down or a photo saved on its side. *Off.*
- **Region**: the square around a box the owner drew by hand, to find that face's eyes and mouth. This one is not a step of the list; it runs only when the owner draws.

Each view is just a *warp matrix*: a recipe for cutting, scaling and turning part of the picture into the model's square.

**Step 2, look.** The detector runs once for each view, inside the worker (`smidja-worker.exe`, ONNX Runtime on the graphics card). For each face it gives a box, a score of how sure it is, and five points: the two eyes, the nose and the two corners of the mouth. The worker reads the picture again for each view, so tiles make a large photo about five times slower to look at.

**Step 3, join.** The boxes from all views are moved back onto the whole picture. A face that two tiles both saw is kept once. A face that touches a tile's inner edge is dropped, since the tiles overlap and another one holds it whole.

**Step 4, filter.** A chain of checks, in order. Each face either passes or is dropped:

1. **Score**: the detector is sure enough. *On, at 0.7 for YuNet* (it was 0.6).
2. **Shape**: the five points look like a face, with eyes above the mouth, the nose between them and a sensible distance between the eyes. Meant for boxes on patterns and fabric. *Off:* on photos the score already drops what it would.
3. **Size**: the face is at least 40 px tall and wide in the picture, so the recogniser has enough to read. *Always.*
4. **Largest**: at most the twenty largest faces of a picture. *Always.*

The owner's own marks still win: a face marked **Not a face** is dropped, and a face drawn by hand is added. Not a face is said in the viewer on one face, or on the People page on the faces ticked (key X); the owner's Yes for such a face is taken back with it, and the row **Marked not a face** of The others lists them all: each face's menu has **It is a face**, and so has its row under **In this photo** in the face's pane. The faces that pass are stored in `vectors.db`.

## Part 2: describing each face (embedding)

**Step 5, align.** The five points are used to turn and scale the face so the eyes and mouth land where the recogniser expects them, upright and centred. *On.*

**Step 6, embed views.** The recogniser is shown the aligned face, and can also be shown its mirror image. A face looks about the same mirrored, so the two answers together could be steadier than one. *Mirrored is off:* it brought other people's faces closer, not the person's.

**Step 7, embed.** The recogniser runs in the worker, once per view, and gives a vector for each.

**Step 8, combine.** The vectors of one face are averaged and scaled to length 1, so every face ends with **one vector**. This is what is stored, grouped on the People page and searched by **Find pictures with this face**.

## Part 3: who is it? (matching)

**Step 9, examples.** For a person tag, Go gathers example faces:

- the faces the owner said are this person (**This is…**) come first;
- in a confirmed picture with one face, that face;
- in a confirmed picture with several faces, the one clearly nearest the other examples.

Faces the owner said are *not* this person are never examples, and are never matched for that person again: the answer alone keeps such a face out (step 11).

**Step 10, fit a rule.** From five examples, Go makes a rule for the tag:

- **Centroid**: the average of the examples. *On, and the only rule for faces.*
- **Linear**: the average nudged away from the faces the owner rejected. *No longer used for faces.* A face rejected on the People page had scored as a match, so it lies in the same direction as the person's own faces; a rule pushed away from five or ten such faces pushed the person's own faces under the floor with them, and their suggestions vanished. The picture classifier keeps its linear rule; only faces lost it.
- **Several centres**: when there are enough examples and they fall into clearly different looks (costumes, make-up, years apart), one centre for each look, and a face is compared with the nearest. *Off:* the test set has every person in one look, so it could not show a gain yet.

**Step 11, score.** A face's score is how close its vector is to the rule (the *cosine*), turned into a probability by the recogniser's own calibration. It never depends on how many other people are in the library. A picture's score is the score of its best face, a face the owner said is not this person left out.

The score also does not rise with the number of examples. The average of many faces is steadier than the average of few, so every face, a stranger's as much as the person's own, comes out closer to the average of 50 examples than to the average of 5: by about 4 in 100 for SFace on the test photos, and more for a person whose examples differ more from each other. The calibration was measured with rules of 5 examples (the catalogue's `examples` beside `half` and `slope`), so a rule of more examples is brought back to that scale: Go reads from the examples themselves how alike they are, works out how long the average of 5 such faces would be, and scales the rule by it. A person with 5 examples scores exactly as before; a person with 50 scores as they would with 5.

**Step 12, evidence.** A score of 0.5 or more is written as `face_match` evidence, with the box of the face that gave it. The merge joins it with the other evidence, so a face match alone becomes a suggestion from about 0.71 and is otherwise Not sure. The suggestion then waits in **Review**, where **Why** shows the matched face.

## What runs again when something changes

The app remembers, for each face model, the steps its stored work was made with (a short line such as `whole/1+tiles/1(6,0.25,16)|score/1(0.7)`). When a model's steps in the catalogue differ from that, at start or when a model changes, its stored work is dropped and the photos are looked at again in the background:

| Change | Runs again |
|---|---|
| A view or a filter, or another detector | Part 1 for every photo, then part 2 for every face, then part 3 |
| An embed view, or another recogniser | Part 2 for every face, then part 3 |
| The centres, the calibration, or the way a rule is fitted | Part 3 only: every tag with the switch on is fitted again |
| An answer in Review or on a face | Part 3 for that tag |

An answer on the **People** page or in the viewer goes in this order:

1. **The answer is stored**, as one step of undo.
2. **The face moves at once.** On the page, a Yes, a No or a name moves the faces before Go has even stored the answer: they leave the part they were in, a Yes joins the person's **Confirmed**, and the counts of the list follow; should the call fail, what was shown comes back and the error says why. In Go the answer is put straight into the list of faces the page reads: the face answered leaves **Suggested**, every other suggestion stays where it was, and a face named leaves its group (a group left with fewer than three faces is no longer one). Nothing is calculated again before the answer returns, and the page then reads only the rows of the people the answer touched, not the whole list. (**Not the same person**, taking an answer back and a tag's switch still make the groups again at once, since where the faces go then is read from the stores.)
3. **The person's fit is made again** (part 3), in the background, in the classifier's next pass. Until it ran, the page keeps showing the suggestions of the fit before, without the faces answered.
4. **The groups of faces are made again** two seconds after the fit ended, from the new fit, and replace what the page reads in one step; this is also when the faces a name or a No set free find their groups.

From step 2 to the end of step 4 the person is among those Go lists as being matched (`FacesService.Matching`). The page says **Updating the suggestions…** over its list, the person's **Waiting** has a mute **…** after its count, and **Suggested** says so too; while a person has no suggestion yet, **Suggested** says **Matching {name}'s faces**. Turning **Recognise by face** on is such a change, and its toast says so: **Recognise by face is on for {name}. Suggestions come as their faces are matched.** New faces read by the recogniser are grouped a minute after the last one. The tab's list holds still while the owner works: a banner says **New suggestions since this list was read**, even when no new face came, and **Show them** reads the list again.

## What it never does

- Nothing is looked at until a tag asks. Then only photos are looked at, plus every picture the owner confirmed for that tag, so an example is never lost to a wrong guess that it is a drawing.
- It never names someone the owner did not name.
- It suggests no one whose tag has **Recognise by face** off. Such a person stays on the People page with the faces the owner named, **Off** in Waiting, and a banner with **Turn it on**.
- Nothing leaves the computer: no face found or vector is exported or sent; the export, a file you write for yourself, carries only your own answers (Yes and No for a person, Not a face, the faces you drew), each by its box ([ADR 0065](adr/0065-recognising-a-person-by-face.md) §1).

## How a step is judged

A step is turned on only if it beats what was there before on public photo sets in a scratch folder, never the owner's photos. The test (`TestTheFacePipelinesBenchmark`) uses 300 photos of the WIDER FACE set, the same photos made four times larger as a camera's would be, and 40 people of the LFW set, also shrunk to show small faces. For YuNet, on 2026-12-09:

| | Ordinary photos: faces found | false boxes a photo | Large photos: faces found | false boxes a photo |
|---|---|---|---|---|
| Before (whole, score 0.6) | 86.7% | 0.10 | 45.3% | 1.02 |
| Now (whole and tiles, score 0.7) | 82.9% | 0.07 | 56.0% | 0.77 |

So on large photos about a quarter more faces are found, and more than twice as many of the small ones, with a quarter fewer false boxes; on ordinary photos a third fewer false boxes, for 4 in 100 faces the detector was least sure of. Matching found every person's other photos at Not sure or above, and named no one else, before and after. The whole table, with the steps that stayed off, is in [ADR 0074](adr/0074-the-face-pipeline.md) §5.

The first start of that version looked at the faces of every photo again once, since YuNet's steps changed.

The match with many examples is held by `TestTheFaceMatchWithManyExamplesWithTheRealModels`: the 24 people of the LFW set with 35 photos or more, 55 of each at most, among 400 strangers. For SFace, on 2026-12-13, for the 9 people with 55 photos (45 photos looked for, 13,410 pictures of other people):

| | 5 examples | 15 | 30 | 50 | 50, and 10 pictures rejected |
|---|---|---|---|---|---|
| Before: own photos at 0.5 or more, at 0.71 or more | 100%, 100% | 100%, 100% | 100%, 100% | 100%, 100% | 95.6%, 88.9% |
| Before: own photos' median score | 0.92 | 0.93 | 0.94 | 0.94 | 0.92 (the lowest twentieth at 0.53) |
| Before: other people's pictures at 0.5 or more | 18 | 16 | 16 | 16 | 0 |
| Now: own photos at 0.5 or more, at 0.71 or more | 100%, 100% | 100%, 100% | 100%, 100% | 100%, 100% | 100%, 100% |
| Now: own photos' median score | 0.92 | 0.92 | 0.92 | 0.93 | 0.93 (the lowest twentieth at 0.87) |
| Now: other people's pictures at 0.5 or more | 18 | 15 | 15 | 15 | 3, each waiting for an answer |

The other people's pictures that score highest score as the person's own photos do (the highest at 0.90, ten of them at 0.71 or more). The set files a photo of several people under one name, so these most likely show the person beside the one named; this was not checked by eye. Rejecting them is then what an owner does on rejecting a look-alike that is too alike, and before, it cost the person's own photos. The first start of this version fits every person again once (part 3 only): no photo is looked at again.

