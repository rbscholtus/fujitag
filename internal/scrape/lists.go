package scrape

import _ "embed" // for the default lists

// The starting contents of the user's article lists. "fujitag scrape" writes
// them to the data folder if they aren't there; they are never used directly.
var (
	//go:embed extra-urls.txt
	DefaultExtras string
	//go:embed skip-urls.txt
	DefaultSkip string
)
