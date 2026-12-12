package app

import (
	"reflib/internal/api"
)

// descriptionsViews are the views of the Descriptions tab's list (board
// 239). The first is how the tab opens the first time; after that it opens
// as it was left, also after a restart.
var descriptionsViews = []string{api.DescriptionsCards, api.DescriptionsLines}

const keyDescriptionsView = "descriptionsView"

// SaveDescriptionsView stores the view of the Descriptions tab, which comes
// back in Settings.DescriptionsView. It has a call of its own like the grid
// spacing, so Set never writes an older one; a view not offered is refused.
func (s *SettingsService) SaveDescriptionsView(view string) error {
	return s.saveOffered(keyDescriptionsView, view, descriptionsViews,
		fail(api.APIInvalid, api.ReasonDescriptionsView, "The Descriptions tab does not offer this view",
			map[string]string{"view": view}))
}
