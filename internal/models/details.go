package models

// The details of a model's state (api.Model.Detail, the row's
// state_detail): codes, never sentences (ADR 0030). The UI reads them in
// frontend/src/modelrows.ts by the part before the first colon, and says
// each in its own words. A code ending in a colon is a prefix: what
// follows names the file, the worker's code, the version or the input.
const (
	// A download paused, to resume later.
	DetailDiskFull = "disk_full" // the drive has not the room
	DetailNetwork  = "network"   // the network failed
	DetailFolder   = "folder"    // the models folder cannot be used
	// DetailNeedsFiles is a model that ran on the owner's own server with
	// none of its files here: that server is no longer set, and resuming
	// downloads them (board 175).
	DetailNeedsFiles = "needs_files"

	// DetailInPlace is a download that takes every file got by hand:
	// nothing is fetched.
	DetailInPlace = "in_place"

	// A download or a load failed.
	DetailInTheWay   = "file_in_the_way" // a file of other bytes has the name; ":" and the file follow
	DetailHash       = "sha256:"         // the file's bytes are not the catalogue's, twice
	DetailManifest   = "manifest"        // the entry as installed cannot be read
	DetailRecord     = "record"          // the pack's record of its files cannot be written
	DetailLabels     = "labels"          // a tagger's labels cannot be read
	DetailLoad       = "load:"           // the model could not be run; the worker's code follows
	DetailLoadServer = DetailLoad + "server"
	DetailPackFile   = "pack_file:"   // a file of the pack is missing or changed
	DetailOrtVersion = "ort_version:" // the worker's ONNX Runtime is another version

	// A check waits, in the state checking.
	DetailWaitingWorker  = "waiting_worker"  // no worker runs yet
	DetailWaitingRuntime = "waiting_runtime" // no runtime pack is ready
	DetailWaitingServer  = "waiting_server"  // a model llama-server runs: llama-server is not ready
	DetailWaiting        = "waiting:"        // the governor's reason the card cannot take the model follows

	// DetailUnreferenced is a model ready after a sanity check only: there
	// are no known answers for it yet.
	DetailUnreferenced = "unreferenced"

	// What a check found wrong, in the state failed_check; the input
	// follows: a known image's name, or "phrase:" and a phrase's number.
	// A face detector's: the faces found are not as many as the
	// reference's (the count comes first), or a reference face has none
	// found over it (its number comes first).
	DetailFaces     = "faces:"
	DetailFace      = "face:"
	DetailError     = "error:"     // the model failed on the input
	DetailVector    = "vector:"    // not a vector of the entry's size and of length one
	DetailReference = "reference:" // the reference answer cannot be read
	DetailCosine    = "cosine:"    // too far from the reference; the cosine comes first
	DetailTokens    = "tokens:"    // the tokenizer gave other token IDs
	DetailTag       = "tag:"       // a tag of the reference is missing; the tag comes first
	DetailExtra     = "extra:"     // a tag the reference has not scores high; the tag comes first
	DetailCaption   = "caption:"   // a description without text
	DetailPhrase    = "phrase:"
)
