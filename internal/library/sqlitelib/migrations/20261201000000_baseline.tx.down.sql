DROP TRIGGER IF EXISTS undo_face_marks_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_face_marks_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_face_marks_new;

--bun:split

DROP TRIGGER IF EXISTS undo_face_hidden_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_face_hidden_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_face_hidden_new;

--bun:split

DROP TRIGGER IF EXISTS undo_face_apart_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_face_apart_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_face_apart_new;

--bun:split

DROP TRIGGER IF EXISTS undo_sequences_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_sequences_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_sequences_new;

--bun:split

DROP TRIGGER IF EXISTS classifier_face_off;

--bun:split

DROP TRIGGER IF EXISTS classifier_face_changed;

--bun:split

DROP TRIGGER IF EXISTS classifier_face_on;

--bun:split

DROP TRIGGER IF EXISTS classifier_by_face;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_faces_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_faces_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_faces_new;

--bun:split

DROP TRIGGER IF EXISTS undo_tags_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_tags_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_tags_new;

--bun:split

DROP TRIGGER IF EXISTS undo_sequence_labels_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_sequence_labels_new;

--bun:split

DROP TRIGGER IF EXISTS undo_sequence_not_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_sequence_not_new;

--bun:split

DROP TRIGGER IF EXISTS undo_sequence_steps_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_sequence_steps_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_sequence_steps_new;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_links_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_links_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_links_new;

--bun:split

DROP TRIGGER IF EXISTS search_evidence_gone;

--bun:split

DROP TRIGGER IF EXISTS search_evidence_changed;

--bun:split

DROP TRIGGER IF EXISTS search_evidence_new;

--bun:split

DROP TRIGGER IF EXISTS undo_character_series_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_character_series_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_character_series_new;

--bun:split

DROP TRIGGER IF EXISTS undo_aliases_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_aliases_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_aliases_new;

--bun:split

DROP TRIGGER IF EXISTS undo_lookalike_dismissed_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_lookalike_dismissed_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_lookalike_dismissed_new;

--bun:split

DROP TRIGGER IF EXISTS undo_role_rules_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_role_rules_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_role_rules_new;

--bun:split

DROP TRIGGER IF EXISTS classifier_described;

--bun:split

DROP TRIGGER IF EXISTS classifier_example_off;

--bun:split

DROP TRIGGER IF EXISTS classifier_example_changed;

--bun:split

DROP TRIGGER IF EXISTS classifier_example_on;

--bun:split

DROP TRIGGER IF EXISTS undo_batch_files_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_batch_files_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_batch_files_new;

--bun:split

DROP TRIGGER IF EXISTS undo_batches_label;

--bun:split

DROP TRIGGER IF EXISTS undo_files_note;

--bun:split

DROP TRIGGER IF EXISTS undo_saved_views_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_saved_views_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_saved_views_new;

--bun:split

DROP TRIGGER IF EXISTS undo_collection_files_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_collection_files_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_collection_files_new;

--bun:split

DROP TRIGGER IF EXISTS undo_collections_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_collections_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_collections_new;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_not_duplicates_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_not_duplicates_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_tag_not_duplicates_new;

--bun:split

DROP TRIGGER IF EXISTS undo_duplicate_answers_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_duplicate_answers_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_duplicate_answers_new;

--bun:split

DROP TRIGGER IF EXISTS undo_ignored_names_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_ignored_names_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_ignored_names_new;

--bun:split

DROP TRIGGER IF EXISTS undo_file_tags_gone;

--bun:split

DROP TRIGGER IF EXISTS undo_file_tags_changed;

--bun:split

DROP TRIGGER IF EXISTS undo_file_tags_new;

--bun:split

DROP TRIGGER IF EXISTS search_source_changed;

--bun:split

DROP TRIGGER IF EXISTS search_source_unlinked;

--bun:split

DROP TRIGGER IF EXISTS search_source_moved;

--bun:split

DROP TRIGGER IF EXISTS search_source_linked;

--bun:split

DROP TRIGGER IF EXISTS search_alias_gone;

--bun:split

DROP TRIGGER IF EXISTS search_alias_changed;

--bun:split

DROP TRIGGER IF EXISTS search_alias_new;

--bun:split

