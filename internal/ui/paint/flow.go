package paint

import (
	"remarkablepro-common/ui/atlas"
)

// ways draws buttons between the arrows to the things before and after, as every atlas's
// Stepped does, for a thing that may have no article: then the sources stand in its place.
func (s *sheet) ways(of []atlas.Button, read bool, says string) {
	if read {
		s.Stepped(of, says)
		return
	}
	of = append(of, atlas.Button{Label: aboutFigures, Act: atlas.Behind})
	earlier, later, strip := s.g.Stepped(len(of))
	s.Arrow(earlier, -1, true, atlas.Move, -1)
	s.Arrow(later, 1, true, atlas.Move, 1)
	s.Pressed(strip, of...)
}
