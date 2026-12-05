# 0065: A person is recognised by face, on the tags the owner chooses

Status: Accepted; the owner asked for it on 2026-12-05, agreed the scope (photos only, no step that looks for people first) and boards 146 and 147. The models passed the gate of section 9; the least size of a face and the thresholds are proposals until the match runs on the owner's examples. Adds a second clue to how [0010](0010-typed-tags-and-character-identification.md) and [0044](0044-the-classifier-learns-rules-not-models.md) learn a person tag; uses the person kind of [0049](0049-tag-identity-aliases-and-relations.md).

## Context

The owner has ten photos of a cosplayer and wants the others found. A person tag already learns from five confirmed pictures (0044), but on the vector of the whole picture: it follows the costume, the set and the shoot as much as the person. The same cosplayer in another costume scores low, and another person in the same costume scores high. Nothing in the app finds a face or compares two.

Most of the library is drawn. Models that find and compare faces are trained on photos; on drawings they find little, and what they find is noise.

## Decision

### 1. What it is, and what it is not

**A person tag the owner switches on is also matched by face.** The faces in the tag's confirmed pictures are its examples; a photo with a face like them gets the tag as a suggestion in Review, beside what the whole picture suggests.

- **Only on tags the owner chooses.** A tag has a switch, Recognise by face, off at first, offered on the person kind only.
- **Nothing is looked for until a tag asks.** While no tag has the switch on, no face is found and no face is compared.
- **No one is recognised that the owner did not name.** Faces are never grouped into unknown people, and nothing asks who a face is.
- **Nothing leaves the computer** ([0016](0016-privacy-local-and-remote-producers.md), [0032](0032-no-reverse-lookup.md)). The boxes and the faces' vectors are not in the export, the metadata files, the MCP tools or `rl`. A suggestion's list of producers says `face_match`, as it says `classifier`, and no more.

### 2. Two purposes, two models, chosen as the others are

| Purpose         | Role              | Contract                   | Does                                                             |
|-----------------|-------------------|----------------------------|------------------------------------------------------------------|
| Find faces      | `detector:face`   | `contracts.FaceDetector`   | A picture in; each face's box, score and five points out         |
| Recognise faces | `recogniser:face` | `contracts.FaceRecogniser` | A face cut out and set straight in; one vector of unit length out |

Each is a catalogue entry with a role, downloaded and chosen on Settings › Models in a section of its own, Faces, as every other model is ([0047](0047-phase-4-fast-models.md) §15, [0059](0059-model-contracts-and-search-by-meaning.md)). A new recogniser waits as Pending until its vectors are made, as a new image model does. The roles do not start with `embedder:`: every `embedder:` role is the picture's embedding model to the registry, the merge and the vectors' clean-up.

**The catalogue has one detector and two recognisers**, as the gate left them (section 9):

| Entry           | Role              | Is                                                                 | Licence                                |
|-----------------|-------------------|--------------------------------------------------------------------|----------------------------------------|
| `yunet-2023mar` | `detector:face`   | YuNet, OpenCV's small detector, 0.2 MB; the default                | MIT, with its own copyright line       |
| `sface-2021dec` | `recogniser:face` | SFace, OpenCV's recogniser, 128 numbers, 39 MB; the default        | Apache 2.0                             |
| `auraface-v1`   | `recogniser:face` | AuraFace, fal's ResNet-100, 512 numbers, 261 MB; the larger choice | Apache 2.0; its `glintr100.onnx` alone |

Each licence was read from the model's own repository on 2026-12-05 and its text's SHA-256 is in the entry (0047 §11); YuNet's text, which names its author, is kept with the app and written beside the model. AuraFace's repository also holds a detector and other models of InsightFace's under other terms; the app downloads none of them. InsightFace's own models (SCRFD, ArcFace) are for non-commercial research only and are not in the catalogue.

