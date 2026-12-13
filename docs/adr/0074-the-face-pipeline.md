# 0074: The face pipeline: views, filters, embed views and centres

Status: Accepted (the owner agreed the plan and the diagram on 2026-12-09 and asked for it built; built and measured the same day). Changes how [0065](0065-recognising-a-person-by-face.md) §3, §4 and §7 find, read and match faces; what is recognised, when, and what the owner sees stay as 0065 says. The plain account is [docs/faces.md](../faces.md); the diagram is [docs/diagrams/faces.svg](../diagrams/faces.svg).

## Context

The owner finds faces missed, false faces, and people not matched or matched wrongly. In 0065's code:

- **Missed.** The detector sees a photo once, letterboxed to its input (640 px for YuNet). On a 6000 px photo, a face under about 90 px is lost, so the least side of 40 px is never the real limit. There is only one upright pass.
- **False.** Boxes are kept from a score of 0.6, and nothing checks that the five points form a face.
- **Matched.** A tag has one centre, so a person in different looks is covered only near the average. Each face has one embedding.
- **Not measured.** The gate's set ([0065](0065-recognising-a-person-by-face.md) §9, LFW) has large faces turned to the camera, so it shows none of these.

Fixing these one model at a time would tie each fix to YuNet and SFace. The owner asked for a generic implementation.

## Decision

### 1. A model answers one view; Go does the rest

A face model is asked one small thing at a time: the detector, the faces in one view of a picture; the recogniser, the vector of one view of a face. A view is a warp matrix into the model's square input, and the worker's `detect` and `embed` of a `warp` input already take one, so the worker, the protocol and `contracts` do not change. The runners in `internal/models/faces.go` build their pipeline from the entry and call the worker once per view; `Detect`, `DetectIn` and `Embed` keep their signatures, so the app's jobs, the stores and the UI do not change.

### 2. The pipeline is made of steps, each with a name and a version

The steps are pure Go in `internal/faces` (`steps.go`, `views.go`, `filters.go`, `detection.go`), and the matcher's in `internal/classify/centres.go`. Each has a key, its name, version and settings (`tiles/1(6,0.25,16)`), and the keys of a model's steps joined are its **steps**, which `ModelInfo.Steps` carries.

