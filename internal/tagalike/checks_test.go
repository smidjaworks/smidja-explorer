package tagalike

import (
	"reflect"
	"testing"
	"time"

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

func TestOtherNamesToCheck(t *testing.T) {
	tags := vocab(
		[2]string{"Shenhe", char}, [2]string{"xyz", string(c.TagArtist)}, [2]string{"Genshin Impact", string(c.TagSeries)},
		[2]string{"Kaya", string(c.TagPerson)}, [2]string{"cosplay", string(c.TagSubject)},
	)
	checked := time.Unix(100, 0)
	aliases := []c.Alias{
		{Text: "abc", Tag: 1},                         // made before 0049, stated as an artist: legacy
		{Text: "def", Tag: 1, Origin: c.AliasReview},  // stated as an artist
		{Text: "xyz", Tag: 3, Origin: c.AliasManual},  // the artist's name
		{Text: "申鶴", Tag: 1, Origin: c.AliasManual},   // a correct other name
		{Text: "kaya", Tag: 2, Origin: c.AliasManual}, // the person's name on an artist: expected
		{Text: "kaya cos", Tag: 4},                    // an account on a person: expected
		{Text: "genshin daily", Tag: 3},               // an account on a series
		{Text: "cosplay photo", Tag: 5},               // stated general: the same family
		{Text: "ghi", Tag: 1, CheckedAt: checked},     // kept at 10, now 15
		{Text: "jkl", Tag: 1, CheckedAt: checked},     // kept at 10, now 20
		{Text: "mno", Tag: 99},                        // of no tag
	}
	census := map[string][]c.NameKind{
		"abc":           {{Key: "abc", Kind: c.TagArtist, Files: 34}},
		"def":           {{Key: "def", Kind: c.TagCharacter, Files: 3}, {Key: "def", Kind: c.TagArtist, Files: 2}},
		"cosplay photo": {{Key: "cosplay photo", Kind: c.TagGeneral, Files: 9}},
		"ghi":           {{Key: "ghi", Kind: c.TagArtist, Files: 15}},
		"jkl":           {{Key: "jkl", Kind: c.TagArtist, Files: 20}},
	}
	got := Checks(CheckInput{
		Tags: tags, Aliases: aliases, Census: census,
		Accounts: map[string]bool{"kaya cos": true, "genshin daily": true},
		Kept:     map[string]int{"ghi": 10, "jkl": 10},
	})
	want := []Check{
		{Alias: aliases[0], Reason: CheckLegacy, Count: 34, Kind: c.TagArtist},
		{Alias: aliases[1], Reason: CheckStatedKind, Count: 2, Kind: c.TagArtist},
		{Alias: aliases[9], Reason: CheckLegacy, Count: 20, Kind: c.TagArtist},
		{Alias: aliases[6], Reason: CheckSiteAccount, Kind: c.TagArtist},
		{Alias: aliases[2], Reason: CheckOtherKindName, Kind: c.TagArtist, Other: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestKindFamilies(t *testing.T) {
	for _, tc := range []struct {
		stated, kind c.TagType
		same, fits   bool
	}{
		{c.TagArtist, c.TagArtist, true, true},
		{c.TagGeneral, c.TagSubject, true, true},
		{c.TagMeta, c.TagMedium, true, true},
		{c.TagArtist, c.TagCharacter, false, false},
		{c.TagGeneral, c.TagCharacter, false, false},
		{c.TagPerson, c.TagArtist, false, true},
	} {
		if SameFamily(tc.stated, tc.kind) != tc.same || Fits(tc.stated, tc.kind) != tc.fits {
			t.Errorf("%s as %s: same %v, fits %v", tc.stated, tc.kind, SameFamily(tc.stated, tc.kind), Fits(tc.stated, tc.kind))
		}
	}
}
