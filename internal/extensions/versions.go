package extensions

const (
	// Protocol is the version of the core protocol the app speaks.
	Protocol = 1
	// Profile is the version of the explorer profile the app follows.
	Profile = 1
	// AppID is the app's ID in the smidja family: a manifest's app, the
	// envelope's app.id.
	AppID = "explorer"
	// English is the language every text has, the fallback of the others.
	English = "en"
)

// Languages are the profile's languages, English first: a manifest's texts
// are resolved to these, from locales/<language>.json.
var Languages = []string{English, "cs"}

// Highest is the highest version both ours and theirs list; ok is false
// when they share none, and the extension is refused.
func Highest(ours, theirs []int) (version int, ok bool) {
	for _, o := range ours {
		for _, t := range theirs {
			if o == t && o > version {
				version, ok = o, true
			}
		}
	}
	return version, ok
}
