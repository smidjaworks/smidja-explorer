# 0070: The Faces view, and groups of the faces no one is named for

Status: Accepted by recommendation: the owner asked for the view on 2026-12-05 ("we should also have a view where we can view all the found faces") and agreed to grouping the faces no one is named for; on 2026-12-06 that looking for faces still starts only with a person tag switched on (section 1). [Board 151](../../design/canvas/project/UiFacesView.dc.html) is built by recommendation, for the owner to look at. Built: the grouping, `internal/facegroups`, and its check on public photos (section 7); the stores, the job, the calls and the tab with its ways in (2026-12-07); hiding a group of strangers (section 4, board 151's section 13; 2026-12-07); the view laid out as Review, [board 163](../../design/canvas/project/UiFacesLikeReview.dc.html), which replaces board 151's list, set and selection (sections 2 and 4; 2026-12-07). Changes one line of [0065](0065-recognising-a-person-by-face.md) §1, which said faces are never grouped into unknown people; everything else of 0065 holds.

## Context

A person tag switched on is matched by face (0065). The faces the models find are seen one picture at a time, in the viewer's part Faces, and fifty of a tag's examples in its panel. Nothing shows all of them: which people the app has faces of, which faces wait for an answer, and whose faces are in the photos besides the people already tagged.

Naming the others one face at a time does not scale: a convention's photos hold the same thirty strangers a hundred times. Faces that look like one person can be put together and named once.

## Decision

### 1. What changes of 0065, and what holds

**The faces no one is named for are shown in groups of faces that look alike.** That takes back "faces are never grouped into unknown people" (0065 §1). What holds:

- **The app names no one.** A group says only that its faces look like one person. It has no name, no number that stands for a person and no guess at who it is, until the owner names it.
- **Nothing is looked for until a tag asks.** Faces are found only in photos, and only while a person tag has Recognise by face on (0065 §3). There is no switch to look in the whole library (the owner, 2026-12-06): the gate is one function, `facesLookedFor` in `internal/app/facecensus.go`, which the scheduler asks, and the empty Faces view says how to start. The view shows what was found; it starts no looking of its own.
- **Nothing leaves the computer.** The faces, their vectors, the groups and the owner's answers about the groups are not in the export, the metadata files, the MCP tools or `smidja` (section 6).

### 2. The Faces view, named People

The view is named **People** wherever it is reached (the owner, 2026-12-11, boards 13, 151, 163 and 212 to 214): the sidebar's row, the tab, the Tools menu, its heading, its group of the key help and the viewer's back button; in Czech Lidé, never Osoby, the tag kind. "Faces" stays the word for the faces drawn on a picture, the viewer's part Faces. A tool tab, People, one at most, as Duplicates and Sequences are, laid out as Review (board 163): the list on the left, the faces of what is chosen in the middle, the photo of the face under the cursor on the right. It lists every face the detector in its role found, in sets:

| Set                     | Its faces                                                                                                                                             |
|-------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------|
| A person's confirmed    | The faces of a person tag with the switch on: those the owner said are the person, and the examples taken from its confirmed pictures (0065 §7); of a person tag with the switch off, the faces the owner said are the person |
| A person's suggested    | The faces the match suggests for the person, from the merge's Not sure floor, the surest first                                                        |
| A group                 | Faces no one is named for that look like one person (section 3), the largest group first                                                              |
| In no group             | Faces read, no one named for them, in no group                                                                                                        |
| Not read                | Faces found that got no vector: too small or unclear (0065 §3), not read yet, or of a picture the recogniser failed on for good, with the reason     |
| Marked not a face       | Faces found that the owner marked not a face (0065 §8, board 212): in no other set, never grouped or matched, each with It is a face in its menu      |

A face is in one set. A person is shown as one page in two parts, Suggested above and Confirmed below, each with its own count, ticks, answers and Show more, each read a page of 200 at a time: the confirmed faces show however many wait. The list shows one kind at a time, chosen in the bar with its count: Named, a Table of the person with a 16 px face, Wait and Faces, sorted by Wait, most first; a person whose tag has Recognise by face off and whom the owner said a face is (board 214) is listed too, Off in mute in Wait and last by Wait, and chosen says why no suggestion comes in a warn Banner with Turn it on, the tag's switch in one step of undo whose toast says it is on and that suggestions come as the faces are matched, its faces staying theirs; until the person's fit ran (their tag due for the classifier, `FacesService.Matching`), Suggested says Matching <name>'s faces; To name, the groups, with the find's filter Groups: Shown or Hidden; The others, In no group, Not read by its reason and Marked not a face. A find keeps the people whose name or alias matches.

The view's bar says how many faces were found in how many of the photos; while the detector or the recogniser has pictures left, how many (`CountDescribeLeft`, 0065 §7). **The list holds still**, as Review's does: it is read again only on an answer the page does not show itself, a kind, a person chosen or the find. When the groups are made again, the count of faces in the sets (`Found`) is compared with the list's once it held still for 5 seconds, and a Banner says how many came, with Show them. faces.changed also says whether faces now wait under a person that did not when the sets were last made (a person's fit that landed after the answer); then the Banner says new suggestions came, even when the count held.

