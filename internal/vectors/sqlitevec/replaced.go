package sqlitevec

// replaced are the migrations of vectors.db and textvectors.db that its baseline,
// 20261201000000_baseline, stands for: a file made before the baseline
// records them, and gets the baseline recorded in their place (ADR 0029).
var replaced = []string{
	"20261123120002", // init
	"20261130120001", // lookalike
	"20261130180001", // lookalike_alike
	"20261201120001", // lookalike_tau
	"20261217120001", // tag_vectors
	"20261218120001", // faces
	"20261231120001", // face_groups
	"20261231120002", // faces_drawn
	"20261231120003", // lookalike_members
}
