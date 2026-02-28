package ui

type Mode int

const (
	ModeSelect Mode = iota
	ModeView
)

type DiffType int

const (
	DiffPatch DiffType = iota
	DiffBranch
)

func (d DiffType) String() string {
	if d == DiffPatch {
		return "PATCH"
	}
	return "BRANCH"
}
