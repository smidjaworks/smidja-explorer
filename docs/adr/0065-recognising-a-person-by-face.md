# 0065: A person is recognised by face, on the tags the owner chooses

Status: Accepted; the owner asked for it on 2026-12-05, agreed the scope (photos only, no step that looks for people first) and boards 146 and 147, and on 2026-12-07 board 156 (Not a face, and a face drawn by hand; section 8). The models passed the gate of section 9; the least size of a face and the thresholds are proposals until the match runs on the owner's examples. Adds a second clue to how [0010](0010-typed-tags-and-character-identification.md) and [0044](0044-the-classifier-learns-rules-not-models.md) learn a person tag; uses the person kind of [0049](0049-tag-identity-aliases-and-relations.md). How the faces are found, read and matched step by step, for every model, is [0074](0074-the-face-pipeline.md); the plain account is [docs/faces.md](../faces.md).

## Context

The owner has ten photos of a cosplayer and wants the others found. A person tag already learns from five confirmed pictures (0044), but on the vector of the whole picture: it follows the costume, the set and the shoot as much as the person. The same cosplayer in another costume scores low, and another person in the same costume scores high. Nothing in the app finds a face or compares two.

Most of the library is drawn. Models that find and compare faces are trained on photos; on drawings they find little, and what they find is noise.

## Decision

### 1. What it is, and what it is not

**A person tag the owner switches on is also matched by face.** The faces in the tag's confirmed pictures are its examples; a photo with a face like them gets the tag as a suggestion in Review, beside what the whole picture suggests.

- **Only on tags the owner chooses.** A tag has a switch, Recognise by face, off at first, offered on the person kind only.
- **Nothing is looked for until a tag asks.** While no tag has the switch on, no face is found and no face is compared.
- **No one is recognised that the owner did not name.** The app never says who a face is. The faces no one is named for are shown in groups of faces that look alike, without a name until the owner gives one ([0070](0070-the-faces-view-and-groups-of-unnamed-faces.md)).
- **Nothing leaves the computer** ([0016](0016-privacy-local-and-remote-producers.md), [0032](0032-no-reverse-lookup.md)). The boxes and the faces' vectors are not in the export, the metadata files, the MCP tools or `smidja`. A suggestion's list of producers says `face_match`, as it says `classifier`, and no more. A search by `person:` in the window finds the pictures the match suggests (section 8); through the MCP tools and `smidja` it finds the tag alone, so no face match leaves the window.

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

Everything particular to a model is in its entry's `faces` part: the strides and the outputs' names the boxes are read from, the least score, the five points' places in the recogniser's picture (`template`), and the recogniser's calibration of the match (`match`, section 7): `half`, the cosine of a face to the centre of a person's example faces at which it is as likely the person as not, and `slope`, how fast that rises. SFace has a half of 0.50 and AuraFace of 0.47, both a slope of 8. A recogniser's entry without a whole `match` is not run; one installed before the catalogue had it takes the built-in entry's.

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
| Worker | `detect`: the picture through the model, or a part of it warped by a matrix it is given (a face drawn, section 8), its outputs as they are, the picture's size after orientation. `embed` of a picture warped by a matrix it is given |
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

A second classifier on the recogniser's vectors, with the rules, the evidence and the pass of 0044, and a calibration of its own:

