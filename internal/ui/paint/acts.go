package paint

import "remarkablepro-common/ui/atlas"

// Where the acts of each subject's own pages start; they are beside those pages.
const (
	CheesesActs = atlas.Own + atlas.Each*iota
	WorldActs
	MakingActs
	MicrobesActs
	HistoryActs
	TastingsActs
	CompareActs // those side by side, the ranking and the cheese of the day
)
