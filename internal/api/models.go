package api

import "context"

// Models: the model manager and downloader (ADR 0014, 0047 §4, §11, §16).
// The screens come with work package 11; this is the call surface they
// use.

// EvModelsChanged is sent when a model's state or download moves, and when
// the models folder changes: ModelsChanged.
const EvModelsChanged = "models.changed"

// ModelsChanged says which model changed, with its state and progress; an
// empty ID is the folder or the whole list. The UI reads Models again.
type ModelsChanged struct {
	Rev
	ID    string `json:"id"`
	State string `json:"state"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
}

// ModelsState is the model manager's screen: the folder, whether the model
// features can run on this machine, and the catalogue with what is
// installed.
type ModelsState struct {
	Folder           ModelsFolder     `json:"folder"`
	Features         Features         `json:"features"`
	CatalogueVersion int              `json:"catalogueVersion"`
	Updates          CatalogueUpdates `json:"updates"`
	Models           []Model          `json:"models"`
}

// CatalogueUpdates says where the catalogue's updates come from (ADR 0047
// §16): nowhere until the project's repository is published, the address
// built into the app, or the owner's advanced setting.
type CatalogueUpdates struct {
	On        bool   `json:"on"`
	URL       string `json:"url"`       // the address in use; "" when off
	Custom    bool   `json:"custom"`    // the owner's setting, not the app's address
	CheckedMs int64  `json:"checkedMs"` // the last fetch that worked; 0 when none
}

// CatalogueCheck is how "Check for new models" ended.
type CatalogueCheck struct {
	// Status is CatalogueOff, CatalogueDone or CatalogueFailed.
	Status string `json:"status"`
	// Reason is a CatalogueFailed's: a Reason constant below.
	Reason string `json:"reason"`
	// Detail is for the log: the HTTP status, or what was wrong.
	Detail string `json:"detail"`
	// Fetched is false when the catalogue was fetched within the day and
	// nothing was asked.
	Fetched   bool  `json:"fetched"`
	Version   int   `json:"version"`   // the catalogue's version in use
	CheckedMs int64 `json:"checkedMs"` // the last fetch that worked
}

// The statuses of a check for new models.
const (
	CatalogueOff    = "off"    // no address: nothing was contacted
	CatalogueDone   = "done"   // fetched, or fetched within the day
	CatalogueFailed = "failed" // with a reason
)

// The reasons a check for new models failed.
const (
	ReasonCatalogueAddress  = "catalogue_address"   // the address is not an https address
	ReasonCatalogueNetwork  = "catalogue_network"   // no answer: offline, the proxy, the name
	ReasonCatalogueStatus   = "catalogue_status"    // an HTTP status other than 200, in Detail
	ReasonCatalogueTooLarge = "catalogue_too_large" // larger than a catalogue can be
	ReasonCatalogueFormat   = "catalogue_format"    // not a catalogue this app reads
)

// ModelsFolder is where the models and the runtime pack go.
type ModelsFolder struct {
	Path    string `json:"path"` // empty when there is no default and none was chosen
	Default bool   `json:"default"`
	// State is "" when it can be used, or "missing", "read_only" or
	// "choose" (the program folder cannot be written: pick one).
	State     string `json:"state"`
	FreeBytes int64  `json:"freeBytes"` // -1 when not known
}

// Features says whether the model features can run here: a supported
// NVIDIA card and driver, and the VC++ runtime (ADR 0047 §16).
type Features struct {
	On bool `json:"on"`
	// Reason is why not: "no_nvidia", "no_gpu_reading", "driver_old",
	// "card_old", "vc_runtime_missing".
	Reason    string   `json:"reason"`
	Card      string   `json:"card"`
	Driver    string   `json:"driver"`
	VCMissing []string `json:"vcMissing"`
}

// Model is a catalogue entry, or an installed model no longer in the
// catalogue, with its state.
type Model struct {
	ID   string `json:"id"`
	Kind string `json:"kind"` // "model" or "runtime"
	Name string `json:"name"`
	// ShortName is the name where the model says where something came
	// from (board 60): the catalogue's short name, else Name.
	ShortName string   `json:"shortName"`
	Roles     []string `json:"roles"`
	Default   bool     `json:"default"`
	Supported bool     `json:"supported"` // false: needs a newer version of the app
	// Served says it runs in the model server (llama-server), not the
	// worker: the description and text models (ADR 0059 §2). One the app
	// does not offer yet is not Supported; the screen says it waits for
	// the model server rather than for a newer app (board 87).
	Served    bool  `json:"served"`
	SizeBytes int64 `json:"sizeBytes"`
	VRAMMB    int   `json:"vramMb"`
	// Licences are shown before the download; LicenceKey is what Download
	// takes to say they were accepted. Accepted says the stored acceptance
	// holds for these texts.
	Licences   []Licence `json:"licences"`
	LicenceKey string    `json:"licenceKey"`
	Accepted   bool      `json:"accepted"`
	// State is "" when not installed, else a model state: "queued", "downloading",
	// "paused", "checking", "ready", "failed_check", "failed", "disabled".
	State  string `json:"state"`
	Detail string `json:"detail"` // a code: "disk_full", "sha256:<file>", "cosine:<value>:<image>"
	Done   int64  `json:"done"`
	Total  int64  `json:"total"`
	// Active and Pending are the roles it holds.
	Active     []string `json:"active"`
	Pending    []string `json:"pending"`
	Verified   string   `json:"verified"`   // "downloaded" or "published": where its hashes come from
	Unverified string   `json:"unverified"` // what was not checked, in English, for the log and the developer
	// About is the catalogue's English description, shown when the UI's
	// language has no models.about.<ID>; Homepage is the model card's page
	// and Manual how its files are got by hand, in English (ADR 0047 §11).
	About    string `json:"about"`
	Homepage string `json:"homepage"`
	Manual   string `json:"manual"`
	// Folder is where its files go by hand: the entry's folder, or for the
	// pack the folder its archives go in. Files are those files, named
	// under Folder.
	Folder string      `json:"folder"`
	Files  []ModelFile `json:"files"`
	// InPlace is what of its files are already in Folder, by size, for an
	// entry not installed: InPlaceNone, InPlaceSome or InPlaceAll; "" once
	// it is installed. InTheWay names a file whose name is taken by one of
	// another size.
	InPlace  string `json:"inPlace"`
	InTheWay string `json:"inTheWay"`
}

// VideoDownload is the ffmpeg the app fetches for the videos (ADR 0082, board
// 255), which is not among the models. models.changed is sent for it too.
type VideoDownload struct {
	ID         string `json:"id"` // "" where there is none for this system
	Name       string `json:"name"`
	Version    string `json:"version"`
	SizeBytes  int64  `json:"sizeBytes"` // of the download
	DiskBytes  int64  `json:"diskBytes"` // once installed
	LicenceKey string `json:"licenceKey"`
	Page       string `json:"page"`   // where it comes from
	Dir        string `json:"dir"`    // its folder; "" while it is only offered
	State      string `json:"state"`  // as Model.State
	Detail     string `json:"detail"` // as Model.Detail
	Done       int64  `json:"done"`
	Total      int64  `json:"total"`
	// Update is a newer one than this, which is ready: offered (State ""),
	// on its way or stopped. This one serves until the new one is ready and
	// takes its place; nil for none.
	Update *VideoDownload `json:"update"`
}

// ModelFile is one download of an entry, for getting it by hand.
type ModelFile struct {
	Name   string `json:"name"` // under the entry's Folder, with forward slashes
	Size   int64  `json:"size"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	// Found is FileInPlace, FileMissing or FileInTheWay, by size; "" once
	// the entry is installed.
	Found string `json:"found"`
}

