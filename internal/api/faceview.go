package api

// The Faces view (ADR 0070 §2, board 151): every face found, by person,
// the faces that wait for an answer, the groups of the faces no one is
// named for, and the others.

// EvFacesChanged says the faces' groups or sets were made again: by the
// background job, or after an answer or an undo. The view reads again.
// Its payload is a FacesChange.
const EvFacesChanged = "faces.changed"

// FacesChange is the payload of faces.changed: its revision, and whether
// faces now wait for an answer under a person that did not when the sets
// were last made (a refit's new suggestions), so the view offers them
// even when the count of faces held (board 163, section 8).
type FacesChange struct {
	Rev
	Suggested bool `json:"suggested"`
}

// The states of the view (FacesOverview.State).
const (
	// FacesViewOff: no tag has Recognise by face on and nothing was found;
	// the view says how to start.
	FacesViewOff = "off"
	// FacesViewNoModel: a face model is missing.
	FacesViewNoModel = "no_model"
	// FacesViewLooking: a tag asks and nothing is found yet.
	FacesViewLooking = "looking"
	// FacesViewReady: faces were found; a tag asks.
	FacesViewReady = "ready"
	// FacesViewStopped: faces were found before, and no tag asks now:
	// nothing new is looked for.
	FacesViewStopped = "stopped"
)

// The kinds of a set of faces (FaceSet.Kind).
const (
	FaceSetPerson  = "person"  // a person's confirmed faces: said by the owner or taken from a confirmed photo; Tag names the person
	FaceSetWaiting = "waiting" // faces the match suggests, the surest first; Tag the person, 0 for every person's
	FaceSetGroup   = "group"   // a group; Group is its representative
	FaceSetHidden  = "hidden"  // a group the owner hid; Group is its representative
	FaceSetLoose   = "loose"   // read, no one named for them, in no group
	FaceSetSmall   = "small"   // found, too small or unclear to be read
	FaceSetUnread  = "unread"  // not read yet
	FaceSetFailed  = "failed"  // of a picture the recogniser failed on for good
	FaceSetNotFace = "notface" // found, and marked not a face by the owner (board 212): never grouped or matched
)

// The reasons of the Faces view's calls.
const (
	ReasonFaceGone = "face_gone" // a face named is no longer among those found
)

// FaceRef names a found face: its picture and its number in it.
type FaceRef struct {
	File int64 `json:"file"`
	Face int   `json:"face"`
}

// FaceSet names one set of faces of the view.
type FaceSet struct {
	Kind  string  `json:"kind"`
	Tag   int64   `json:"tag"`
	Group FaceRef `json:"group"`
}

