package tagalike

import (
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

func TestAPersonAndAnArtistOfOneNameAreNoPair(t *testing.T) {
	tags := vocab([2]string{"kaya", string(c.TagPerson)}, [2]string{"Kaya", string(c.TagArtist)}, [2]string{"kaya", char})
	want := []Pair{{A: 1, B: 3, Reason: Kind, Across: true}, {A: 2, B: 3, Reason: Kind, Across: true}}
	if got := Pairs(tags, nil, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestAnAliasAcrossKindsIsNoPair(t *testing.T) {
	tags := vocab([2]string{"Shenhe", char}, [2]string{"xyz", string(c.TagArtist)}, [2]string{"shenhe genshin", char})
	aliases := []c.Alias{{Text: "xyz", Tag: 1}, {Text: "shenhe genshin", Tag: 1}}
	want := []Pair{{A: 3, B: 1, Reason: Alias}}
	if got := Pairs(tags, aliases, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want only the alias of one kind %+v", got, want)
	}
}

// Plan 4c: an older general or meta tag ai-generated is the same name as
// the medium AI-generated in another kind, so the tag manager offers to
// fold it into the medium; written another way, it is still listed.
func TestAnOlderAiGeneratedTagPairsWithTheMedium(t *testing.T) {
	tags := vocab(
		[2]string{"AI-generated", string(c.TagMedium)}, [2]string{"ai-generated", string(c.TagGeneral)},
		[2]string{"ai_generated", string(c.TagMeta)},
	)
	want := []Pair{
		{A: 1, B: 3, Reason: Alike, Across: true},
		{A: 2, B: 3, Reason: Alike, Across: true},
		{A: 1, B: 2, Reason: Kind, Across: true},
	}
	if got := Pairs(tags, nil, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