// What of an entry's files are in place, by size (Model.InPlace), and
// what was found of one file (ModelFile.Found).
const (
	InPlaceNone  = "none"
	InPlaceSome  = "some"
	InPlaceAll   = "all"
	FileInPlace  = "in_place"
	FileMissing  = "missing"
	FileInTheWay = "in_the_way"
)

// Licence is one part of an entry's terms.
type Licence struct {
	Part    string `json:"part"`
	SPDX    string `json:"spdx"`
	Summary string `json:"summary"` // the message key of its plain line
	CardURL string `json:"cardUrl"`
	Source  string `json:"source"`
	// LicenceURL is the licence's own page, https.
	LicenceURL string `json:"licenceUrl"`
	// Note is "" for a licence the catalogue offers in one click, or
	// "non_commercial" or "unclear", shown in the warning colour.
	Note string `json:"note"`
	// From is the address of the download the part comes in, its From
	// line (board 217): the file that is its text, or the archive its text
	// is taken from; "" for a text the app holds.
	From string `json:"from"`
}

// LicenceText is a licence's full text, or where to read it before the
// download when the text comes with the download (NVIDIA's).
type LicenceText struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

// DownloadedLicence is a row of About › Licences, "Downloaded models and
// runtime", read from the models folder so it shows offline.
type DownloadedLicence struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Part    string `json:"part"`
	SPDX    string `json:"spdx"`
	Path    string `json:"path"`    // the text kept with the files
	Missing bool   `json:"missing"` // the folder is not there
	// Version is a model's revision (its source's last commit, short) or
	// the pack's version; Summary is the message key of the plain line.
	Version    string `json:"version"`
	Summary    string `json:"summary"`
	Source     string `json:"source"`
	CardURL    string `json:"cardUrl"`
	AcceptedMs int64  `json:"acceptedMs"` // when its licence was accepted; 0 when not known
}

