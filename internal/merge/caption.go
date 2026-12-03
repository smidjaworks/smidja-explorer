package merge

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// The tags matched against a file's description (ADR 0036, board 111): a
// row of the text model's vectors, of which the best CaptionMatchTop
// count, and a row of the tags whose words the description has. Both are
// rank 6 at the producer's trust, and each entry counts only while the
// tag's description is the one it was matched against.

// captionTags are a caption_match row's tags.
func captionTags(e c.Evidence) []observation {
	var ts c.TagScores
	if json.Unmarshal(e.Payload, &ts) != nil || len(ts.Scores) != len(ts.Tags) || len(ts.Descs) != len(ts.Tags) {
		return nil
	}
	from := FromWords
	order := make([]int, 0, len(ts.Tags))
	for i := range ts.Tags {
		if ts.Scores[i] > 0 {
			order = append(order, i)
		}
	}
	if strings.HasPrefix(e.Model, c.CaptionMatchVectors) {
		from = FromReadsLike
		slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(ts.Scores[b], ts.Scores[a]) })
		order = order[:min(len(order), c.CaptionMatchTop)]
	}
	p := trusts[c.ProducerCaptionMatch].p
	out := make([]observation, 0, len(order))
	for _, i := range order {
		score := float64(ts.Scores[i]) / 1000
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, Model: e.Model, From: from, P: p * score, Raw: score},
			tag:   ts.Tags[i], desc: ts.Descs[i], checked: true,
		})
	}
	return out
}