- **The owner's answer comes first.** In the viewer a face can be said to be a person, or not to be, or not to be a face at all (section 8). A face said to be the tag's person is its example; one said not to be is a negative and never an example. The answer is kept in `library.db` by the face's box, not its number, so it holds when the detector changes: it is the found face that overlaps the box by half or more.
- **The examples without an answer.** A confirmed picture with one face gives that face. In a confirmed picture with several, the face nearest the faces already taken is the person's, if it is clearly nearer than the next; else the picture gives none. Until one-face pictures gave three faces, pictures with several wait.
- **A face taken so is shown as the person, and nothing is stored for it.** In the viewer the face of a confirmed picture that this pick takes without an answer carries the tag's name, with a note that it is by the picture's tag (section 8). It is read from the pick each time and never written among the owner's answers: with the tag off the picture, or its switch off, the face is no one's again, and the owner's No for the face makes the pick leave it. A person tag without the switch names no face: nothing looks for faces for it, and in a picture of several people the one face found would be named wrongly.
- **The rule** from five faces: the centroid, then the linear rule from five rejections. A rejected picture gives as a negative its face most like the examples; a face said not to be the person is one in any picture.
- **A face's score does not depend on how many other faces the library has.** The picture classifier calibrates a rule by Platt scaling against the library's background (0047 §8); for faces that fit is led by the count of the other faces, five examples against hundreds or two thousand, and put a person's own photos under the evidence's floor (section 9). So the match is not fitted against other faces at all (`classify.FitFace`): a face's score is the recogniser's own calibration of a cosine, as a phrase rule's is its embedding model's: sigmoid(`slope` × (cosine − `half`)), the two numbers from the recogniser's entry (section 2), the cosine that of the face to the rule's vector. The half is the evidence's floor: a face under that cosine is not written. No background is read.
  - **The centroid's vector** is the examples' mean, of unit length.
  - **The linear rule's vector** is the vector nearest that mean under which no negative scores more than 0.3 (`classify.RejectedCeiling`): the centroid, less what the rejected faces share with it, found by Hildreth's method. A face rejected as a wrong match so falls well under the floor, and other faces of the same look-alike with it; the person's own faces lose only what they share with the rejected ones. Rejections that were no match change nothing.
  - **Not taken.** A lower floor for faces would be fitted to one size of background and wrong at another. A logistic regression of the examples against the negatives and the background, the classes weighted to the same total and its own probability taken as it is, also holds still as the background grows, and found the person's own photos as well; on the photos of section 9 it named one of 4,350 pairs of a person and another person's photo for SFace (0.53), where the rule above names none, and it is a fit more with a background to read. A Platt fit with equal class weights over it gave fewer suggestions from five examples.
- **A picture's score is its best face's**, as a file's is the best of its views.
- **The evidence**: producer `face_match`, model the rule's kind and the recogniser's id, from 0.5, as the classifier's `tag_scores` with one thing more: for each tag the box of the face that gave the score, which is what Review's Why and the viewer show. In the merge it is rank 4 with the taggers, capped at 0.8, at the trust of the recogniser's entry: a face says more about who is shown than the whole picture does, and less than what the post or the file's own metadata say. A face alone suggests the tag from about 0.71, a cosine 0.11 over the half; under that it is a Not sure item.

The whole-picture rule of 0044 stays for the tag; the two are separate evidence and the merge joins them.

**It runs in the classifier's pass, off the same tickets** (0047 §8): a tag due, by an answer in Review, a tag set by hand, its switch, an answer for a face, an undo or a redo of any of these, or the faces of its confirmed or rejected pictures read, is fitted again by both, and its ticket cleared after both wrote. A rejected picture whose faces are read after the rejection so becomes a negative at once. The rule is kept with the classifier's rules, under the recogniser's id. New faces are scored against every rule as they are read. A tag with the switch off, or no longer a person, loses its rule and its evidence at its next ticket. A new detector or recogniser, another version of the fitting (`classify.FaceVersion`, kept apart from the picture classifier's) or another calibration in the recogniser's entry marks every tag with the switch on due (the setting `faces.fitted` names all of them), so no rule fitted one way is scored the other. The match needs the image model in its role too: the classifier's pass does not run without it, and without it no photo is known to be one.

