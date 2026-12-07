package counts

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/setting"
	"reflib/internal/conv"
	"reflib/internal/sites"

	c "reflib/internal/contracts"
)

// What the counts read that others write or keep: the names waiting for
// the census, which the census stores, and the sites as the UI gets them.

// SettingWaiting holds how many general names the last census found
// under the gate: review's "waiting" count. The census writes it.
const SettingWaiting = "census.waiting"

// WaitingNames is how many general names the last census found under the
// gate; 0 before any.
func WaitingNames(ctx context.Context, lib c.SettingsStore) (int, error) {
	return setting.ReadOr(ctx, lib, SettingWaiting, 0)
}

// SiteCounts is the sites with files as the UI gets them: in the list's
// order, then the files with none found.
func SiteCounts(counts []c.SiteCount) []api.SiteCount {
	bySite := conv.Keyed(counts, func(sc c.SiteCount) string { return sc.Site })
	out := []api.SiteCount{}
	for _, site := range sites.All() {
		if n := bySite[site.ID].Files; n > 0 {
			out = append(out, api.SiteCount{Site: site.ID, Name: site.Name, Files: n})
		}
	}
	if n := bySite[""].Files; n > 0 {
		out = append(out, api.SiteCount{Site: api.SiteUnknown, Files: n})
	}
	return out
}
