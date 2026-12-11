package metrics

// The names the app measures under, as Prometheus would have them. A
// label is one value of a small fixed set, named beside each.
const (
	// WorkerCall is how long the worker took over a call, from the request
	// sent to its reply; label: the protocol's method (thumbnail, tag, ...).
	WorkerCall = "worker_call_seconds"
	// StoreQuery is how long a query took; label: the database's name
	// without .db (library, thumbs, vectors, textvectors).
	StoreQuery = "store_query_seconds"
	// StoreSlow counts the queries that took longer than the slow limit;
	// label: as StoreQuery.
	StoreSlow = "store_query_slow_total"
	// JobPass is how long a background pass took, from its start to its
	// end; label: the job's kind.
	JobPass = "job_pass_seconds"
	// JobFiles counts the files the passes went through; label: as JobPass.
	JobFiles = "job_pass_files_total"
	// ThumbServe is how long the thumbnail route took to answer; no label.
	ThumbServe = "thumb_serve_seconds"
)

// The runtime's figures, read at each snapshot and at each View.
const (
	GoHeap       = "go_memory_heap_bytes"    // the heap's live objects
	GoTotal      = "go_memory_total_bytes"   // all the memory the runtime has from the system
	GoGCRate     = "go_gc_cycles_per_minute" // the clean-ups a minute over the step
	GoGCPause    = "go_gc_pause_seconds_max" // the longest clean-up pause in the step
	GoGoroutines = "go_goroutines"           // the goroutines
	goGCCycles   = "go_gc_cycles_total"      // the clean-ups so far, in the file only
)

// RuntimeFigures are the runtime's figures in the order a screen shows them.
var RuntimeFigures = []string{GoHeap, GoTotal, GoGCRate, GoGCPause, GoGoroutines}