**The ticks are Review's** (board 109), in place of a selection: Space ticks the face under the cursor, Shift with a click or the arrows a run, Ctrl+A all of a part. A person's suggested faces at the merge's Suggest score or more start ticked, those between Not sure and Suggest do not; the confirmed faces and The others start with nothing ticked; a group starts with every face ticked, so Name N ticked… names the group in one press. The face's tile shows nothing of whether a confirmed face was said by the owner or taken from a confirmed photo; the face's pane and its tooltip say which. The faces stay 96 px: the tab has no tile-size keys.

**The keys**: A yes and R no on the part under the cursor (Confirm and Reject on suggested faces, Not <name> on confirmed ones, Not the same person in a group), Space ticks, T names the faces ticked, X marks the faces ticked, or the face under the cursor, not a face (section 4), Ctrl+K the find, J and K the next or previous person or group, the arrows move through the faces of both parts, Enter opens the photo.

**The face's pane** shows the photo of the face under the cursor with the boxes of its faces, that face's strong; who the face is (suggested with its score, confirmed by the owner, or taken from a confirmed photo) and why (how many of the person's confirmed faces it is like at the recogniser's cut); the other faces of the photo, a suggested one with Yes and Not <name> side by side (board 213), and under Marked not a face the photo's boxes marked, each with It is a face (board 212); Open in the viewer and Find pictures with this face.

A face is shown cut out of its picture's own thumbnail (0065 §8); no picture of a face is made or stored for the view. Opening a face opens its picture in the viewer with the boxes shown and that face's drawn strong; Escape and the back button return to the view with the face selected, as from every screen that opens the viewer.

**The states**: no tag has the switch on and nothing was found: the view says how to start. A face model is missing: it says so, with the way to Settings › Models. Looking and nothing found yet: it says how far the looking is. With the last switch off and faces found before, the view shows them and says nothing new is looked for (section 5).

**The ways in**: People in the Tools menu after Look-alikes; People in the sidebar's section In the pictures (board 153), its attention badge how many groups wait for a name, shown once faces are in use (a person tag with Recognise by face on, or a face found); Show all faces under Faces used in a person tag's panel, on that person; All faces in the menu of a face in the viewer, on the set the face is in. Over the view the look-only viewer draws the boxes and has the part Faces, so a face is answered there too: a suggested face's row has Yes and Not <name>, and the keys Y and R answer the face opened (the one the pointer or the focus is on, else the one the view opened the viewer on); the viewer walks the faces of the set in its order, so after the answer it goes on to the person's next suggested face, on the same photo or the next, and Tab goes to the next face without answering (board 213). Its back button reads People.

**The calls** (`FacesService`): `Overview`, the heading and the list, the groups hidden with it; `Faces`, a page of a set's faces; `Name`, Name N ticked… on a group and This is someone else… on faces, a new name made a person tag in the same step; `Answer`, a yes or a no for one person on many faces, and `TakeBack`, the owner's answers on many faces taken back, each one call and one step of undo; `Found`, the count of faces in the sets, for the Banner; `Apart`, Not the same person; `Hide` and `Show`, Hide these faces and Show again (section 4); `SetOf`, the set a face is in; `NotFace`, Not a face on many faces (section 4). The answers for single faces are those of 0065 §8 (`SetFace`, `ClearFace`).