// ShownFace is one face as the view shows it: its picture's row, its
// number and box, the size of the picture the detector read, and what it
// is: the person it is with or waits under (Tag, 0 for none), the
// match's score of a face that waits, whether the owner said it is the
// person (Said), and, for a face not read, why (the recogniser's error).
// Of a face that waits, Sure says its score reaches the merge's Suggest
// (it starts ticked, as Review's suggestions; between Not sure and
// Suggest it does not), and Like how many of the person's confirmed faces
// it is as alike as two faces of one group (board 163, the face's pane).
// Drawn says the owner drew the face: it has Remove this box in the
// viewer, never Not a face (board 212).
type ShownFace struct {
	File   FileRow `json:"file"`
	Number int     `json:"number"`
	Box    FaceBox `json:"box"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Tag    int64   `json:"tag"`
	Score  float64 `json:"score"`
	Said   bool    `json:"said"`
	Sure   bool    `json:"sure"`
	Like   int     `json:"like"`
	Reason string  `json:"reason"`
	Drawn  bool    `json:"drawn"`
}

// FacePerson is a person tag in the view's list: one with Recognise by
// face on, or one with it off that the owner said is a face (ByFace false:
// no suggestions come for it, board 214); its confirmed faces and the
// photos they are in, how many more wait, and one of its faces to show.
type FacePerson struct {
	Tag     int64      `json:"tag"`
	Name    string     `json:"name"`
	ByFace  bool       `json:"byFace"`
	Faces   int        `json:"faces"`
	Photos  int        `json:"photos"`
	Waiting int        `json:"waiting"`
	Face    *ShownFace `json:"face"`
}

// FaceGroupRow is a group in the view's list: its representative, how
// many faces and pictures it has, and the representative to show; of a
// group hidden, Since is how many of its faces came after it was hidden.
type FaceGroupRow struct {
	Group  FaceRef   `json:"group"`
	Faces  int       `json:"faces"`
	Photos int       `json:"photos"`
	Face   ShownFace `json:"face"`
	Since  int       `json:"since"`
}

// FacesOverview is the view's heading and its list. Faces and Photos
// count every face found and the photos they are in; Looked the photos
// the detector looked at; Due and ToRead the photos the detector and the
// recogniser have still to look at and read while a tag asks. People are
// the persons by name, Groups the groups largest first, Hidden the groups
// the owner hid, largest first; Waiting, Loose, Small, Unread, Failed and
// NotFaces count the faces of those sets. Asked says a person tag has Recognise by
// face on, whatever the state: with a face found, the faces are in use and
// the sidebar shows People (board 153).
type FacesOverview struct {
	State    string         `json:"state"`
	Asked    bool           `json:"asked"`
	Faces    int            `json:"faces"`
	Photos   int            `json:"photos"`
	Looked   int            `json:"looked"`
	Due      int            `json:"due"`
	ToRead   int            `json:"toRead"`
	People   []FacePerson   `json:"people"`
	Groups   []FaceGroupRow `json:"groups"`
	Hidden   []FaceGroupRow `json:"hidden"`
	Waiting  int            `json:"waiting"`
	Loose    int            `json:"loose"`
	Small    int            `json:"small"`
	Unread   int            `json:"unread"`
	Failed   int            `json:"failed"`
	NotFaces int            `json:"notFaces"`
}

// FacesPage is a page of a set's faces, of Total: a person's confirmed
// faces by picture; those that wait under a person, the surest first; a
// group's, by picture; the others' by picture. A person's two parts are
// two sets, each read and counted on its own (board 163).
type FacesPage struct {
	Total int         `json:"total"`
	Faces []ShownFace `json:"faces"`
}

// FacesAPI is the Faces view's calls (FacesService).
type FacesAPI interface {
	// Overview is the view's heading and its list.
	Overview() (FacesOverview, error)
	// People are the rows of the persons of the tags, as Overview lists
	// them, and nothing else: what the page reads after an answer, in
	// place of the whole list. A tag that is no person of the list is
	// left out.
	People(tags []int64) ([]FacePerson, error)
	// Faces is a page of a set's faces: from offset, at most limit (200
	// when limit is 0 or less, 500 at most).
	Faces(set FaceSet, offset, limit int) (FacesPage, error)
	// Name says who the faces are, as This is… does for each (board 147):
	// a Yes for the person on each face, the tag confirmed on each
	// picture, an answer of another person for a face taken back. tag is
	// a person tag, or 0 with name, which makes a person tag of it; a
	// person with Recognise by face off gets it on. One step of undo; it
	// returns the tag. face_gone for a face no longer found.
	Name(faces []FaceRef, tag int64, name string) (int64, error)
	// Apart says the faces are not the same person as the face from:
	// faces of a group taken out of it, or two groups kept apart by their
	// representatives. One step of undo.
	Apart(faces []FaceRef, from FaceRef) error
	// Hide hides a group of faces no one is named for (ADR 0070 §4): each
	// of its faces is kept as hidden, and the group leaves the list and
	// the count of faces to name (People's badge); faces that fall into it
	// later are hidden with it. One step of undo; it returns how many
	// faces were hidden. face_gone for a group no longer made.
	Hide(group FaceRef) (int, error)
	// Show shows a hidden group again: the answer is taken back for all
	// its faces. One step of undo; it returns how many faces.
	Show(group FaceRef) (int, error)
	// SetOf is the set a face is in, for All faces in the viewer.
	// face_gone for a face no longer found.
	SetOf(face FaceRef) (FaceSet, error)
	// Answer says yes or no for the faces and a person (board 163):
	// Confirm and Reject of the suggested faces ticked, Not <name> of
	// the confirmed. yes also confirms the tag on each picture and takes
	// the faces out of the faces hidden, as TagService.SetFace does. One
	// step of undo; it returns how many faces. face_gone for a face no
	// longer found.
	Answer(faces []FaceRef, tag int64, answer string) (int, error)
	// TakeBack takes the owner's answers for the faces and a person away,
	// in one step of undo; a face with no answer for it is left as it is.
	// It returns how many answers were taken back.
	TakeBack(faces []FaceRef, tag int64) (int, error)
	// NotFace marks the faces not a face (board 212): each is no longer
	// shown, grouped or matched, and the owner's Yes for it, a confirmed
	// face's, is taken back with it; a face the owner drew is left as it
	// is (Remove this box takes it away). One step of undo; it returns how
	// many faces were marked. face_gone for a face no longer found.
	NotFace(faces []FaceRef) (int, error)
	// Found is how many faces the view's sets hold now, for the Banner of
	// the faces that came since the list was read (board 163, section 8).
	Found() (int, error)
}