**The tag's panel reads how the tag stands** (`TagService.Scoring`): the face models missing, fewer than five example faces, the photos still being looked at, or matching by a centroid or a linear rule; with how many of the confirmed pictures gave a face, how many faces, and how many pictures gave none and why: no face that counts, several faces with too few examples yet, several faces none clearly the person, or not looked at yet. These numbers are those of the tag's last fit, kept with the match's settings (`faces.stand`), so the read gathers no tag's pictures; a tag not fitted yet has the count of its confirmed pictures, all still to be looked at, and Due says a newer fit is on its way. With them: how many pictures the detector has still to look at (the photos by its condition and the examples, less those looked at and those it failed on for good) and how many the recogniser has still to read, each one count in `library.db` (`CountDescribeLeft`: a pass over the files' rows, answered from the indexes), made at most every five seconds. A picture the image model has not read is not known to be a photo, and is not counted until it is.

### 8. What the owner sees

Boards 146, 147 and 156 (Tags and review).

- **The tag's panel**: the switch, and under it how the tag stands, a sentence a line: a face model or the image model is missing (with the way to Settings › Models), how many photos are looked at, how many of the confirmed pictures have a face that counts and how many more are wanted, or from how many faces it matches and which pictures gave none.
- **Settings › Models**: the section Faces, the last, with its two purposes.
- **Review**: the source reads as the image model's does, the face model named, "your examples"; Found from has the face model; Why shows the matched face cut out of the picture at 72 px beside its score. Images for a tag ranks by the whole picture, as before.
- **The viewer** (board 147): a photo looked at has a part Faces in the panel, a row for each face. The boxes are drawn on the picture on request: while the pointer is on the part, or with Show on the picture on. A face is yours (named by you), the person's by the picture's tag, suggested or no one's. One by the picture's tag is drawn as yours, its row saying By the picture's tag where an answer says You said so; it is already the person, so its button is Change, as on a face the owner named, and its menu has This is… and Not this person, which stores the owner's No for the face; it offers no Yes. From a face: This is… (a person chosen or made in a field under the rows; a person with the switch off gets it switched on), Not this person, Clear the answer, and Find pictures with this face, which opens find similar's tab ranked by that one face, the matched face under each picture, and stores nothing. A suggested face's row has Yes and Not <name> side by side, and the keys Y and R answer the face opened (board 213). The key P shows and hides the boxes (F is Fit); the choice is kept with the panel's folds. The layer of the boxes has the drawn picture's box and each box is turned and flipped into it (`frontend/src/faceplace.ts`), so lines and names keep their size at any zoom. With no tag switched on, and for a drawing, there is no such part; a photo not looked at yet says it waits.
- **The tag's panel** also shows the faces the tag is recognised by, fifty at first, each with the way to its picture and Not this person, and a button for the pictures that gave no face, by why.
- **A person tag in a list** (the sidebar's Tags, the tag manager's table) shows one of its faces, round at an icon's size, in place of the kind's icon once the switch is on, and how many pictures wait for it in Review found by face, which opens Review on them.
- **The Queue**: a line for each of the two models; with no tag switched on they say what they wait for.
- **Search** (board 159, [0045](0045-phase-3-merge-review-and-search.md)): `person:` finds a person tagged or recognised by face, the match's Suggested ones only, read from the stored suggestions; each picture found says how (Tagged, By face with the face's score, both) and draws the matched face's box dashed; the strip counts the tagged, those by face and the Not sure ones, with Only by face and Review; with the switch off or no face models the tag alone, and a banner says why.

**What the screens read.** One call gives a picture's faces (`TagService.FileFaces`): each with its box, the detector's score, whether it counts and is read, the owner's answers for it, the tag it is taken for, and the tag the match suggests for it; or why there is nothing to show: no tag switched on, no detector, no photo, not looked at yet, or failed: the detector failed on the picture for good, with the failure's code. A picture whose faces were found and the recogniser failed on for good is ready, with the code, and its faces that count are marked as not to be read, apart from those not read yet. A suggestion is named on the face that gave the tag's score on the picture, from the merge's Not sure floor, and not for a tag rejected on the picture, nor for the tag the face is taken for.

