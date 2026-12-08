package app

import (
	"errors"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

func TestSetLinksKeepsTheOrderAndRefusesAnAddressNotOfTheWeb(t *testing.T) {
	t.Parallel()
	k := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	tags := NewTagService(k)
	tag, err := tags.Create(string(c.TagGeneral), "rim light")
	must(t, err)
	err = tags.SetLinks(tag.ID, []api.TagLink{{URL: "https://b.example"}, {URL: "file:///C:/secret.txt"}})
	var refused *api.APIError
	if !errors.As(err, &refused) || refused.Reason != api.ReasonTagLinkRefused || refused.Values["url"] != "file:///C:/secret.txt" {
		t.Fatalf("a file address: %v", err)
	}
	must(t, tags.SetLinks(tag.ID, []api.TagLink{{URL: " https://b.example ", Title: "B"}, {URL: "https://a.example"}}))
	list, err := tags.Managed()
	must(t, err)
	i := slices.IndexFunc(list, func(x api.Tag) bool { return x.ID == tag.ID })
	want := []api.TagLink{{URL: "https://b.example", Title: "B"}, {URL: "https://a.example"}}
	if i < 0 || !slices.Equal(list[i].Links, want) {
		t.Errorf("links %+v; want %+v in the owner's order", list, want)
	}
}

func TestHowSuggestedNamesTheWordsOfADescribingTagOnly(t *testing.T) {
	t.Parallel()
	k := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	tags := NewTagService(k)
	rim, err := tags.Create(string(c.TagGeneral), "rim light")
	must(t, err)
	must(t, tags.SetDescription(rim.ID, `An outline of light; "edge light".`))
	how, err := tags.HowSuggested(rim.ID)
	must(t, err)
	if !how.Describes || how.Model != "" || !slices.Equal(how.Phrases, []string{"rim light", "edge light"}) {
		t.Errorf("rim light: %+v", how)
	}
	miku, err := tags.Create(string(c.TagCharacter), "miku")
	must(t, err)
	if how, err := tags.HowSuggested(miku.ID); err != nil || how.Describes {
		t.Errorf("a character: %+v, %v", how, err)
	}
}
