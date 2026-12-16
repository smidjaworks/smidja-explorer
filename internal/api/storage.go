package api

// Settings › Storage (board 70): what the library takes on disk, measured
// in Go in the background and kept with the time it was measured. The UI
// writes every word; Go sends kinds, names, paths and bytes.

// EvStorageMeasured is sent when a measurement's slow part ended: the
// tables of library.db, the thumbnails by size, the vectors by model and
// the duplicates. The UI reads Storage again. Rev.
const EvStorageMeasured = "storage.measured"

// StorageAPI is the page's calls.
type StorageAPI interface {
	// Storage is the last measurement, made now when there is none; its
	// slow part follows in the background and storage.measured says when
	// it is there.
	Storage() (Storage, error)
	// MeasureStorage measures again: the quick part now, the slow part in
	// the background ("Measure again").
	MeasureStorage() (Storage, error)
	// RemoveBeforeRestore removes the library as it was before a restore
	// (board 122): a file the app made, removed only at the owner's word.
	RemoveBeforeRestore() (Storage, error)
}

// Storage is the page.
type Storage struct {
	// MeasuredMs is when the quick part was measured.
	MeasuredMs int64 `json:"measuredMs"`
	// Measuring says the slow part is under way: its items are Pending,
	// Tables is empty and Duplicates not Ready until storage.measured.
	Measuring  bool   `json:"measuring"`
	DataPath   string `json:"dataPath"`
	ModelsPath string `json:"modelsPath"` // "" when there is no models folder
	// Data is the data folder's items, Models the models folder's.
	Data   []StorageItem `json:"data"`
	Models []StorageItem `json:"models"`
	// Tables is library.db by table, largest first, its indexes in.
	Tables []StorageTable `json:"tables"`
	// Folders is the library folders' own files, from library.db.
	Folders []StorageFolder `json:"folders"`
	// Drives is each drive the data folder, the models folder and the
	// library folders are on.
	Drives     []StorageDrive    `json:"drives"`
	Duplicates StorageDuplicates `json:"duplicates"`
	// KeptCopy is the old data folder a move kept, with its databases'
	// bytes; "" when there is none.
	KeptCopy  string `json:"keptCopy"`
	KeptBytes int64  `json:"keptBytes"`
}

// StorageItem is one thing in the data folder or the models folder.
type StorageItem struct {
	// Kind is a Storage constant below.
	Kind string `json:"kind"`
	// Name is a model's ID for StorageVectors, StorageModel and
	// StoragePart, the pack's folder for StoragePack; "" otherwise.
	Name string `json:"name"`
	// Where is the files it is, by their names in its folder.
	Where string `json:"where"`
	Bytes int64  `json:"bytes"`
	Files int    `json:"files"`
	// Held says a role holds the model of StorageVectors: its vectors
	// stay. The clean-up deletes the others.
	Held bool `json:"held"`
	// Pending is a whole file whose parts the slow part tells.
	Pending bool `json:"pending"`
	// Spare is what keeping the newest copy only would win, for
	// StorageBackups: an action proposed, not built (board 70).
	Spare int64 `json:"spare"`
}

// The kinds of a StorageItem.
const (
	StorageLibrary      = "library"        // library.db with its journals
	StorageBackups      = "backups"        // copies made before a database update
	StorageScheduled    = "scheduled"      // the scheduled copies of library.db (board 122)
	StorageRestore      = "before_restore" // the library as it was before a restore, with its journal
	StorageThumbs       = "thumbs"         // thumbs.db, while its parts are measured
	StorageThumbsNormal = "thumbs_normal"  // the thumbnails of the normal size
	StorageThumbsLarge  = "thumbs_large"   // the large ones
	StoragePreviews     = "previews"       // the viewer's previews
	StorageAnimations   = "animations"     // the animated previews of the tiles (ADR 0068)
	StorageThumbsRest   = "thumbs_rest"    // the rest of thumbs.db: free room, keys
	StorageVectorsFile  = "vectors_file"   // vectors.db, while its parts are measured
	StorageVectors      = "vectors"        // one model's vectors
	StorageVectorsRest  = "vectors_rest"   // the rest of vectors.db: look-alike groups, free room
	StorageFileLog      = "file_log"       // logs\files*.jsonl
	StorageAppLog       = "app_log"        // logs\reflib.log, reflib.old.log, crash.log
	StorageSetAside     = "set_aside"      // damaged and failed-update files, never deleted
	StorageOther        = "other"          // the folder's settings and anything else
	StoragePack         = "pack"           // runtime\<version>
	StorageVideoPack    = "video_pack"     // ffmpeg\<version>, the ffmpeg fetched for the videos
	StorageModel        = "model"          // models\<id>, its downloads left out
	StoragePart         = "part"           // a download not finished, *.part
)

// StorageTable is one table of library.db.
type StorageTable struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

// StorageFolder is a library folder with its files by extension, largest
// first.
type StorageFolder struct {
	Path  string          `json:"path"`
	Files int             `json:"files"`
	Bytes int64           `json:"bytes"`
	Exts  []StorageFormat `json:"exts"`
}

// StorageFormat is the files of one extension, lower case without the dot.
type StorageFormat struct {
	Ext   string `json:"ext"`
	Files int    `json:"files"`
	Bytes int64  `json:"bytes"`
}

// StorageDrive is a drive by its root, with what the library keeps on it.
type StorageDrive struct {
	Root  string `json:"root"`
	Free  int64  `json:"free"`
	Total int64  `json:"total"`
	// Holds is "data", "models" and "library", in that order, those that
	// are on it.
	Holds []string `json:"holds"`
}

// StorageDuplicates is what exact duplicates take beyond one copy each.
type StorageDuplicates struct {
	Ready  bool  `json:"ready"`
	Groups int   `json:"groups"`
	Bytes  int64 `json:"bytes"`
}

// What a drive holds.
const (
	DriveData    = "data"
	DriveModels  = "models"
	DriveLibrary = "library"
)
