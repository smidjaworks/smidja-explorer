package api

// The folders' rules for a conditional role, and which models read a file
// (ADR 0047 §3, §14; board 48). Phase 4 has one conditional role: the
// photo tagger, which reads only photos.

// RolePhotoTagger is the photo tagger's role: a tagger of images whose
// medium is photo.
const RolePhotoTagger = "tagger:image:photo"

// The modes of a folder's rule (RoleRuleDTO.Mode); "" removes the rule,
// so the nearest folder above counts again ("As found").
const (
	RoleRuleAlways = "always"
	RoleRuleNever  = "never"
)

// RoleRuleDTO is a library folder's rule for a role, inherited by the
// folders below it until one has its own.
type RoleRuleDTO struct {
	Dir  int64  `json:"dir"`
	Path string `json:"path"`
	Role string `json:"role"`
	Mode string `json:"mode"`
}

// RoleRuleChange is what a change of rules did: the files below the
// folders that are now due for the role (Due), and those whose evidence of
// the role was taken off because they no longer match (Dropped).
type RoleRuleChange struct {
	Due     int `json:"due"`
	Dropped int `json:"dropped"`
}

// The states of a model on a file (ModelOnFile.State).
const (
	ModelRead       = "read"        // its evidence is there
	ModelWaiting    = "waiting"     // due: in the backlog, or held (Held)
	ModelNotForFile = "not_for_it"  // the role's condition does not match the file (Why)
	ModelUndecided  = "undecided"   // the condition is not scored yet: waits for the embedding
	ModelFailed     = "failed"      // its job failed for good on the file
	ModelNoneActive = "not_present" // the role has no model: not installed or not chosen
)

// The reasons a conditional role does or does not read a file
// (ModelOnFile.Why), in the order they decide (board 48).
const (
	WhyConfirmed    = "confirmed"     // the owner confirmed the condition's tag on the file
	WhyRejected     = "rejected"      // the owner rejected it
	WhyFolderAlways = "folder_always" // the nearest folder with a rule says always (Folder)
	WhyFolderNever  = "folder_never"  // it says never (Folder)
	WhyScore        = "score"         // the condition's score (Score) against its least (Min)
	WhyNotScored    = "not_scored"    // no score yet
)

// ModelOnFile is one role's model and what it did with a file: the panel's
// "Taggers on this file".
type ModelOnFile struct {
	Role  string `json:"role"`
	Model string `json:"model"` // the model's ID, named by its catalogue entry; empty for ModelNoneActive
	State string `json:"state"`
	// ReadMs is when its evidence was written, Tags how many names it gave
	// (taggers only), when State is ModelRead.
	ReadMs int64 `json:"readMs"`
	Tags   int   `json:"tags"`
	// For a conditional role: why it reads the file or not, the folder
	// whose rule decided, and the condition's score and least score, 0 to 1.
	Why    string  `json:"why"`
	Folder string  `json:"folder"`
	Score  float64 `json:"score"`
	Min    float64 `json:"min"`
	// Held is why heavy work is held now, a Reason constant, while the
	// file waits.
	Held string `json:"held"`
}

// RoleAPI is the folders' rules for the photo tagger and the models on a
// file.
type RoleAPI interface {
	// RoleRules lists every folder's rule, by path, then role.
	RoleRules() ([]RoleRuleDTO, error)
	// SetRoleRule sets the rule of library folders for a role, one step of
	// undo; mode "" removes it. A folder outside the library is refused.
	// The files that now match are due, those that no longer do lose the
	// role's evidence.
	SetRoleRule(dirs []int64, role, mode string) (RoleRuleChange, error)
	// FileModels lists each role with a model, and the conditional roles,
	// with what their model did with the file.
	FileModels(file int64) ([]ModelOnFile, error)
}
