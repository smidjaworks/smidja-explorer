package contracts

// Where an incoming name came from and how its kind was guessed (ADR 0049
// §5, §9): codes the merge keeps with a new name and Review names in words.

// NameFrom is where in its source a name was.
type NameFrom string

const (
	FromArtistField NameFrom = "artist_field" // a sidecar's artist, author, creator or user field
	FromPersonField NameFrom = "person_field" // a sidecar's cosplayer, model, person, people or performer field
	FromAccount     NameFrom = "account"      // a site's account, in the page address or the record
	FromNameArtist  NameFrom = "name_artist"  // the artist part of a file name: Danbooru's drawn_by, DeviantArt's _by_
	FromSidecarTag  NameFrom = "tag"          // a sidecar's tag list, with or without a namespace
	FromCreator     NameFrom = "creator"      // the XMP, IPTC or EXIF creator
	FromPersonShown NameFrom = "person_shown" // the IPTC Extension's person shown
)

// KindRule is the rule a bare name's kind was guessed by, in the order the
// rules are tried (ADR 0049 §5).
type KindRule string

const (
	RuleSameFileArtist KindRule = "same_file_artist" // 1: an artist stated on the same file
	RuleOneKind        KindRule = "one_kind"         // 2: known in one kind only
	RuleCensus         KindRule = "census"           // 3: stated as one kind on 3 files or more elsewhere
	RuleNameSeries     KindRule = "name_series"      // 4: "name (series)" with a known series
	RuleAccount        KindRule = "account"          // 5: a site's account with no role
	RuleTagger         KindRule = "tagger"           // 6: a tagger's label of a kind
	RuleGeneral        KindRule = "general"          // 7: none of the others
)
