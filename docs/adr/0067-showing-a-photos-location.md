# 0067: Showing a photo's location

Status: Accepted (by recommendation: the owner asked for it on 2026-12-05 and to go with the recommendations). Built on branch `feat/photo-location`, [board 149](../../design/canvas/project/UiPhotoLocation.dc.html). "Open in maps" (section 6) waits for the owner.

## Context

The owner, 2026-12-05: "some raw photos tend to have also location in the metadata, if an image is marked as photo we should show the location".

The place was already read, and hard to see:

- The worker's probe hands over every EXIF field of a picture, the GPS IFD's with the rest, and the XMP packet and the IPTC block whole ([protocol](../design/protocol.md), `thumbnail`). A raw file's own GPS IFD is read by the stand-in adapter ([0056](0056-stand-in-images-for-more-formats.md)). All of it is kept as the file's `embedded_metadata` evidence.
- `internal/metadata` made one field of it, Location, the last row of Camera (EXIF) inside the panel's Metadata part, which is folded at first: two signed numbers. The altitude, XMP's position and the names a photo program writes (city, country) were shown only among Other fields under their raw names.

A location is also the most private thing a picture carries: where the owner lives, works and travels.

## Decision

### 1. A part Location, on a photo whose metadata gives a place

The viewer's panel has a part **Location**, a Disclosure like every part ([board 88](../../design/canvas/project/UiViewerPanelParts.dc.html)), after Metadata, open at first, in Settings › Viewer with the others ([board 102](../../design/canvas/project/UiViewerPanelSettings.dc.html): ordered, hidden, its fold kept; `Panel.Location`). It is drawn when both hold:

- **The picture is a photo**, by the one test the app has for it, the photo tagger's condition ([0047](0047-phase-4-fast-models.md) §3, `RoutingStore.FilesMatching`), which the face detector uses too ([0065](0065-recognising-a-person-by-face.md) §3): photo confirmed on the file, or its folder's rule says always, or its medium's score for photo is 0.5 or more; photo rejected, or a folder's never, is not one. Go answers it (`Core.isPhoto`, `Metadata.Photo`), asked only for a file with a place; the UI asks again when tags change, so confirming photo brings the part at once.
- **Its metadata gives a place**: a position or a name.

A picture that is no photo has no such part. What its file carries stays where it was: the position in Metadata › Camera, the names among the other fields. Nothing a file carries is hidden; the part only brings a photo's place forward. The look-only viewer ([board 57](../../design/canvas/project/UiViewerLook.dc.html)) draws it too, as it draws Metadata.

### 2. What it shows

Only the rows the file gives, in one PropertyList:

| Row               | From                                                                         | Written                                                    |
|-------------------|------------------------------------------------------------------------------|------------------------------------------------------------|
| Place             | XMP `Iptc4xmpCore:Location`, else IPTC 2:92 Sub-location                     | as the file has it                                         |
| City              | XMP `photoshop:City`, else IPTC 2:90                                         | as the file has it                                         |
| State or province | XMP `photoshop:State`, else IPTC 2:95                                        | as the file has it                                         |
| Country           | XMP `photoshop:Country`, else IPTC 2:101                                     | as the file has it                                         |
| Coordinates       | EXIF `GPSLatitude`, `GPSLongitude` and their references; else XMP `exif:GPS…` | degrees to four places with their side: 48.8583° N, 2.2945° E |
| Altitude          | `GPSAltitude` and `GPSAltitudeRef` of the same source as the position        | whole metres: 35 m, 430 m below sea level                  |

Folded, the part says the nearest name and the country ("Paris, France"), or the coordinates. Its one control, **Copy coordinates**, puts plain degrees on the clipboard (`48.85831, 2.29450`), the form maps and other programs take, the same in every language; it is there only with a position.

A position is written one way everywhere: Metadata › Camera's Location, two signed numbers before, is written with its sides too.

### 3. Read in Go, from what is stored

`metadata.Read` gives a `Place` beside the parts (`internal/metadata/place.go`); the fields it is read from stay in the parts and among the other fields. Degrees, minutes and seconds as rationals with their references become signed degrees; XMP's `48,51.4983N` and `48,51,29.9N` are read, and a lone signed number. **No position** is: a latitude past 90 or a longitude past 180, a part that is negative, not a number, or over zero; one of the two missing; and 0, 0, which a camera without a fix writes. An altitude is read between 5,000 m below and 30,000 m above; reference 1 (libexif's "Sea level reference") is below sea level; an altitude without a position is not shown. Held by table tests and a fuzz test (`FuzzPlace`).

**No change to the protocol or the schema**: the probe already hands over and stores all of it. **Files probed before need no new probe**, with one exception: a raw file's `GPSAltitudeRef` was not read by the stand-in adapter, so a raw taken below sea level would show its depth as a height. The raw adapter reads it now, in libexif's two words so the field reads as a JPEG's, and its version is 4: raw files are read again once by the sweep of 0056.

### 4. Nothing is looked up, nothing is sent

The part reads the library. There is no map and no tiles, no name is found for a position, and no request of any kind is made: a place name appears only when the file itself carries it.

### 5. What programs outside the window get

Nothing more than before this change:

- **MCP `get_file` and `rl info`** with the part `metadata` ([0028](0028-command-line-and-mcp-server.md), [0062](0062-the-public-json-shape.md)) give the viewer panel's parts as before: Camera's `location` with `lat` and `lon` was in them and still is, for a file in the assistant's scope, while MCP is on, recorded in the sent list. They give neither the other fields nor the new `Place` or `Photo`: the altitude and the names do not reach them. `internal/shape` is unchanged, its version 1.
- **The export and the metadata files beside the pictures** ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4, [0061](0061-sequences-and-metadata-files.md) §5) carry no embedded metadata, before or after.
- **The describing models** ([0016](0016-privacy-local-and-remote-producers.md)) get the picture, not its metadata.

Whether an assistant should be told a picture's position at all is the owner's to say (open, below); this change leaves it as it was.

### 6. Not built

- **Open in maps**: a button that opens the system's browser at a map of the position. It sends the position to a website when pressed, so it is a choice for the owner, not a default. If wanted: OpenStreetMap, said beside the button, recorded in the sent list.
- Search and filter by place, a map of the library, grouping by place.

## Consequences

- A photo's place is on the panel without unfolding Metadata and Other fields; drawings and screenshots, where a position is noise, get nothing new.
- One more part in Settings › Viewer, shown only on some files, as Sequence is.
- Raw files are probed again once (their thumbnails made again), for the altitude's reference.
- A picture nobody has scored or confirmed as a photo, in a library without the embedder, shows its position only in Metadata as before, until photo is confirmed on it or its folder is set to always.

## Alternatives rejected

- **For every image with a position.** Simpler, and what the Metadata part already does. The owner asked for photos; on a drawing exported from a phone's editor the position is the artist's desk, not the picture's subject.
- **A highlighted row inside the Metadata part.** That part is folded at first; the place would stay out of sight.
- **Finding the place's name from the position** (reverse geocoding): a network request with the owner's positions, or a place database of hundreds of megabytes to ship. Neither for one row.
- **Reading the raw's altitude reference on demand** in place of a new probe: the panel, the search and the merge read the stored evidence (0056); a second source would be the one field read another way.