A recogniser's trust is 0.85, at the taggers' rank in the merge (section 7). Each entry has a known-answer check ([0047](0047-phase-4-fast-models.md) §1) on a photograph in the public domain, Alexander Gardner's portrait of Abraham Lincoln of 1863: the detector finds its one face where the reference has it and none in a drawn landscape; a recogniser gives the reference's vector for that face, which the check hands it, so it needs no detector.

Everything particular to a model is in its entry: the strides and the outputs' names the boxes are read from, the five points' places in the recogniser's picture, the least score.

### 3. Which pictures

In this order:

1. **Photos.** The detector's role is conditional, as the photo tagger's is (0047 §3): it runs where the medium is photo (0.5 or more), where photo is confirmed, or where a folder's rule says always. A drawing is never looked at.
2. **And every picture confirmed for a tag with the switch on**, whatever its medium: an example is never lost to a wrong guess of the medium.
3. **Faces large and clear enough get a vector**: the detector's score at the entry's least or more, and the box's shorter side at least 40 px of the picture the worker read. The twenty largest of a picture at most. The least score is the detector's own: its runner keeps no face under its entry's `least` (0.6 for YuNet), so every stored face has it, and Go holds the other two (`faces.Stored`).

No model decides beforehand whether a picture shows a person. The detector is that test, and it is far cheaper than anything that could run before it; a test in front would lose every photo it got wrong, unseen.

**The count of faces is kept for each picture looked at**, none included: it is what makes a picture done. It means a face can be seen, not that a person is shown: someone seen from behind counts as none.

**The two models run on the scheduler of the other models** (0047 §17), after every model that describes a file, and only while a tag has the switch on and a detector holds its role. The examples of step 2 get their jobs first, so a tag switched on has its faces before the photos are through; the photos follow by the detector's cursor. The recogniser reads a picture once the detector in its role has looked at it. A picture the worker cannot decode fails for good, as it does for a tagger.

### 4. The worker and Go

| Part   | Does                                                                                                                                                     |
|--------|----------------------------------------------------------------------------------------------------------------------------------------------------------|
| Worker | `detect`: the picture through the model, its outputs as they are, the picture's size after orientation. `embed` of a picture warped by a matrix it is given |
| Go     | The boxes read from the outputs, overlapping boxes dropped, the matrix from the five points, which faces count, the examples, the rules, the evidence    |

The worker never sees a box, a tag or an example (0044). `internal/faces` holds the Go part, pure and fuzzed: the outputs are a model's, and no offset in them is trusted.

A face's box and points are kept as fractions of the picture after orientation, so a stand-in ([0056](0056-stand-in-images-for-more-formats.md)) and its original agree.

### 5. What is stored

In `vectors.db` ([0027](0027-embeddings-in-their-own-file.md)), which can be made again from the files:

| What             | Where                                                                                             |
|------------------|---------------------------------------------------------------------------------------------------|
| A picture's faces | Table `faces`: the detector, the file, the face's number from 1, its box, score and points         |
| A picture looked at | Table `faces_seen`: the detector, the file, the size of the picture the detector read, the count of faces, none included |
| A face's vector  | Table `vectors`, under the recogniser's id, view kind `face`, the view's index the face's number  |

A picture looked at carries the detector's marker in its evidence, with the count, as an embedded picture carries the embedder's. A face's vector has the recogniser's marker, under the face's view, and the picture one more row of the recogniser's (kind `faces`) that says it is read, with how many faces got a vector, none included: it is what makes a picture done for the recogniser. None of these rows names a tag, and writing one leaves the file's merge alone. When a file's bytes change they go with its other evidence of the models, and it is looked at again. At start the repair of `vectors.db` (0027) compares the markers with what the file holds, as it does an embedder's: a detector's with the pictures it looked at, a recogniser's with its vectors.