**The tag a face is taken for** (`FileFace.Taken`, `internal/app/facetaken.go`) is the pick of section 7 itself, `faces.Pick`, for each tag recognised by face and confirmed on the picture, the owner's answers for the face left out: a face the owner said is a person is named by that answer alone. The picture alone settles it when it has an answer or one face left to choose, which costs no read beyond the picture's own faces and vectors. A picture with several faces left needs the tag's other examples: those the tag's last fit picked are kept in memory, a face's number for each confirmed picture, and are used while the tag is not due; a tag that is due, or not fitted since the app started, has its confirmed and rejected pictures gathered as a fit gathers them, their faces and vectors and no others, with no rule fitted and nothing scored, and what a tag not due gave is kept. A face two tags take is shown as the one whose match scores that face higher, then the one with the lower ID. `TagService.FacesUsed` gives a page of a tag's example faces and the confirmed pictures that gave none, by why. `LookalikeService.FindSimilarFace` is Find pictures with this face: an exact scan of the recogniser's face vectors, read for the call, in a scope as find similar's, each picture with the box of its face most alike.

**Not a face, and a face drawn by hand** (board 156, agreed 2026-12-07):

- **Not a face is the last item of every face's menu**, after a divider, in the box's and the row's, one too small to be read included. It is one step of undo, whose toast says so with Undo. The face leaves the part and the picture at once; the part counts what is left, and a line says how many are marked not a face, with Show: listed, each is a row of its own (the cut-out, the note Not a face, It is a face, which takes the answer back), and its box is drawn dotted, as an unread face, a mark never pressed.
- **A face marked not a face is no face anywhere**: never shown, counted, read by the recogniser, matched, grouped ([0070](0070-the-faces-view-and-groups-of-unnamed-faces.md)), found by Find pictures with this face, or taken as an example or a negative. The owner's Yes for it in `tag_faces` is taken back in the same step (a face that is no face is no one's, board 212); the tag stays on the picture, its No answers stay, and an undo brings the face and its Yes back. Not a face is also on the People page (ADR [0070](0070-the-faces-view-and-groups-of-unnamed-faces.md) §4), on many faces in one step.
- **The answer is the picture's, by the box**, in `library.db`'s `face_marks` with undo, as the answers for faces are: a face the detector finds again, or a new detector's box that overlaps it by half or more, is the same face and stays out. It is kept in `library.db` and not in `vectors.db`, since it is the owner's work and `vectors.db` is made again from the files. The face keeps its number and its place among the picture's faces in `vectors.db`, and any vector it had; it is declined as the faces are read (`faces.Marked`, `internal/app/facemarks.go`), so taking the answer back is at once and reads nothing again.
- **Draw a face** (Shift P) ends the part Faces, on every photo the detector looked at, one where it found no face included; a picture not looked at yet, or no photo, has no part and nothing is drawn on it (a drawn face of a character would teach a person tag from art). It is drawn in three steps: the picture takes a crosshair and the part says Drawing a face, with Stop and the keys; a drag draws a box from the press to the pointer, a face no one is named for in its strong state; letting go keeps the box and opens the face's menu at the pointer. One box per press. Escape while drawing stops it, before the viewer's Back; Escape at the menu of the face just drawn removes it. Turned, flipped or zoomed, the box is drawn where the pointer is and stored in the picture's own frame (`pictureBox`, `frontend/src/faceplace.ts`).
- **A box drawn is refused** when its shorter side is under 40 px of the picture the detector read, the least a face is read at (section 3): the part says so and the drawing goes on; on a face found or drawn already, the same face; or on a photo the detector has not looked at. There are no handles to move or size a box drawn: to change it, Remove this box and draw again.
- **A face drawn is the owner's from the start.** It is kept in `face_marks` with its box and, when the detector found the face inside it, its five points; and in `vectors.db` among the detector's faces of the picture, after them (`VectorStore.AddFace`, `contracts.Face.Drawn`), with a score of 1, so the recogniser reads it, the match scores it and the groups take it as any face found. Its row says Drawn by you, and its menu has Remove this box in place of Not a face. When the detector looks at the picture again its faces drawn are put after the new ones; a face drawn whose mark is removed or undone keeps its place and is declined, so an undo brings it back with its vector.
- **The detector looks inside a box drawn for the face's points**, which the recogniser needs to set the face straight: the square round the box, its longer side widened by half, warped into the detector's input (`detect` of a `warp`), at half the entry's least score; the face it finds whose middle is in the box, overlapping it most, gives the points (`faces.Region`, `PlaceIn`, `Inside`). The box stays the owner's. With none found, or the detector unable to look, the face is read by its box alone, the points where a face turned to the camera has them in a box drawn round it (`faces.Centred`), and its row says the match may be weaker.
- **What follows a mark**, and its undo or redo: the pictures are scored again by face at once, so a match by a face marked not a face leaves Review; the tags recognised by face confirmed or rejected on them are fitted again; the groups are made again.

