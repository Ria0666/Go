package models

type CommitSet map[string]int

func (as *AuthorStats) CalculateCommitCount() int {
	return len(as.Changesets)
}