A picture's faces put again take its faces' vectors with them, since a vector is named by its face's number; the recognisers' rows of the picture go in the same step, so they read it again. A new detector or recogniser makes its part again; removing a model on Settings › Models removes what it made. Switching the last tag off stops the work and keeps what was made, so switching one on again costs nothing.

**A recogniser that leaves its role takes what the match made of it.** Replaced by the pending one or removed, its rules and its `face_match` evidence are deleted, in steps in the classifier's pass, and the files they were on are merged again: Review never shows a match by a model that no longer holds the role. Its vectors go with the clean-up of `vectors.db`. This is the decision for faces only; the classifier's rules and evidence on an image model that was replaced stay stored and are not counted (0047 §8). A recogniser that is only disabled for a while still holds the role and keeps everything.

**A recogniser chosen while no tag has the switch on.** Nothing is computed until a tag asks, so a pending recogniser could wait for ever. With no face vector of the recogniser in the role there is nothing to make again, and the new one takes the role at once. With vectors to make again it stays Pending, and its line in the Queue says it waits for a tag (`face_tag`); once a tag asks it reads the faces and takes the role. The data of the one in the role is kept meanwhile, as when the last tag is switched off.

### 6. The switch

`tags.by_face`, set by `SetTagByFace`, refused on a tag that is not a person (`tag_face_not_person`). One step of undo. It is part of the vocabulary's export and import.

### 7. The match

A second classifier on the recogniser's vectors, with the fitting and the scoring of 0044 as they are:

- **The owner's answer comes first.** In the viewer a face can be said to be a person, or not to be (section 8). A face said to be the tag's person is its example; one said not to be is a negative and never an example. The answer is kept in `library.db` by the face's box, not its number, so it holds when the detector changes: it is the found face that overlaps the box by half or more.
- **The examples without an answer.** A confirmed picture with one face gives that face. In a confirmed picture with several, the face nearest the faces already taken is the person's, if it is clearly nearer than the next; else the picture gives none. Until one-face pictures gave three faces, pictures with several wait.
- **The rule** from five faces: the centroid, then the linear rule from five rejections. A rejected picture gives as a negative its face most like the examples; a face said not to be the person is one in any picture. The background is 2,000 other faces, of pictures not confirmed for the tag, picked by a seed of the tag.
- **A picture's score is its best face's**, as a file's is the best of its views.
- **The evidence**: producer `face_match`, model the rule's kind and the recogniser's id, from 0.5, as the classifier's `tag_scores` with one thing more: for each tag the box of the face that gave the score, which is what Review's Why and the viewer show. In the merge it is rank 4 with the taggers, capped at 0.8, at the trust of the recogniser's entry: a face says more about who is shown than the whole picture does, and less than what the post or the file's own metadata say. A face alone suggests the tag from about 0.71; under that it is a Not sure item.

The whole-picture rule of 0044 stays for the tag; the two are separate evidence and the merge joins them.

**It runs in the classifier's pass, off the same tickets** (0047 §8): a tag due, by an answer in Review, a tag set by hand, its switch, an answer for a face, an undo or a redo of any of these, or the faces of its confirmed or rejected pictures read, is fitted again by both, and its ticket cleared after both wrote. A rejected picture whose faces are read after the rejection so becomes a negative at once. The rule is kept with the classifier's rules, under the recogniser's id. New faces are scored against every rule as they are read. A tag with the switch off, or no longer a person, loses its rule and its evidence at its next ticket. A new detector or recogniser marks every tag with the switch on due. The match needs the image model in its role too: the classifier's pass does not run without it, and without it no photo is known to be one.

