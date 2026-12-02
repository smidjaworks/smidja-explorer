package meaning

import "sync"

// RememberedSentences is how many sentence vectors Sentences keeps.
const RememberedSentences = 8

// Sentences keeps the vectors of the last sentences embedded, per model,
// so the same search again (another order, another scope, the counts
// beside it) does not embed again. Safe for concurrent use; the zero value
// is ready.
type Sentences struct {
	mu   sync.Mutex
	kept []sentenceVector // the oldest first
}

type sentenceVector struct {
	model, sentence string
	vector          []float32
}

// Get is the vector kept for a model's sentence, and whether one is.
func (s *Sentences) Get(model, sentence string) ([]float32, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find(model, sentence)
	if i < 0 {
		return nil, false
	}
	v := s.kept[i]
	s.kept = append(append(s.kept[:i:i], s.kept[i+1:]...), v)
	return v.vector, true
}

// Put keeps a model's sentence vector, dropping the one used longest ago
// past RememberedSentences.
func (s *Sentences) Put(model, sentence string, vector []float32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.find(model, sentence); i >= 0 {
		s.kept = append(s.kept[:i:i], s.kept[i+1:]...)
	}
	s.kept = append(s.kept, sentenceVector{model: model, sentence: sentence, vector: vector})
	if over := len(s.kept) - RememberedSentences; over > 0 {
		s.kept = s.kept[over:]
	}
}

func (s *Sentences) find(model, sentence string) int {
	for i, v := range s.kept {
		if v.model == model && v.sentence == sentence {
			return i
		}
	}
	return -1
}