### 3. A group

**A group is three faces or more, of the recogniser in its role, that no one is named for and that look like one person.**

**Which faces are grouped**: those with a vector that are none of these: a face the owner said is a person (a Yes in `tag_faces`), an example the match took from a confirmed picture (0065 §7), or a face the match suggests for a person and the owner has not answered. A face is so either with a person, waiting under a person, or free to be grouped, never two of these. A face the owner said is not a person stays free.

**The method** (`internal/facegroups`, pure):

1. **Neighbours.** For each such face its 10 nearest among the others by cosine, exactly: a scan of all of them. Faces are tens of thousands at most, not the library's 150,000 pictures, so no cells are needed ([0047](0047-phase-4-fast-models.md) §7 has them for the look-alike groups).
2. **Pairs.** Two faces are a pair when each is among the other's 10 nearest and their cosine is at least the recogniser's **cut**.
3. **Sets.** The pairs are taken the most alike first. A pair joins the sets its two faces are in, unless the owner said a face of one is not the same person as a face of the other (section 4), or the faces of one set are on the whole less like the faces of the other than the cut: the mean cosine of every face of one to every face of the other, which for vectors of unit length is the product of the two sets' sums over the product of their sizes, so it costs one product. The second test keeps a row of faces, each a little like the next, from becoming one group, and parts two people who look alike: two sisters' faces pair here and there at the cut, and are not alike on the whole.
4. **Groups.** A set of 3 faces or more is a group. Its representative is the face nearest its middle; the group is known by that face. Groups are listed largest first.

**The cut is the recogniser's own**, in its catalogue entry beside the match's calibration (`faces.group.cut`; 0065 §2): 0.50 for SFace, 0.55 for AuraFace, chosen in section 7. An entry without one has its faces shown and not grouped; a recogniser installed before the catalogue had it takes the built-in entry's. There is no Tighter or Looser: a looser cut mixes people, and a wrong face is taken out by an answer.

**It is chosen for purity first.** A group that mixes two people is worse than a person in two groups: Name… on a mixed group names the wrong faces, while two groups of one person are joined by giving both the same name. So the cut lies over the highest value at which two people shared a group in section 7, and a part of a person's faces stays out of the groups, in In no group, until more faces like them are read.

**What a group promises:**

- No face is in two groups, and none is in a group and with a person.
- No group holds two faces the owner said are not the same person.
- The same faces, vectors and answers give the same groups, in whatever order the faces were read; a face added or taken away leaves the groups those of a build from nothing.
- It does not promise one person: it is a suggestion to look at, as every suggestion of the app is.

### 4. The owner's answers