**A face's cut-out is the picture's own thumbnail behind a square frame**, placed so that the box and a margin fill it (`frontend/src/facecrop.ts`). No picture of a face is made, stored or served: there is nothing more to keep in step, to delete with the file or to leave the machine. The price: a small face in a large picture is soft at 72 px, being cut from the large thumbnail and not from the file.

### 9. The gate

After the worker and the runners were built and before anything is stored: both recognisers on a scratch folder of public photos, never the owner's folders. Had neither separated people, the work would have stopped there.

**Both passed.** 240 photos of Labeled Faces in the Wild, 30 people with 8 each, through the real worker and the catalogue's entries (`internal/models/real_faces_test.go`). YuNet missed no face. For each person a rule from 5 faces, as section 7 makes one, was scored against that person's other 3 faces and against everyone else's:

| Recogniser | Size   | Cosine, same person (5th, 50th hundredth) | Different people (50th, 95th) | Best cut | The person's faces found | Others refused |
|------------|--------|-------------------------------------------|-------------------------------|----------|--------------------------|----------------|
| SFace      | 39 MB  | 0.56, 0.77                                | 0.12, 0.27                    | 0.34     | 100 %                    | 99.28 %        |
| AuraFace   | 261 MB | 0.48, 0.71                                | 0.07, 0.18                    | 0.26     | 100 %                    | 99.61 %        |

Face against face, without a rule, the cosines of one person lie at 0.44 to 0.81 for SFace and 0.32 to 0.76 for AuraFace (5th to 95th hundredth), those of two people at 0.25 and 0.16 or less (95th).

**The calibration is taken from these cosines** (section 7). Each recogniser's half is set over the highest cosine any rule had to another person's face, on the set above and on the larger one below (0.47 for SFace, 0.45 for AuraFace), and under nearly all of a person's own: 0.50 for SFace, 0.47 for AuraFace. At its half, the rule of 5 above finds 97.8 % of the person's other faces for SFace and 95.6 % for AuraFace, and refuses every one of the 6,960 faces of other people. The slope of 8 makes a face 0.11 over the half a suggestion on its own (a score of 0.71, section 7) and the same-person median, 0.77 and 0.71, a score of 0.90 and 0.87.

