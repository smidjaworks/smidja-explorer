package api

// The faces of a picture and of a tag (ADR 0065, boards 146 and 147): what
// the detector found, what the owner said, what the match by face
// suggests, and the pictures with a face like one. A face is named by its
// box, as fractions of the picture after orientation, and within one
// answer by its number, 1 for the detector's best.
//
// A face's cut-out is drawn by the UI from the file's own thumbnail (the
// large one, /thumb/<id>?s=l), placed so that the box fills the frame:
// Go serves no picture of a face and stores none.

// Why a file has, or has not, faces to show (FileFaces.State).
const (
	// FacesOff: no tag has Recognise by face on, so nothing is looked for.
	FacesOff = "off"
	// FacesNoModel: no face detector holds its role.
	FacesNoModel = "no_model"
	// FacesNotPhoto: the detector looks at photos, and this is none by
	// the image model's reading; it is looked at once it is an example of
	// a tag recognised by face.
	FacesNotPhoto = "not_photo"
	// FacesWaiting: the detector has not looked at the file yet.
	FacesWaiting = "waiting"
	// FacesReady: the detector looked at it; Faces is what it found, none
	// included.
	FacesReady = "ready"
	// FacesFailed: the detector failed on the file for good (it cannot be
	// decoded, or its faces cannot be kept); it is not looked at again
	// until the file changes or the owner tries the failed work again.
	FacesFailed = "failed"
)

// The reasons of FindSimilarFace.
const (
	ReasonNoFaceModels = "no_face_models" // a face detector and a face recogniser are not both in use
	ReasonFaceNotRead  = "face_not_read"  // the recogniser has no vector of this face: too small, or not read yet
)

// The reasons of the owner's marks on faces (board 156): NotFace, IsFace,
// DrawFace and RemoveFace.
const (
	ReasonFaceNotLooked = "face_not_looked" // the detector has not looked at the photo yet: a face is drawn once it has
	ReasonFaceTooSmall  = "face_too_small"  // a box drawn whose shorter side is under the least the models read; Values["side"] is it, in pixels of the picture
	ReasonFaceThere     = "face_there"      // a box drawn on a face already found or drawn
)

// FileFaces are the faces of one file, in one call (board 147). State is
// one of the Faces values; only FacesReady has Width, Height and Faces.
// Width and Height are the picture's size as the detector read it, in
// pixels, after orientation. Detector and Recogniser are the face models
// in their roles, by ID, "" when missing. Reason is the code a face model
// failed on the file for good with, as a failed job's (decode_failed,
// unsupported, not_found, no_preview), "" for none: the detector's with
// FacesFailed, the recogniser's with FacesReady, where the faces it will
// not read have Failed set.
//
// Faces leaves out the faces the owner marked not a face; NotFaces lists
// their boxes, by box, for Show and It is a face (board 156), and
// NotFacesMs when each was marked, in Unix milliseconds, 0 for a mark
// made before that was kept (board 212, Marked by you).
type FileFaces struct {
	State      string     `json:"state"`
	Reason     string     `json:"reason"`
	Detector   string     `json:"detector"`
	Recogniser string     `json:"recogniser"`
	Width      int        `json:"width"`
	Height     int        `json:"height"`
	Faces      []FileFace `json:"faces"`
	NotFaces   []FaceBox  `json:"notFaces"`
	NotFacesMs []int64    `json:"notFacesMs"`
}

// FileFace is one face of a file, the detector's best first. Number names
// it within the file, from 1. Score is the detector's, 0 to 1. Counts
// says it is large enough to be read (40 px, among the 20 largest); Read
// that the recogniser has its vector, without which it is neither an
// example nor matched. Failed says a face that counts will not be read:
// the recogniser failed on the file for good (FileFaces.Reason); a face
// that counts with neither Read nor Failed is still to be read. Answers
// are the owner's answers for it, by tag.
// Taken is the tag the face is shown as without an answer, 0 for none: a
// person recognised by face and confirmed on the file, whose pick of
// examples takes this face (the picture's one face that counts, or among
// several the one clearly nearest the tag's other examples; ADR 0065 §7).
// Nothing of it is stored: it goes with the tag, and with the owner's No
// for the face. A face the owner said is a person is never taken, and a
// face two tags take is the one's whose match scores it higher, then the
// one's with the lower ID.
// Suggested is the tag the match by face proposes for it, 0 for none: the
// best of the tags whose match on the file is this face, at the merge's
// Not sure floor or more, without the tags answered for the face, the tag
// it is taken for and those rejected on the file; SuggestedScore is the match's probability, 0 to 1.
// Drawn says the owner drew the face by hand (board 156); ByBox that the
// detector found no face inside the box drawn, so the face is read by its
// box alone and the match may be weaker.
type FileFace struct {
	Number         int          `json:"number"`
	Box            FaceBox      `json:"box"`
	Score          float64      `json:"score"`
	Counts         bool         `json:"counts"`
	Read           bool         `json:"read"`
	Failed         bool         `json:"failed"`
	Answers        []FaceAnswer `json:"answers"`
	Taken          int64        `json:"taken"`
	Suggested      int64        `json:"suggested"`
	SuggestedScore float64      `json:"suggestedScore"`
	Drawn          bool         `json:"drawn"`
	ByBox          bool         `json:"byBox"`
}

// FaceAnswer is the owner's answer for a face and a tag: "yes" or "no".
// Box is the box the answer was stored with, which ClearFace takes.
type FaceAnswer struct {
	Tag    int64   `json:"tag"`
	Answer string  `json:"answer"`
	Box    FaceBox `json:"box"`
}

// FacesUsed are the faces a tag is recognised by (board 146): Faces is a
// page of its example faces, in the order of the files' IDs, of Total;
// Pictures is how many files the tag is confirmed on. The files that gave
// no example are listed whole, by why: NoFace have no face that counts,
// Several have several faces while the tag has too few examples to tell
// which is the person, Unclear have several with none clearly the person,
// Pending are still to be looked at or read. All are empty while a face
// model is missing or the tag's switch is off.
type FacesUsed struct {
	Pictures int        `json:"pictures"`
	Total    int        `json:"total"`
	Faces    []UsedFace `json:"faces"`
	NoFace   []int64    `json:"noFace"`
	Several  []int64    `json:"several"`
	Unclear  []int64    `json:"unclear"`
	Pending  []int64    `json:"pending"`
}

// UsedFace is one example face: its file's row, the face's number and
// box, the picture's size as the detector read it, and whether the owner
// said it is the person (Said) or it was taken as the picture's only face
// or the one nearest the other examples.
type UsedFace struct {
	File   FileRow `json:"file"`
	Number int     `json:"number"`
	Box    FaceBox `json:"box"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Said   bool    `json:"said"`
}

// FaceQuery asks for the pictures with a face like one: the face Face
// (its number in FileFaces) of the file File, in a scope as find
// similar's.
type FaceQuery struct {
	File int64 `json:"file"`
	Face int   `json:"face"`
	ScopeQuery
}

// FaceMatches are the pictures found, best first, the file asked about
// left out: as SimilarResult, the similarity being that of each picture's
// most alike face, and Faces that face's box, in the order of Files. Read
// counts the files of the scope with a face the recogniser has read.
type FaceMatches struct {
	SimilarResult
	Faces []FaceBox `json:"faces"`
}