| Answer                                          | Does                                                                                                                                                                                                 | Kept                                             |
|-------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------|
| Name N ticked… on a group (every face ticked first) | For each face ticked: a Yes for the person on each face, the tag confirmed on each picture, each face an example. A new name makes a person tag with the switch on; a person with the switch off gets it on, as This is… does (0065 §8) | `tag_faces`, the files' tags; one step of undo   |
| This is someone else…, on confirmed faces ticked | The same, for those faces                                                                                                                                                                            | The same; one step                               |
| Confirm and Reject, on suggested faces ticked   | As in the viewer and Review (0065 §7, §8), for every face ticked in one call; a yes confirms the tag on each picture                                                                                  | `tag_faces`, the files' tags; one step           |
| Not <name>, on confirmed faces ticked           | A No for the person on each face: it leaves the person and is not offered as them again                                                                                                                | `tag_faces`; one step                            |
| Take back your answer, on confirmed faces ticked | The owner's answers on those faces are taken back; a face taken from a confirmed photo has none to take                                                                                               | `tag_faces`; one step                            |
| Not the same person, on faces of a group ticked | Each is remembered as not the same person as the group's representative                                                                                                                              | `face_apart`; one step                           |
| Not the same person, on two groups              | Their representatives are remembered as not the same person                                                                                                                                          | `face_apart`; one step                           |
| Not a face, with X on the faces ticked or the face under the cursor, a part's More (Not a face: N ticked) or a face's own menu (board 212) | Each face is marked not a face, as in the viewer (0065 §8): no longer shown, grouped or matched; a face the owner drew is left as it is. A confirmed face's Yes is taken back in the same step | `face_marks`, `tag_faces`; one step |
| It is a face, in a face's menu in Marked not a face | The mark is taken back: the face is as it was (`TagService.IsFace`)                                                                                                                            | `face_marks`; one step                           |
| Hide these faces, on a group (board 151, D8)    | The group leaves the list and the count of faces to name (People's badge); Show again, under the filter Hidden, brings it back                                                                                       | `face_hidden`; one step                          |

**Not the same person is one kind of answer: two faces that are apart.** It is kept in `library.db`, in a table `face_apart` beside `tag_faces`: the two pictures and the two faces' boxes, as fractions of the picture, the pair stored one way round. By the box, not the face's number, so it holds when the detector changes: an answer is for the found face that overlaps its box by half or more (0065 §7). It goes with either picture's row, is part of undo, and is never read by anything but the grouping.

**What it does to the groups** follows from step 3: the two faces are never in one set. A face taken out of a group leaves it; faces more like it than like the rest go with it, and can make a group of their own, which is what is wanted when three faces of someone else sat in a group. Two groups said apart stay two however many faces are read between them, each new face going to the side it is more like. The answers are heeded every time the groups are made, so they outlive every regrouping.

**Hiding a group of strangers is an answer about the grouping only** (decided 2026-12-07, board 151's D8). Hide these faces is on a group's menu, never on a named person's. It is kept in `library.db`, in a table `face_hidden` beside `face_apart`: each face of the group by its picture and box, as `face_apart` keeps them, with undo. When the groups are made again, a group with half or more of its faces hidden is hidden, and the new faces that fall into it are hidden with it; they are not written, so a hidden group that more than doubles with new faces is shown again. The grouping itself does not read the answer: the groups are made as before and only parted into those shown and those hidden (`internal/app/faceshidden.go`). A hidden group leaves the list and the count of faces to name (People's badge in the sidebar); the filter Hidden lists the hidden groups, each with Show again, which takes the answer back for all its faces. Hiding never deletes a face, never takes it out of its picture's faces in the viewer, and is never read by the recogniser or a person's rule: no person gains or loses an example by it. A hidden face named later leaves the hidden group: Name N ticked…, This is someone else… and Confirm take its answer back in their own step.

**A face answered Not for a person is not offered that person again**: its No in `tag_faces` makes it a negative of the tag's rule and keeps the tag's suggestion off that face (0065 §7, §8); in the view it is never under that person's Suggested, whatever its score.

Named faces leave the grouping at once (section 5), so a group named is gone from the list, and the person's rule, fitted again by the answers' tickets (0065 §7), looks for more of them.

### 5. When the groups are made, and where they are kept

**Derived data, in `vectors.db`, as the look-alike groups are** (0047 §7): each free face's neighbour list and the groups with their members, under the recogniser's id. They are made again from the vectors and the answers; deleting them loses nothing.

**A background job makes them** (`facegroups`, in the plan of the jobs after the look-alike groups, with no line of the Queue of its own), held and paused as heavy work is. It takes the vector store and, of the library, the two reads of its own: the answers that two faces are apart (`face_apart`), and the faces hidden (`face_hidden`), by which the groups made are parted into those shown and those hidden. What each face is, a person's, waiting under a person, free to be grouped or not read, comes with the census the core reads for it and for the view (`internal/app/facecensus.go`): the faces found, their vectors, the answers for faces (`tag_faces`), the examples each tag's pick takes (0065 §7) and the faces the match suggests at the merge's Not sure floor.

- **At its first run for a recogniser** it reads the recogniser's face vectors and builds every list (a scan per face: for 50,000 faces of 128 numbers about a minute of processor time, estimated; held and paused as heavy work is, [0021](0021-activity-aware-background-work.md)).
- **After that it is incremental**, from the lists it holds in memory (`facegroups.State`): a minute after the recogniser last wrote, each new face gets its list by one scan and takes its place in the lists of the faces it is nearer to; a face named, suggested or gone leaves, and the lists that named it are made again. The lists are exact after every step, so the groups do not depend on the order of the work. At the app's start the stored lists are brought up to date against the vectors the same way.
- **The groups** are then made from the lists, a few milliseconds for tens of thousands of faces, and replaced in the store in one write.
- **A Yes or a No for faces makes nothing again before it returns** (Confirm and Reject of the ticked, Not <name>, and Yes or Not <name> on one face in the viewer): the answer is put into the census the view reads (`FaceGroups.Said`, `internal/app/facesaid.go`), a copy of it with the faces moved, so the faces answered leave Suggested at once and every other suggestion, the person's and everyone else's, stays where it was. The faces are named by the census the view reads, so no census is read for the answer either. An answer given while the job is reading is put into the job's new census too, when it replaces the old.
- **A name for faces makes nothing again before it returns either** (Name N ticked…, This is someone else…): it is put into the census the same way, each face the person's and another person's Yes for it taken back, the person among those recognised by face, and the faces named taken out of the groups shown and hidden; a group left with fewer than three faces is no longer one, and its other faces are in no group until the job runs. The job makes the groups again in the background, two seconds after the person's fit.
- **The page shows an answer before Go returns** (Confirm, Reject, Not <name>, a name, and Yes or Not <name> in the face's pane): the faces move where the answer puts them and the counts follow; when the call fails what was shown comes back, with the error. After it the page reads only the rows of the people the answer touched (`FacesService.People`), not the whole list.
- **The answers that change the groups themselves regroup at once**, from the lists in memory, without waiting on the job's minute: Not the same person, Take back your answer, a tag's switch, Not a face, hiding a group, and the undo of any answer.
- **The new fit's suggestions are swapped in whole.** The person's fit runs after the answer, in the classifier's pass (0065 §7). Until it ran, the view shows the suggestions of the fit before, less the faces answered: a person's suggestions are never taken away because its fit is being made again. When a pass fitted tags by face and cleared their tickets, the match says so (`FaceMatch.Fitted`) and the job runs two seconds later (`FaceGroups.Soon`; fits one after another are taken in one go), reads the census of the new fit and replaces what the view reads in one step; `faces.changed` then says whether faces wait that did not. The job reads which tags are due before it reads the census, so a tag not due then has its fit's evidence whole.
- **Go says whose suggestions are being made again** (`FacesService.Matching`): the persons recognised by face whose fit is due, and those an answer or a switch marked whose new suggestions the job has not read yet (`FaceGroups.Awaited`). The People page says **Updating the suggestions…** over its list, marks the person's Waiting, and says so under Suggested, or **Matching {name}'s faces** while Suggested is empty ([board 214](../../design/canvas/project/UiPeopleByFaceOff.dc.html), sections 2 and 6). The fit shows on the Queue's line of the classifier (`classify`); the job of the groups has no line of its own.

**When the recogniser changes**, the groups are the new recogniser's: its vectors are made first (it is Pending until then, 0065 §2), then its lists and groups; the old one's go with its vectors in the clean-up of `vectors.db`. **When the detector changes**, the faces are found and numbered again and their vectors read again (0065 §5), and the lists follow. The owner's answers are by box and survive both.

**When the last tag is switched off**, nothing is removed and nothing more is made, as 0065 §5 has it for the faces and vectors: the view shows what was found and says no face is looked for. Removing a face model on Settings › Models removes what it made, the lists and groups with it. The owner's answers stay in `library.db`; they are the owner's work.

### 6. Privacy

- **On this computer only.** No face, vector, neighbour list, group, `face_apart` or `face_hidden` answer is in the export ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4), the metadata files ([0061](0061-sequences-and-metadata-files.md) §5), the MCP tools ([0028](0028-command-line-and-mcp-server.md)) or `smidja`; `internal/capabilities` gains no operation. The person tags and the files they are on are exported as tags are, with the switch (0065 §6), and the owner's Yes and No for a face and the faces marked not a face or drawn, each by its box (0065 §1, [0046](0046-phase-3b-views-undo-export-and-update-path.md) §4); no more.
- **The app never says who someone is.** No name is offered for a group. A group whose faces are like a person the owner named shows under that person as suggested faces, by the match the owner switched on, each to be answered.
- **Only what the owner asked to be looked at.** Photos only, only while a tag has the switch on; a drawing is never looked at (0065 §3).
- **No picture of a face is kept**: the view draws from the pictures' thumbnails (0065 §8).
- **It can all be removed**: removing the face models removes every face, vector and group.

### 7. The check on real faces

Not a timing run: how pure the groups are, on public photos, never the owner's (`internal/models/real_facegroups_test.go`, with `REFLIB_TEST_FACES` and `REFLIB_TEST_RUNTIME` as the gate of 0065 §9). Labeled Faces in the Wild: 2,841 photos of 458 people: the 158 people with ten photos or more, twenty of each at most (2,541 photos), and 300 people with one photo each, who belong in no group. YuNet found a face that counts in every photo. Every photo through the real worker, YuNet and each recogniser, the face nearest the photo's middle taken, and all faces grouped with no one named and no answer given.

| Recogniser | Cut      | Groups | Groups that mix people | Purity  | Faces of the 158 left out | People in several groups | With 4 photos a person: mixed groups, purity, left out |
|------------|----------|--------|------------------------|---------|---------------------------|--------------------------|--------------------------------------------------------|
| SFace      | 0.35     | 160    | 3                      | 99.88 % | 3.2 %                     | 2                        | 25 of 156, 95.11 %, 0.0 %                              |
| SFace      | 0.40     | 161    | 2                      | 99.92 % | 3.2 %                     | 3                        | 3 of 156, 99.05 %, 0.6 %                               |
| SFace      | 0.45     | 161    | 2                      | 99.92 % | 3.4 %                     | 3                        | 1 of 157, 99.84 %, 0.6 %                               |
| SFace      | **0.50** | 161    | 2                      | 99.92 % | 4.1 %                     | 3                        | 1 of 157, 99.84 %, 1.3 %                               |
| SFace      | 0.55     | 165    | 2                      | 99.92 % | 5.0 %                     | 7                        | 1 of 153, 99.83 %, 5.4 %                               |
| SFace      | 0.60     | 176    | 2                      | 99.91 % | 8.1 %                     | 17                       | 1 of 141, 99.81 %, 15.2 %                              |
| AuraFace   | 0.40     | 161    | 2                      | 99.92 % | 4.3 %                     | 3                        | 4 of 150, 98.66 %, 6.0 %                               |
| AuraFace   | 0.45     | 163    | 2                      | 99.92 % | 6.0 %                     | 5                        | 3 of 144, 98.94 %, 10.6 %                              |
| AuraFace   | 0.50     | 172    | 2                      | 99.91 % | 9.6 %                     | 13                       | 1 of 138, 99.81 %, 16.5 %                              |
| AuraFace   | **0.55** | 183    | 2                      | 99.91 % | 16.4 %                    | 23                       | 1 of 126, 99.78 %, 28.0 %                              |
| AuraFace   | 0.60     | 206    | 2                      | 99.89 % | 26.6 %                    | 42                       | 1 of 100, 99.71 %, 45.1 %                              |
| AuraFace   | 0.65     | 212    | 2                      | 99.86 % | 42.7 %                    | 52                       | 0 of 67, 100 %, 63.8 %                                 |

Purity is the share of the grouped faces that lie in a group of their own person, the person most of the group's faces are. Left out is the share of the 2,541 faces of the 158 people that are in no group. The last column is the same photos cut to the first 4 of each person (932 faces): people the library has little of, where a face's ten nearest are mostly other people and the cut alone keeps them apart.

**What it shows:**

- **None of the 300 people with one photo got into a group** at either entry's cut, and no group mixed two people but for two photos. Those two are in every row down to the highest cuts: one photo each of two people of the set, filed under one name and put by both recognisers with the other's faces, at a cosine of about 0.75 to that group's representative, where one person's faces lie (0065 §9). They read as the set's own wrong labels or as a photo whose middle face is the other person; they are counted as wrong all the same, so the purity of 99.92 % is 2 faces of 2,438.
- **With many photos of a person the cut hardly matters**: a face's ten nearest are that person's, and the pairs are far over any cut. **With few it decides**: under 0.45 for SFace and under 0.50 for AuraFace two people share a group.
- **The cuts**: 0.50 for SFace and 0.55 for AuraFace, each 0.05 over the highest cut at which a group mixed people. For that SFace leaves 4 % of a person's faces out, and 1 % with 4 photos a person; AuraFace 16 % and 28 %, and has 23 people in several groups against 3. SFace, the default recogniser, groups better on this set; AuraFace's pairs of one person lie lower (0065 §9), so the same care costs it more.

**The set is an easy one**: press photos, faces turned to the camera, one main face a photo, and a person's photos years apart. The owner's photos of one event will be easier in one way (the same day, the same look) and harder in others (profiles, make-up, wigs and masks of cosplay, small faces in a crowd). The cut is not lowered for them: on harder faces more stay out of the groups, which is the safe side.

The test holds each entry's cut to a floor: a purity of 99.8 % and at most 1.5 groups in a hundred that mix people on all the photos, at least 80 % of the 158 people's faces in a group, and a purity of 99.5 % with 4 photos a person.

## Limits

- **A person can be in several groups**: faces far apart in age, angle or make-up do not pair. Naming each the same joins them.
- **People who look alike can share a group**, as twins do; Not the same person parts them, and the answer is kept.
- **Faces of strangers make groups too.** The groups are largest first, so those seen once or twice stay out of the way or make none; a group of strangers can be hidden (section 4), and shown again.
- **Exact neighbours cost a scan per face.** At 200,000 faces a first build is tens of minutes; the look-alike groups' cells would go under it then.
- **Nothing is grouped before a tag is switched on**, since nothing is found before (section 1).

## Alternatives considered

- **The look-alike groups' way: connected sets, split by raising the cut inside them** (0047 §7). It heeds an answer by dropping a file from its set; for two groups said apart it has no answer, and a split takes faces out that were right. Joining pairs the most alike first, with the answers as a bar and the likeness of the two sets on the whole as a second test, gives each answer an exact meaning and needs no splitting.
- **The sets' middles compared in place of all their faces** (the cosine of the two means). Tried first: the mean of a few faces is more like another person's mean than the faces are like each other, and on the photos of section 7 it put two sisters in one group at AuraFace's cut. The neighbour lists, their top ten and the parallel scan are shared with it (`internal/vectors`).
- **Keeping to 0065's "no grouping".** The view would list thousands of single faces to name one at a time.
- **Offering a name for a group** from the person it is most like. That is the app saying who someone is; the match already does it face by face, where the owner switched it on.
- **Tighter and Looser on the screen**, as the look-alike groups have. A looser cut is a mixed group named wrongly; the number is a model's particular and belongs to its entry.
- **Clustering by a library** (DBSCAN, Chinese whispers). Not deterministic, or a dependency for what is two hundred lines of Go.
- **Groups kept in memory only.** Every start would scan all faces again.
- **Pictures of the faces stored for the view.** More to keep in step and to delete; 0065 §8.

## Consequences

- A new pure package, `internal/facegroups`, and the shared scan `vectors.Each`, which the look-alike build uses too.
- The catalogue's version rises: each recogniser's entry gains `faces.group`.
- `library.db` gains the tables `face_apart` and `face_hidden`; `vectors.db` the faces' neighbour lists and groups. Both through new migrations, with their in-memory versions and shared tests.
- One more background job and a tool tab; the Tools menu and the sidebar's To sort out gain a row each.
- The design system's FaceCutout gains `selected`, for a grid of faces, and `suggested`, `badge` and a tick over the face (board 163).
- 0065 §1 and its alternative on grouping are edited; board 146's D8 and board 147's Q1 follow when board 151 is agreed. Board 163 replaces board 151's sections 2, 4 and 10.