| Part | Step kind | Steps |
|---|---|---|
| Detection | `Planner` (views) | `whole`, always first (the picture letterboxed, as before); `tiles` (when a face of `LeastSide` would be under `face` pixels in the model's input: at most `max` tiles, overlapping by `overlap`, each at a scale where such a face is large enough); `turns` (90° clockwise and counter-clockwise, only when the views before kept no face) |
| | join | each view's boxes and points placed back in the picture through the view's inverse matrix; a box within 2 px of a tile's inner edge dropped, as another tile holds it whole; overlaps dropped (`KeepFaces`), at most 64 kept; `MostFaces` bounds the faces read per file |
| | `Filter` | `score` (the least score kept; the decode starts at the lowest the filters keep); `shape` (the five points in the box, the eyes on one side of the nose and the mouth corners on the same side, the nose between eyes and mouth, sensible lengths) |
| Embedding | `EmbedView` | `aligned` (the matrix of `faces.Align`); `mirrored` (the same, flipped); the views' vectors averaged and of unit length, one vector per face as before |
| Matching | `classify.Centres` | when a tag has at least `from` examples, they are joined into clumps by average linkage while the two most alike clumps' mean cosine is at least `apart`; clumps of at least `least` faces become centres, at most `most`, each on the scale of the examples the calibration was measured with ([0065](0065-recognising-a-person-by-face.md) §7); a face scores its nearest. With fewer than two clumps, one centre as before. The faces the owner rejected move no centre |

The owner's draw box (0065 §8) keeps its own look (`DetectIn`). The owner's marks (Not a face, a face drawn) are applied as before. A dropped face carries no reason code; the tag's panel counts what it counted before.

### 3. The steps are chosen by the catalogue entry

A detector's entry's `faces` part takes `views` and `filters`, and a recogniser's `embed` and `centres`, each step a name or an object of one name with its settings (`{"score": {"least": 0.7}}`). An entry without them gets Go's defaults (`whole`, `score` at the detector's `least`; `aligned`; one centre), which are 0065's behaviour. An installed face model with an ID the built-in catalogue has takes the built-in faces part, as how a model is read is the app's.

### 4. A step's change makes its part again

The steps each face model's stored work was made with are kept in the setting `faces.steps.<model>` (`internal/app/facesteps.go`). When the roles change, and so at start, a model in a role whose steps differ, or which has work but no setting, has its data in `vectors.db` dropped and then its markers, as a model leaving its role has; the scheduler then looks at the photos again. A detector's change makes the recognisers' work again too, as their vectors are of its faces. A fitted rule's key names both models' steps, so the rules are fitted again after.

### 5. A step is kept only if it measures better

`internal/faces/facebench` and `TestTheFacePipelinesBenchmark` (`internal/models/real_facebench_test.go`) run variants of an entry's pipeline over labelled public photos in a scratch folder (`REFLIB_TEST_FACES`, `REFLIB_TEST_FACEBENCH`), never the owner's:

- 300 photos of WIDER FACE's validation set as they are (at most 1024 px), and 100 of them made four times larger, as a camera's photos are: the faces found by size (from 40, 64, 128 and 256 px) and the false boxes a picture;
- LFW's 40 people with the most photos, 20 photos each, matched from 5, 8 and 15 examples, as they are and with the photos shrunk to 40% (small faces): the share of a person's other photos at Not sure or above and suggested, and the highest score of any photo of another person (none may be named).

YuNet 2023mar and SFace 2021dec, CUDA, on 2026-12-09:

| Variant | Photos: found | false a picture | Large: found | from 40 px | false a picture | ms a large picture |
|---|---|---|---|---|---|---|
| whole, score 0.6 (before) | 86.7% | 0.10 | 45.3% | 15.0% | 1.02 | 32 |
| whole + tiles | 86.7% | 0.10 | 58.1% | 40.8% | 1.33 | 191 |
| whole + tiles + turns | 87.8% | 0.11 | 58.1% | 40.8% | 1.34 | 184 |
| shape | 86.0% | 0.10 | 44.9% | 14.6% | 1.01 | 32 |
| score 0.7 | 82.9% | 0.07 | 40.9% | 8.6% | 0.53 | 31 |
| score 0.8 | 77.6% | 0.02 | 32.7% | 3.0% | 0.09 | 35 |
| **whole + tiles, score 0.7 (chosen)** | **82.9%** | **0.07** | **56.0%** | **35.6%** | **0.77** | **147** |
| whole + tiles, score 0.7, shape | 82.2% | 0.07 | 55.8% | 35.6% | 0.74 | 154 |

Matching, every variant: a person's other photos all at Not sure or above, 99% suggested from 5 examples (97.3% of the small ones, 100% from 8); no photo of another person named. The highest score of another person's photo, from 5 examples: 0.45 as before and with centres, 0.48 with `mirrored`.

So:

- **YuNet's default is `whole` + `tiles`, `score` at 0.7.** It finds about a quarter more faces on large photos, more than twice as many of the small ones, with a quarter fewer false boxes there and a third fewer on ordinary photos, at the cost of about 4 in 100 faces of ordinary photos (those YuNet scores 0.6 to 0.7) and about five times the time on a large photo.
- **`turns` and `shape` stay off.** `turns` found 1% more faces on ordinary photos and none on large ones, for a tenth more false boxes; `shape` dropped one false box in 400 pictures and some true faces. Both are there for an entry that needs them.
- **`mirrored` stays off.** It brought another person's photos closer, not the person's; it would also need the calibration measured again (0065 §9).
- **Centres stay off.** LFW has each person in one look, so they change nothing there; they are kept to be measured on a set with people in several looks before they become a default.

### 6. What is left

The steps that stayed off wait for a set that shows their case: drawings and patterns for `shape`, people in several looks for the centres. A better detector or recogniser in the catalogue gets the steps through its entry.

## Alternatives considered

- **Fixing YuNet and SFace in their runners.** Quicker, but every later model would need the same work again.
- **New contract methods for a view (`Look`, `EmbedWarp`).** Planned first; the runners are the only callers of a view, so the steps were built inside them and `contracts` did not change.
- **Tiling in the worker.** The worker would learn about boxes, which belong to Go (0065 §4).
- **The steps' version in the markers.** The repair at start restores a marker from the stored data whatever its version; the setting and the drop of the data first need no change to the markers.
- **A larger detector.** The detectors with a licence the app can ship (MIT, Apache 2.0) that are better on small faces are few. InsightFace's are research only. Tiles give a small detector the same reach, and the pipeline takes a better detector when one is found.
- **A quality model to filter faces.** Another download and another model call per face; it can be added later as one more filter.

## Consequences

- Detection costs more on large photos: a view decodes the picture again in the worker, up to six tiles; ordinary photos cost the same.
- Installing this version makes the faces of every photo already looked at again once, YuNet's steps having changed, and the face vectors with them; the rules by face are fitted again after.
- The catalogue's entries and `docs/models.md` carry the steps.
