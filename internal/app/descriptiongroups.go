package app

import (
	"context"
	"unicode/utf8"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/lookalike"

	c "reflib/internal/contracts"
)

// The description groups on the Descriptions tab (ADR 0080, board 241): a
// page of them as the look-alikes' side lists them, each named by its
// medoid's description, and Tighter and Looser. The groups are made by
// Core.DescriptionGroups; a query's Group keeps a group's files in the
// tab's list (descriptionlist.go).

// groupTextMax is how many characters of a medoid's description name its
// group.
const groupTextMax = 160

// errDescriptionGroup refuses a group that is no longer there: the groups
// were made again.
func errDescriptionGroup() error {
	return apierr.New(api.APINotFound, api.ReasonLookalikeGroup, "This group is no longer there", nil)
}

// noTextModel refuses the groups without a text model.
func noTextModel() error {
	return apierr.New(api.APIUnavailable, api.ReasonNoTextModel, "No text model is in use", nil)
}

// Groups is a page of the description groups, each with its medoid's
// description.
func (s *DescriptionsService) Groups(ctx context.Context, order string, offset, limit int) (api.DescriptionGroupPage, error) {
	k := s.core
	if k.DescriptionGroups == nil {
		return api.DescriptionGroupPage{}, noTextModel()
	}
	page, err := k.DescriptionGroups.Page(ctx, order, offset, limit)
	if err != nil {
		return api.DescriptionGroupPage{}, err
	}
	out := api.DescriptionGroupPage{Page: page, Texts: make([]string, len(page.Groups))}
	medoids := conv.Map(page.Groups, func(g api.LookalikeGroup) c.FileID { return c.FileID(g.ID) })
	shown, err := k.readShown(ctx, medoids, k.captionerID())
	if err != nil {
		return api.DescriptionGroupPage{}, storeError(err, errNotBuilt())
	}
	for i, f := range medoids {
		out.Texts[i] = cutText(oneLine(shown.of(f).Text), groupTextMax)
	}
	return out, nil
}

// cutText is text cut to at most n characters, at a word where one is near.
func cutText(text string, n int) string {
	if utf8.RuneCountInString(text) <= n {
		return text
	}
	r := []rune(text)[:n]
	for i := len(r) - 1; i > n*3/4; i-- {
		if r[i] == ' ' {
			return string(r[:i]) + "…"
		}
	}
	return string(r) + "…"
}

// GroupsTighter moves τ up a step and makes the groups again.
func (s *DescriptionsService) GroupsTighter() (float64, error) {
	return s.moveGroups(lookalike.Tighter)
}

// GroupsLooser moves τ down a step and makes the groups again.
func (s *DescriptionsService) GroupsLooser() (float64, error) { return s.moveGroups(lookalike.Looser) }

func (s *DescriptionsService) moveGroups(move func(float32) float32) (float64, error) {
	if s.core.DescriptionGroups == nil {
		return 0, noTextModel()
	}
	return s.core.DescriptionGroups.Move(move)
}
