# 0074: The face pipeline: views, filters, embed views and matchers

Status: Proposed (the owner agreed the plan and the diagram on 2026-12-09; nothing built yet). Changes how [0065](0065-recognising-a-person-by-face.md) §3, §4 and §7 find, read and match faces; what is recognised, when, and what the owner sees stay as 0065 says. The plain account is [docs/faces.md](../faces.md); the diagram is [docs/diagrams/faces.svg](../diagrams/faces.svg).

## Context

The owner finds faces missed, false faces, and people not matched or matched wrongly. In 0065's code:

- **Missed.** The detector sees a photo once, letterboxed to its input (640 px for YuNet). On a 6000 px photo, a face under about 90 px is lost, so the least side of 40 px is never the real limit. There is only one upright pass.
- **False.** Boxes are kept from a score of 0.6, and nothing checks that the five points form a face.
- **Matched.** A tag has one centre (or one linear rule), so a person in different looks is covered only near the average. Each face has one embedding.
- **Not measured.** The gate's set ([0065](0065-recognising-a-person-by-face.md) §9, LFW) has large faces turned to the camera, so it shows none of these.

Fixing these one model at a time would tie each fix to YuNet and SFace. The owner asked for a generic implementation.

## Decision

### 1. A model answers one view; Go does the rest

The runners are cut down to two primitives in `contracts`:

- `FaceDetector.Look`: one picture and one warp matrix in, faces placed in the picture's frame out;
- `FaceRecogniser.EmbedWarp`: one picture and one warp matrix in, one vector out.

The worker's `detect` and `embed` of a `warp` input already do both, so the worker and the protocol do not change. `Detect`, `DetectIn` and `Embed` keep their signatures and become calls of the pipeline, so the app's jobs, the stores and the UI do not change.

### 2. The pipeline is made of steps, each with a name and a version

All steps live in `internal/faces/pipeline`. They are pure and fuzzed, and pass a conformance suite (`facetest`) through `suite.Run`, as the sequence finders do.

| Part | Step kind | Steps |
|---|---|---|
| Detection | `ViewPlanner` | `whole`; `tiles` (overlapping tiles on a large picture, at a scale where the least face stays large enough for the model, up to a cap); `turns` (90° and 270°, only when the views before found none); `region` (a box the owner drew, 0065 §8) |
| | join | each view's faces placed back in the picture; a box cut by a view's edge gives way to one held whole; overlaps dropped (`faces.Keep`) |
| | `FaceFilter` | `score`; `shape` (the five points plausible); `size` (`LeastSide`); `largest` (`MostFaces`); each drop with a reason code |
| Embedding | `EmbedView` | `aligned` (today's matrix from `faces.Align`); `mirrored` (the same, flipped) |
| | combine | the views' vectors averaged, then of unit length: one vector per face, as stored today |
| Matching | `FaceMatcher` | `centroid` and `linear` (0065 §7); `centres` (k centres by k-means over the examples once they are enough; a face scores its nearest; the veto of the linear rule applied to each) |

The owner's marks (Not a face, a face drawn) are applied as today.

### 3. The steps are chosen by the catalogue entry

A detector's entry's `faces` part gains `pipeline` (`views`, `filters`, each a step's name with its settings). A recogniser's entry gains `embed`. An entry without them gets Go's defaults, so a new model in the catalogue gets the whole pipeline.

### 4. A step's change runs again only its part

The detector's marker names its steps' names, versions and settings, and so does the recogniser's. `classify.FaceVersion` takes the matcher's version. A changed part is made again by the repair 0027 and 0065 §5 already run, and the parts after it follow.

### 5. A step is kept only if it measures better

`internal/faces/facebench` runs any entry's pipeline over labelled public photos in a scratch folder named by an environment variable, never the owner's. It reports:

- the faces found, by size, and the false boxes per picture, on photos and on drawings;
- the match table of 0065 §9.

The first run expresses today's behaviour as a pipeline and must give today's numbers. A new step becomes a default only if its own column improves and no photo of another person is named. The numbers are recorded here, and a recogniser whose embed views change has its `match` and `group` recalibrated by the method of 0065 §9.

### 6. The order of work

1. This decision, the diagram and [docs/faces.md](../faces.md).
2. The benchmark and its baseline.
3. The pipeline with today's steps, results unchanged.
4. `tiles`, then `turns`; `shape` and a measured `score`; `mirrored` with the recalibration, then `centres`.

Each is its own merge.

## Alternatives considered

- **Fixing YuNet and SFace in their runners.** Quicker, but every later model would need the same work again.
- **Tiling in the worker.** The worker would learn about boxes, which belong to Go (0065 §4).
- **A larger detector.** The detectors with a licence the app can ship (MIT, Apache 2.0) that are better on small faces are few. InsightFace's are research only. Tiles give a small detector the same reach, and the pipeline takes a better detector when one is found.
- **A quality model to filter faces.** Another download and another model call per face. The shape check and the score come first; a quality step can be added later as one more filter.

## Consequences

- Detection costs more on large photos (up to the cap of tiles) and on photos with no face (two more views). Embedding costs two recogniser runs per face once `mirrored` is on.
- Changing the defaults re-reads the photos once, by the markers.
- The catalogue's entries and `docs/models.md` gain the pipeline's settings.