DROP TRIGGER IF EXISTS search_tag_renamed;

--bun:split

DROP TRIGGER IF EXISTS search_tag_off;

--bun:split

DROP TRIGGER IF EXISTS search_tag_changed;

--bun:split

DROP TRIGGER IF EXISTS search_tag_on;

--bun:split

DROP TRIGGER IF EXISTS search_file_gone;

--bun:split

DROP TRIGGER IF EXISTS search_file_changed;

--bun:split

DROP TRIGGER IF EXISTS search_file_new;

--bun:split

DROP TABLE IF EXISTS extension_results;

--bun:split

DROP TABLE IF EXISTS extensions;

--bun:split

DROP TABLE IF EXISTS face_marks;

--bun:split

DROP TABLE IF EXISTS face_hidden;

--bun:split

DROP TABLE IF EXISTS face_apart;

--bun:split

DROP TABLE IF EXISTS written_files;

--bun:split

DROP TABLE IF EXISTS tag_faces;

--bun:split

DROP TABLE IF EXISTS sequence_labels;

--bun:split

DROP TABLE IF EXISTS sequence_dirs;

--bun:split

DROP TABLE IF EXISTS sequence_not;

--bun:split

DROP TABLE IF EXISTS sequence_steps;

--bun:split

DROP TABLE IF EXISTS sequences;

--bun:split

DROP TABLE IF EXISTS tag_links;

--bun:split

DROP TABLE IF EXISTS import_taggings;

--bun:split

DROP TABLE IF EXISTS palette_colours;

--bun:split

DROP TABLE IF EXISTS palettes;

--bun:split

DROP TABLE IF EXISTS import_results;

--bun:split

DROP TABLE IF EXISTS name_kinds;

--bun:split

DROP TABLE IF EXISTS character_series;

--bun:split

DROP TABLE IF EXISTS lookalike_dismissed;

--bun:split

DROP TABLE IF EXISTS role_rules;

--bun:split

DROP TABLE IF EXISTS name_census;

--bun:split

DROP TABLE IF EXISTS condition_scores;

--bun:split

DROP TABLE IF EXISTS classifier_due;

--bun:split

DROP TABLE IF EXISTS classifier_rules;

--bun:split

DROP TABLE IF EXISTS undo_now;

--bun:split

DROP TABLE IF EXISTS undo_rows;

--bun:split

DROP TABLE IF EXISTS undo_steps;

--bun:split

DROP TABLE IF EXISTS tag_not_duplicates;

--bun:split

DROP TABLE IF EXISTS search_due;

--bun:split

DROP TABLE IF EXISTS search;

--bun:split

DROP TABLE IF EXISTS ignored_names;

--bun:split

DROP TABLE IF EXISTS merge_due;

--bun:split

DROP TABLE IF EXISTS duplicate_answers;

--bun:split

DROP TABLE IF EXISTS source_reads;

--bun:split

DROP TABLE IF EXISTS identity_choices;

--bun:split

DROP TABLE IF EXISTS pins;

--bun:split

DROP TABLE IF EXISTS collection_files;

--bun:split

DROP TABLE IF EXISTS collections;

--bun:split

DROP TABLE IF EXISTS saved_views;

--bun:split

DROP TABLE IF EXISTS model_roles;

--bun:split

DROP TABLE IF EXISTS models;

--bun:split

DROP TABLE IF EXISTS settings;

--bun:split

DROP TABLE IF EXISTS sent_log;

--bun:split

DROP TABLE IF EXISTS jobs;

--bun:split

DROP TABLE IF EXISTS review_items;

--bun:split

DROP TABLE IF EXISTS file_tags;

--bun:split

DROP TABLE IF EXISTS aliases;

--bun:split

DROP TABLE IF EXISTS tags;

--bun:split

DROP TABLE IF EXISTS evidence;

--bun:split

DROP TABLE IF EXISTS batch_files;

--bun:split

DROP TABLE IF EXISTS batches;

--bun:split

DROP TABLE IF EXISTS file_sources;

--bun:split

DROP TABLE IF EXISTS sources;

--bun:split

DROP TABLE IF EXISTS origins;

--bun:split

DROP TABLE IF EXISTS files;

--bun:split

DROP TABLE IF EXISTS dirs;
