package sqlitelib

// replaced are the migrations of library.db that its baseline,
// 20261201000000_baseline, stands for: a file made before the baseline
// records them, and gets the baseline recorded in their place (ADR 0029).
var replaced = []string{
	"20261123000001", // init
	"20261123000002", // settings_models_search
	"20261124000001", // files_deleted_at
	"20261124000002", // jobs_file_created
	"20261124000003", // sort_keys
	"20261124000004", // tag_description
	"20261124000005", // files_seen_at
	"20261125000001", // dirs_excluded
	"20261125000002", // hidden
	"20261125000007", // dirs_shows
	"20261125000008", // partial_indexes
	"20261125000009", // pins
	"20261125000010", // file_turn
	"20261126000001", // file_identity
	"20261126000010", // source_reads
	"20261126000020", // duplicates
	"20261126000050", // files_missing_at
	"20261127000010", // merge
	"20261127000020", // search_index
	"20261127000030", // tag_not_duplicates
	"20261130000010", // views_collections
	"20261130000020", // undo
	"20261130000030", // undo_batch_files
	"20261201000010", // models_state
	"20261201000020", // classifier
	"20261201000030", // owner_answers
	"20261201000040", // medium_tags
	"20261202000010", // tag_identity
	"20261203000010", // review_indexes
	"20261204000010", // medium_ai_generated
	"20261205000030", // media_refit
	"20261206000010", // files_unhashed
	"20261207000010", // tag_media
	"20261209000040", // import_results
	"20261210000010", // import_taggings
	"20261211000010", // model_queued_at
	"20261212000021", // palettes
	"20261213000010", // standins
	"20261214000030", // import_taggings_tag
	"20261215000010", // owner_captions
	"20261216000010", // sent_log_at
	"20261217000010", // tag_links
	"20261218000010", // sequences
	"20261220000010", // sequence_finders
	"20261221000010", // written_files
	"20261228000010", // sequence_labels
	"20261229000010", // sequence_confidence
	"20261230000010", // tag_faces
	"20261230000030", // written_identity
	"20261231000010", // sequence_maybe
	"20261231000020", // face_apart
	"20261231000030", // face_hidden
	"20261231000040", // face_marks
	"20261231000050", // index_review
	"20261231000060", // jobs_aside
	"20261231000070", // extensions
}
