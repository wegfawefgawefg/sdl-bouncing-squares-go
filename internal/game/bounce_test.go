package game

import "testing"

func TestBounceClampsAndFlips(t *testing.T) {
	g := &Game{
		WorldDims: Vector{X: 10, Y: 10},
		Entities: []Entity{
			{Pos: Vector{X: -1, Y: -2}, Vel: Vector{X: -3, Y: -4}},
			{Pos: Vector{X: 20, Y: 30}, Vel: Vector{X: 5, Y: 6}},
		},
	}

	g.Bounce()

	// Left/top clamp.
	if g.Entities[0].Pos.X != 0 || g.Entities[0].Vel.X != 3 {
		t.Fatalf("left bounce: pos=%+v vel=%+v", g.Entities[0].Pos, g.Entities[0].Vel)
	}
	if g.Entities[0].Pos.Y != 0 || g.Entities[0].Vel.Y != 4 {
		t.Fatalf("top bounce: pos=%+v vel=%+v", g.Entities[0].Pos, g.Entities[0].Vel)
	}

	// Right/bottom clamp. EntitySize is 2, so max is 8.
	if g.Entities[1].Pos.X != g.WorldDims.X-EntitySize || g.Entities[1].Vel.X != -5 {
		t.Fatalf("right bounce: pos=%+v vel=%+v", g.Entities[1].Pos, g.Entities[1].Vel)
	}
	if g.Entities[1].Pos.Y != g.WorldDims.Y-EntitySize || g.Entities[1].Vel.Y != -6 {
		t.Fatalf("bottom bounce: pos=%+v vel=%+v", g.Entities[1].Pos, g.Entities[1].Vel)
	}
}
