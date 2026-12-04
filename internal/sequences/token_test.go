package sequences

import (
	"testing"

	c "reflib/internal/contracts"
)

func TestStepOfReadsTheEndOfAName(t *testing.T) {
	for _, tc := range []struct {
		name string
		want Token
		ok   bool
	}{
		{"knight_01.png", Token{Stem: "knight", Key: "knight", Number: 1, HasNumber: true}, true},
		{"Knight (2).jpg", Token{Stem: "Knight", Key: "knight", Number: 2, HasNumber: true, Paren: true}, true},
		{"knight-v3.png", Token{Stem: "knight", Key: "knight", Number: 3, HasNumber: true}, true},
		{"knight_step2.png", Token{Stem: "knight", Key: "knight", Number: 2, HasNumber: true}, true},
		{"123456789_p0.png", Token{Stem: "123456789", Key: "123456789", Number: 0, HasNumber: true}, true},
		{"knight_final.png", Token{Stem: "knight", Key: "knight", Role: c.RoleFinal, Rank: rankFinal}, true},
		{"knight lineart.png", Token{Stem: "knight", Key: "knight", Role: c.RoleLines, Rank: rankLines}, true},
		{"knight_wip_2.png", Token{Stem: "knight", Key: "knight", Number: 2, HasNumber: true, Rank: rankWIP}, true},
		{"knight_Rough.png", Token{Stem: "knight", Key: "knight", Role: c.RoleSketch, Rank: rankSketch}, true},
		{"knight.png", Token{}, false},
		{"knight_cape.png", Token{}, false},
		{"_01.png", Token{}, false},
		{"final.png", Token{}, false},
	} {
		got, ok := StepOf(tc.name)
		if ok != tc.ok || got != tc.want {
			t.Errorf("%s: %+v %v; want %+v %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}