**The match end to end** (`internal/app/real_faces_test.go`, the same set, 10 people with 8 photos, through the app's jobs on in-memory stores): each person confirmed on 5 photos, the tag's rule fitted as section 7 says, and the other 3 photos scored. Of 30 such photos SFace named 30 at Not sure or more, 29 of them as suggestions, and AuraFace 29 and 26; of 720 pairs of a person and another person's photo neither named one.

**With more photos and more other faces** (`TestTheFaceMatchsScoresWithTheRealModels`, which holds these numbers: from 5 confirmed, 90 % of a person's own photos at Not sure or more and half of them suggested, and no pair with another person's photo named): 30 people with 20 photos each, the last 5 of each never confirmed and looked for, the other 580 faces in the library. With 5, 8 and 15 photos confirmed, and then with each person's five nearest pictures of other people rejected, which makes every rule linear:

| Recogniser | Confirmed       | The rule's score of the person's own photos (5th, 50th, 95th hundredth) | Own photos at Not sure or more | Suggested | Other people's photos: highest score | Pairs with another person's photo named |
|------------|-----------------|--------------------------------------------------------------------------|--------------------------------|-----------|--------------------------------------|------------------------------------------|
| SFace      | 5               | 0.77, 0.91, 0.95                                                         | 100 %                          | 98.6 %    | 0.45                                 | 0 of 4,205                               |
| SFace      | 8               | 0.81, 0.92, 0.95                                                         | 100 %                          | 98.7 %    | 0.41                                 | 0 of 4,350                               |
| SFace      | 15              | 0.81, 0.93, 0.96                                                         | 100 %                          | 98.7 %    | 0.40                                 | 0 of 4,350                               |
| SFace      | 15, 5 rejected  | 0.79, 0.92, 0.96                                                         | 100 %                          | 98.7 %    | 0.40                                 | 0 of 4,350                               |
| AuraFace   | 5               | 0.64, 0.89, 0.94                                                         | 98.6 %                         | 92.4 %    | 0.43                                 | 0 of 4,205                               |
| AuraFace   | 8               | 0.70, 0.90, 0.95                                                         | 99.3 %                         | 94.0 %    | 0.44                                 | 0 of 4,350                               |
| AuraFace   | 15              | 0.74, 0.91, 0.96                                                         | 100 %                          | 96.0 %    | 0.46                                 | 0 of 4,350                               |
| AuraFace   | 15, 5 rejected  | 0.74, 0.91, 0.96                                                         | 99.3 %                         | 96.0 %    | 0.35                                 | 0 of 4,350                               |

With 5 confirmed one person has no rule yet, four of the five photos having given a face, so 29 rules are scored. Of the 150 rejected pictures three had been matches for SFace (the highest at 0.65) and one for AuraFace (0.54); after the refit none scores over 0.30, and the others are as they were.

Before this calibration the rules were Platt-scaled against the library's other faces, as the picture classifier's are. On the same photos, SFace, that put the person's own photos at a score of 0.16 to 0.44 with 5 confirmed and named none of them, named half with 8, and 97 % only with 15, while with the 75 other faces of the smaller set it named 26 of 30: the score fell as the library grew.

**SFace is the default recogniser**: it does about as well as AuraFace on this set at a seventh of the download. AuraFace is offered as the larger choice. The set is an easy one, press photos of faces turned to the camera: on harder pictures a person's own faces will lie nearer the half, and more of them start as Not sure or are not named; the half is not lowered for them, since it is what keeps other people out.

## Limits

- **A face hidden, masked or turned away is not found**, and heavy make-up or a prosthetic moves a face's vector. Such pictures are left to the whole-picture rule.
- **Drawings are out.** A drawn face of a real person is not matched.
- **People who look alike overlap**, as characters do; rejections move the boundary.
- **Ten examples in one costume and one light** make a narrow rule. Examples from different shoots widen it more than more of the same.

## Alternatives considered

- **OpenCV for the detector.** It would bring the reading of YuNet's outputs ready-made, and a large native dependency with it. The models are plain ONNX files the worker already runs; the reading is a small, tested piece of Go.
- **InsightFace's models.** The most accurate, and not licensed for anything but non-commercial research.
- **A model that first says whether a person is shown.** Costs more than the detector and loses what it gets wrong; section 3.
- **Asking who each group of faces is.** The groups of [0070](0070-the-faces-view-and-groups-of-unnamed-faces.md) are shown for the owner to name or leave; nothing asks, and no group is given a name by the app.
- **Reading the boxes in the worker.** Each detector family reads differently; that is a model's particular, which belongs to its entry and to Go.
- **A setting for the whole library in place of a switch on the tag.** The owner wants it on chosen tags only.

## Consequences

- The worker gains a method, an input kind and several outputs from one run, and `detect` of a `warp` for a face drawn; the protocol's version stays.
- `vectors.db` gains a table and a view kind, and a column for a face drawn; `library.db` a column on `tags`, a table of the owner's answers for faces and one of the owner's marks on faces (`face_marks`). All through new migrations.
- The design system gains a component for a mark on a picture, FaceBox, and the viewer a layer over the picture.
- A new producer, listed wherever producers are: the merge, Review's sources and Why, the census, the public JSON's golden files.
- Two more models to download, and the detector's pass over every photo once a tag is switched on.
