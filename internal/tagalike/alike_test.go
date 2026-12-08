package tagalike

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// vocab makes tags with IDs from 1, in order, each "name/kind".
func vocab(specs ...[2]string) []c.Tag {
	out := make([]c.Tag, len(specs))
	for i, s := range specs {
		out[i] = c.Tag{ID: c.TagID(i + 1), Name: s[0], Type: c.TagType(s[1])}
	}
	return out
}

const (
	gen  = string(c.TagGeneral)
	char = string(c.TagCharacter)
)

func TestTheSameNameOnceFolded(t *testing.T) {
	tags := vocab(
		[2]string{"hatsune_miku", char}, [2]string{"Hatsune Miku", gen}, [2]string{"hatsune-miku", char},
		[2]string{"ｌｏｎｇｈａｉｒ", gen}, [2]string{"long hair", gen},
	)
	want := []Pair{
		{A: 1, B: 3, Reason: Alike},
		{A: 2, B: 3, Reason: Alike, Across: true},
		{A: 4, B: 5, Reason: Alike},
		{A: 1, B: 2, Reason: Kind, Across: true}, // the same name once '_' is a space, in two kinds
	}
	if got := Pairs(tags, nil, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestTheSameNameInTwoKindsIsAlwaysListed(t *testing.T) {
	tags := vocab([2]string{"fate", gen}, [2]string{"Fate", string(c.TagSeries)}, [2]string{"rem", char}, [2]string{"rem", gen})
	want := []Pair{{A: 1, B: 2, Reason: Kind, Across: true}, {A: 3, B: 4, Reason: Kind, Across: true}}
	if got := Pairs(tags, nil, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v; short names count too", got, want)
	}
}

func TestANameThatIsAnotherTagsAlias(t *testing.T) {
	tags := vocab([2]string{"back view", gen}, [2]string{"from behind", gen}, [2]string{"raiden shogun", char}, [2]string{"Ei", char})
	aliases := []c.Alias{{Text: "from behind", Tag: 1}, {Text: "ei", Tag: 3}, {Text: "nobody", Tag: 3}, {Text: "back view", Tag: 99}}
	want := []Pair{{A: 2, B: 1, Reason: Alias}, {A: 4, B: 3, Reason: Alias}}
	if got := Pairs(tags, aliases, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestOneEditApartForLongNames(t *testing.T) {
	tags := vocab(
		[2]string{"aemeath", char}, [2]string{"aemeth", char}, // a letter taken out
		[2]string{"greg rutkowski", "artist"}, [2]string{"greg rutkowsky", "artist"}, // a letter changed
		[2]string{"armour", gen}, [2]string{"armor", gen}, // armor has 5 letters: not alike
		[2]string{"sword", gen}, [2]string{"swords", gen}, // sword has 5
		[2]string{"swordss", gen}, // one put in after "swords", both 6 or more
	)
	want := []Pair{{A: 1, B: 2, Reason: Alike}, {A: 3, B: 4, Reason: Alike}, {A: 8, B: 9, Reason: Alike}}
	if got := Pairs(tags, nil, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNamesNotAlikeAreNotPaired(t *testing.T) {
	tags := vocab(
		[2]string{"portrait", gen}, [2]string{"portrayal study", gen}, [2]string{"landscape", gen},
		[2]string{"abcdef", gen}, [2]string{"badcfe", gen}, // the same letters, swapped: more than one edit
		[2]string{"abcdef", char + "x"},                         // the same name in two kinds, listed
		[2]string{"rim lite", gen}, [2]string{"rim light", gen}, // three edits apart
		[2]string{"初音ミク", char}, [2]string{"初音未来", char},
	)
	want := []Pair{{A: 4, B: 6, Reason: Kind, Across: true}}
	if got := Pairs(tags, nil, nil); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want only %+v", got, want)
	}
}

func TestPairsAnsweredNotTheSameAreLeftOut(t *testing.T) {
	tags := vocab([2]string{"aemeath", char}, [2]string{"aemeth", char}, [2]string{"aemeath", gen})
	got := Pairs(tags, nil, []c.TagPair{{A: 2, B: 1}, c.NewTagPair(3, 1)})
	if want := []Pair{{A: 2, B: 3, Reason: Alike, Across: true}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// Tens of thousands of tags take far less than an all-pairs loop would.
func TestManyTagsAreQuick(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped with -short: a timing on 40,000 tags, run by test:full")
	}
	const n = 40000
	tags := make([]c.Tag, n)
	for i := range tags {
		tags[i] = c.Tag{ID: c.TagID(i + 1), Name: fmt.Sprintf("tag word %05d x", i*7), Type: c.TagGeneral}
	}
	start := time.Now()
	got := Pairs(tags, nil, nil)
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("took %v", took)
	}
	if len(got) == 0 {
		t.Error("no pair among names one digit apart")
	}
}