// ModelsMove is how a move of the models folder ended.
type ModelsMove struct {
	Path string `json:"path"`
	// Left lists the old copies that stay where they were: deleting is
	// switched off, or a file was not ours to send to the recycle bin.
	Left    []string `json:"left"`
	Trashed int      `json:"trashed"`
}

// ModelRemoval is how a removal ended: Left lists the files to remove by
// hand when deleting is switched off.
type ModelRemoval struct {
	Left    []string `json:"left"`
	Trashed int      `json:"trashed"`
}

// The reasons of the model manager's errors.
const (
	ReasonModelUnknown       = "model_unknown"        // values: id
	ReasonModelUnsupported   = "model_unsupported"    // values: id; needs a newer version of the app
	ReasonLicenceNotAccepted = "licence_not_accepted" // values: id; the texts shown are not the ones accepted
	ReasonModelFeaturesOff   = "model_features_off"   // values: reason, driver, missing
	ReasonModelsFolder       = "models_folder"        // values: state ("missing", "read_only", "choose"), path
	ReasonModelsDiskFull     = "models_disk_full"     // values: path, need, free (bytes)
	ReasonModelBusy          = "model_busy"           // values: id; a download, a check or a move runs
	ReasonModelState         = "model_state"          // values: id, state; not in a state for this
	ReasonModelsMoveSame     = "models_move_same"     // values: path
	ReasonModelsMoveTaken    = "models_move_taken"    // values: path; it holds models or a pack already
	ReasonModelsMoveFailed   = "models_move_failed"   // values: file, detail; the old folder stays in use
	ReasonModelsMoveNoRoom   = "models_move_no_room"  // values: path, need, free (bytes); nothing was copied
	ReasonModelRole          = "model_role"           // values: id, role; not a role this model takes
	ReasonRoleNoRule         = "role_no_rule"         // values: role; a role no folder's rule can be set for
)

// ModelAPI is the model manager's call surface.
type ModelAPI interface {
	Models() (ModelsState, error)
	LicenceText(id, part string) (LicenceText, error)
	// Download accepts the entry's licences, given by the key shown, and
	// starts its download.
	Download(id, licenceKey string) error
	Pause(id string) error
	Resume(id string) error
	// Retry: "Try again" or "Download again".
	Retry(id string) error
	Remove(id string) (ModelRemoval, error)
	// VideoPack is the ffmpeg the app fetches for the videos; Download,
	// Retry and Remove take its ID. CancelVideoPack gives up its download.
	VideoPack() (VideoDownload, error)
	CancelVideoPack() error
	Select(role, id string) error
	MoveFolder(path string) (ModelsMove, error)
	// CheckForModels fetches the catalogue's updates, at most once a day.
	CheckForModels() (CatalogueCheck, error)
	// SetCatalogueAddress is the advanced setting: an https address the
	// catalogue's updates come from instead of the app's; "" for the app's.
	SetCatalogueAddress(url string) error
	DownloadedLicences() ([]DownloadedLicence, error)
}

// The model server (ADR 0059 §2, board 84): the description model and the
// text model run in llama-server, which the app runs on 127.0.0.1, one
// process per model; or in the owner's own server, at an address on this
// computer only.
const (
	ServerApp = "app" // the app runs llama-server
	ServerOwn = "own" // the owner's own server
)

// EvServerChanged is sent when one of the app's model servers starts, gets
// ready, ends or is stopped: ServerStatus, the block now.
const EvServerChanged = "server.changed"

// The states of a model's server (ServedModel.State).
const (
	ServerStopped  = "stopped"  // not running: started when there is work
	ServerStarting = "starting" // the app's server loads its model; up to two minutes
	ServerRunning  = "running"  // answers
	ServerFailed   = "failed"   // stays down until StartServerAgain; Reason says why
)

