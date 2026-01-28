package models

type ScanSettings struct {
	RepositoryPath  string
	OutputStyle     string
	ArrangeBy       string
	VersionRef      string
	AllowExt        string
	AllowLang       string
	SkipPatterns    []string
	KeepPatterns    []string
	TrackCommitters bool
	Format          string
	OrderBy         string
	Revision        string
	CodebasePath    string
	AllowExtensions []string
	AllowLanguages  []string
}

type AuthorStats struct {
	AuthorName string
	CodeLines  int
	EditCount  int
	FileCount  int
	Changesets map[string]int
}

type AuthorCollection map[string]AuthorStats

type LangSpec struct {
	LangType     string   `json:"type"`
	LangName     string   `json:"name"`
	FileSuffixes []string `json:"extensions"`
}