**The tag's panel reads how the tag stands** (`TagService.Scoring`): the face models missing, fewer than five example faces, the photos still being looked at, or matching by a centroid or a linear rule; with how many of the confirmed pictures gave a face, how many faces, and how many pictures gave none and why: no face that counts, several faces with too few examples yet, several faces none clearly the person, or not looked at yet. These numbers are those of the tag's last fit, kept with the match's settings (`faces.stand`), so the read gathers no tag's pictures; a tag not fitted yet has the count of its confirmed pictures, all still to be looked at, and Due says a newer fit is on its way. With them: how many pictures the detector has still to look at (the photos by its condition and the examples, less those looked at and those it failed on for good) and how many the recogniser has still to read, each one count in `library.db` (`CountDescribeLeft`: a pass over the files' rows, answered from the indexes), made at most every five seconds. A picture the image model has not read is not known to be a photo, and is not counted until it is.

### 8. What the owner sees

Boards 146 and 147 (Tags and review).

- **The tag's panel**: the switch, and under it one line of state: the models are missing (with the way to Settings › Models), how many of the confirmed pictures have a face that counts, how many more are wanted, or that it is matching.
- **Settings › Models**: the section Faces with its two purposes.
- **Review and Images for a tag**: the source reads as the image model's does, the face model named, "your examples"; Why shows the matched face cut out of the picture and its score.
- **The viewer** (board 147): a photo looked at has a part Faces in the panel, a row for each face. The boxes are drawn on the picture on request: while the pointer is on the part, or with Show on the picture on. A face is yours (named by you), suggested or no one's. From a face: This is…, Not this person, and Find pictures with this face, which ranks the library by that one face and stores nothing. With no tag switched on there is no such part.
- **The tag's panel** also shows the faces the tag is recognised by, each with the way to its picture and Not this person.
- **The Queue**: a line for each of the two models; with no tag switched on they say what they wait for.

**What the screens read.** One call gives a picture's faces (`TagService.FileFaces`): each with its box, the detector's score, whether it counts and is read, the owner's answers for it, and the tag the match suggests for it; or why there is nothing to show: no tag switched on, no detector, no photo, not looked at yet, or failed: the detector failed on the picture for good, with the failure's code. A picture whose faces were found and the recogniser failed on for good is ready, with the code, and its faces that count are marked as not to be read, apart from those not read yet. A suggestion is named on the face that gave the tag's score on the picture, from the merge's Not sure floor, and not for a tag rejected on the picture. `TagService.FacesUsed` gives a page of a tag's example faces and the confirmed pictures that gave none, by why. `LookalikeService.FindSimilarFace` is Find pictures with this face: an exact scan of the recogniser's face vectors, read for the call, in a scope as find similar's, each picture with the box of its face most alike.

**A face's cut-out is the picture's own thumbnail behind a square frame**, placed so that the box and a margin fill it (`frontend/src/facecrop.ts`). No picture of a face is made, stored or served: there is nothing more to keep in step, to delete with the file or to leave the machine. The price: a small face in a large picture is soft at 72 px, being cut from the large thumbnail and not from the file.

### 9. The gate

After the worker and the runners were built and before anything is stored: both recognisers on a scratch folder of public photos, never the owner's folders. Had neither separated people, the work would have stopped there.

**Both passed.** 240 photos of Labeled Faces in the Wild, 30 people with 8 each, through the real worker and the catalogue's entries (`internal/models/real_faces_test.go`). YuNet missed no face. For each person a rule from 5 faces, as section 7 makes one, was scored against that person's other 3 faces and against everyone else's:

| Recogniser | Size   | Cosine, same person (5th, 50th hundredth) | Different people (50th, 95th) | Best cut | The person's faces found | Others refused |
|------------|--------|-------------------------------------------|-------------------------------|----------|--------------------------|----------------|
| SFace      | 39 MB  | 0.56, 0.77                                | 0.12, 0.27                    | 0.34     | 100 %                    | 99.28 %        |
| AuraFace   | 261 MB | 0.48, 0.71                                | 0.07, 0.18                    | 0.26     | 100 %                    | 99.61 %        |

Face against face, without a rule, the cosines of one person lie at 0.44 to 0.81 for SFace and 0.32 to 0.76 for AuraFace (5th to 95th hundredth), those of two people at 0.25 and 0.16 or less (95th).

**The match end to end** (`internal/app/real_faces_test.go`, the same set, 10 people with 8 photos, through the app's jobs on in-memory stores): each person confirmed on 5 photos, the tag's rule fitted as section 7 says, and the other 3 photos scored. Of 30 such photos SFace named 26 at Not sure or more, 10 of them as suggestions, and AuraFace 25 and 11; of 720 pairs of a person and another person's photo neither named one. The scores of a rule of five faces are careful, 0.5 to 0.8: most of a person's photos start as Not sure, and move up as the examples grow.

**The scores fall as the other faces grow** (`TestTheFaceMatchsScoresWithTheRealModels`, a report that changes nothing): SFace on 30 people with 20 photos each, the last 5 of each looked for, 580 faces of other people as each rule's background in place of the 75 above.

| Confirmed | The rule's score of the person's own photos (5th, 50th, 95th hundredth) | Of other people's (95th, highest) | Own photos at Not sure or more | Suggested | Suggested at a trust of 0.95 under a cap of 0.9 |
|-----------|--------------------------------------------------------------------------|-----------------------------------|--------------------------------|-----------|--------------------------------------------------|
| 5         | 0.16, 0.32, 0.44                                                         | 0.01, 0.05                        | 0 %                            | 0 %       | 0 %                                              |
| 8         | 0.26, 0.50, 0.63                                                         | 0.01, 0.05                        | 51 %                           | 0 %       | 4 %                                              |
| 15        | 0.55, 0.81, 0.89                                                         | 0.01, 0.08                        | 97 %                           | 83 %      | 89 %                                             |

Of 4,350 pairs of a person and another person's photo none was named in any row. The people are told apart by a wide margin at every size; what holds the match back with few examples is the calibration against many weak negatives, which puts a person's own photos under the evidence's floor of 0.5, not the recogniser's trust or the rank's cap. This is open: the constants stand until the owner decides (plan).

**SFace is the default recogniser**: it does about as well as AuraFace on this set at a seventh of the download. AuraFace is offered as the larger choice. The set is an easy one, press photos of faces turned to the camera; the thresholds of the match are not taken from it but fitted on the owner's examples, as the classifier fits its own (section 7).

## Limits

- **A face hidden, masked or turned away is not found**, and heavy make-up or a prosthetic moves a face's vector. Such pictures are left to the whole-picture rule.
- **Drawings are out.** A drawn face of a real person is not matched.
- **People who look alike overlap**, as characters do; rejections move the boundary.
- **Ten examples in one costume and one light** make a narrow rule. Examples from different shoots widen it more than more of the same.

## Alternatives considered

- **OpenCV for the detector.** It would bring the reading of YuNet's outputs ready-made, and a large native dependency with it. The models are plain ONNX files the worker already runs; the reading is a small, tested piece of Go.
- **InsightFace's models.** The most accurate, and not licensed for anything but non-commercial research.
- **A model that first says whether a person is shown.** Costs more than the detector and loses what it gets wrong; section 3.
- **Grouping every face and asking who each group is.** Finds people the owner did not ask about; against section 1.
- **Reading the boxes in the worker.** Each detector family reads differently; that is a model's particular, which belongs to its entry and to Go.
- **A setting for the whole library in place of a switch on the tag.** The owner wants it on chosen tags only.

## Consequences

- The worker gains a method, an input kind and several outputs from one run; the protocol's version stays.
- `vectors.db` gains a table and a view kind; `library.db` a column on `tags` and a table of the owner's answers for faces. Both through new migrations.
- The design system gains a component for a mark on a picture, FaceBox, and the viewer a layer over the picture.
- A new producer, listed wherever producers are: the merge, Review's sources and Why, the census, the public JSON's golden files.
- Two more models to download, and the detector's pass over every photo once a tag is switched on.