// Why the app's server last stopped (ServedModel.Stopped).
const (
	ServerStopIdle  = "idle"   // the work was done a minute ago, which frees the card
	ServerStopHeld  = "held"   // the governor held heavy work: a game, the battery, set hours
	ServerStopByYou = "by_you" // Stop in Settings › Models
)

// The reasons of the model server: the codes of ServerStatus.Reason and
// ServedModel.Reason, of a describe line that waits for its server, and of
// an error of EndpointAPI.SetServer. The card's memory is ReasonGPUMemory.
const (
	ReasonNotLoopback   = "not_loopback"   // values: address; an address not on this computer is refused
	ReasonServerAddress = "server_address" // values: address; not a server's address
	ReasonNoAnswer      = "no_answer"      // the owner's server does not answer its list of models
	ReasonNoModel       = "no_model"       // the owner's server lists no model
	ReasonEndedTwice    = "ended_twice"    // the app's server ended by itself twice; it stays down
	ReasonNoProgram     = "no_program"     // llama-server is not in the models folder
	ReasonServerDown    = "server_down"    // the server does not answer; the work waits for it
	ReasonServerStarts  = "server_starts"  // the app's server loads its model; up to two minutes
)

// ServerStatus is the model server's block (board 84): who runs it, the
// owner's address, and each model in a role on it.
type ServerStatus struct {
	Rev
	Kind    string `json:"kind"`    // ServerApp or ServerOwn
	Address string `json:"address"` // the owner's server's address; "" for the app's
	// KeySet says the owner gave an API key for their server; the key
	// itself is never sent back.
	KeySet bool `json:"keySet"`
	// Program is the version of llama-server installed and ready,
	// "b12774"; "" while there is none.
	Program string `json:"program"`
	// Listed are the models the owner's server lists, after CheckServer.
	Listed []string `json:"listed"`
	// Reason is the last check's code (ReasonNoAnswer, ReasonNoModel), ""
	// when it answered or none was made.
	Reason string        `json:"reason"`
	Models []ServedModel `json:"models"`
}

// ServedModel is a model in a role on the model server.
type ServedModel struct {
	Model string `json:"model"` // the model's ID; its catalogue entry names it
	Role  string `json:"role"`  // captioner:image or embedder:text
	State string `json:"state"` // a Server state constant
	// Address is where the app's server of it listens while it runs,
	// "127.0.0.1:41234"; the owner's for the owner's server.
	Address string `json:"address"`
	Reason  string `json:"reason"` // a failed server's reason
	// Restarts is how many times the app's server of it ended by itself
	// since the app started.
	Restarts int `json:"restarts"`
	// The app's server only. PID is its process while it runs, 0 when
	// not; SinceMs when it got ready (running) or started (starting).
	PID     int   `json:"pid"`
	SinceMs int64 `json:"sinceMs"`
	// MemoryMB is its memory on the card, as the system's counters read
	// it, -1 when not known; NeedMB is the catalogue's estimate.
	MemoryMB int `json:"memoryMb"`
	NeedMB   int `json:"needMb"`
	// Stopped is why it last stopped, a ServerStop constant, "" when it
	// has not stopped since the app started; StoppedMs when.
	Stopped   string `json:"stopped"`
	StoppedMs int64  `json:"stoppedMs"`
}

// EndpointAPI is the model server's call surface (board 84).
type EndpointAPI interface {
	// Server is the server's block now.
	Server() (ServerStatus, error)
	// SetServer makes the owner's server at address the one the models
	// run on, or the app's own again for "". An address not on this
	// computer is refused with ReasonNotLoopback (ADR 0016).
	SetServer(address string) (ServerStatus, error)
	// CheckServer asks the owner's server its list of models (Listed,
	// Reason); for the app's it reads the state of each.
	CheckServer(ctx context.Context) (ServerStatus, error)
	// StartServerAgain lets a server that ended twice start again, and the
	// descriptions go on ("Start again").
	StartServerAgain() error
	// SetServerKey keeps the API key the owner's server takes, "" for
	// none. It is stored with the settings and never logged or sent back.
	SetServerKey(key string) (ServerStatus, error)
	// StopServer stops the app's servers now (board 84's Stop); each
	// starts again with the next batch.
	StopServer() (ServerStatus, error)
	// StartServer starts the app's servers of the models in roles (board
	// 84's Start); it answers at once, and server.changed says how it goes.
	StartServer() (ServerStatus, error)
}
