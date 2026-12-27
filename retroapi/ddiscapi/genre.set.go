package ddiscapi

import (
	"slices"

	"github.com/retrovibed/retrovibed/retroapi/uuidx"
)

// GenreSet is a set of genres stored in a uuid, it is a bloom filter of 128 bits. a genre is already a md5, so the
// low 7 bits of each of its first 8 bytes are the 8 bits it sets: bit n is bit (n % 8) of byte (n / 8).
// The layout is persisted and mirrored by console/lib/lucene/genre.set.dart, it must never change.
//
// a genre in the set is always found. sets of up to 3 genres never report a genre they do not contain, with more
// genres it is possible but rare.
type GenreSet uuidx.UUID

func NewGenreSet(genres ...Genre) (s GenreSet) {
	for _, g := range genres {
		for _, b := range uuidx.FromStringOrNil(string(g)).Bytes()[:8] {
			n := b & 0x7f
			s[n/8] |= 1 << (n % 8)
		}
	}

	return s
}

func (t GenreSet) Contains(g Genre) bool {
	for i, b := range NewGenreSet(g) {
		if t[i]&b != b {
			return false
		}
	}

	return true
}

// Genres lists the known genres in the set.
func (t GenreSet) Genres() (found []Genre) {
	for _, g := range slices.Concat(GenresAudio, GenresVideo) {
		if t.Contains(g) && !slices.Contains(found, g) {
			found = append(found, g)
		}
	}

	return found
}

// String formats the set as a uuid, the empty set is the nil uuid.
func (t GenreSet) String() string {
	return uuidx.UUID(t).String()
}
