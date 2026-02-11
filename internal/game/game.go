package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const EntitySize float32 = 2

type Game struct {
	WorldDims Vector
	Entities  []Entity
}

func New(worldWidth, worldHeight float32) *Game {
	return &Game{
		WorldDims: Vector{X: worldWidth, Y: worldHeight},
	}
}

func (g *Game) Init(numEntities int) {
	g.Entities = make([]Entity, 0, numEntities)
	for i := 0; i < numEntities; i++ {
		g.Entities = append(g.Entities, Entity{
			Pos: Vector{
				X: RandomInRange(0, g.WorldDims.X),
				Y: RandomInRange(0, g.WorldDims.Y),
			},
			Vel: RandomVector(-1, 1),
		})
	}
}

func (g *Game) StepEntities() {
	for i := range g.Entities {
		e := &g.Entities[i]
		e.Pos = e.Pos.Add(e.Vel)
	}
}

func (g *Game) Bounce() {
	for i := range g.Entities {
		e := &g.Entities[i]
		if e.Pos.X < 0 {
			e.Vel.X = -e.Vel.X
			e.Pos.X = 0
		}
		if (e.Pos.X + EntitySize) > g.WorldDims.X {
			e.Vel.X = -e.Vel.X
			e.Pos.X = g.WorldDims.X - EntitySize
		}

		if e.Pos.Y < 0 {
			e.Vel.Y = -e.Vel.Y
			e.Pos.Y = 0
		}
		if (e.Pos.Y + EntitySize) > g.WorldDims.Y {
			e.Vel.Y = -e.Vel.Y
			e.Pos.Y = g.WorldDims.Y - EntitySize
		}
	}
}

func (g *Game) HandleInputs() error {
	if ebiten.IsKeyPressed(ebiten.KeyQ) || ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	return nil
}

// Ebiten entrypoints.

func (g *Game) Update() error {
	if err := g.HandleInputs(); err != nil {
		return err
	}
	g.StepEntities()
	g.Bounce()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.DrawEntities(screen)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("TPS: %0.2f", ebiten.ActualTPS()), 51, 51)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return int(g.WorldDims.X), int(g.WorldDims.Y)
}

func (g *Game) DrawEntities(screen *ebiten.Image) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, e := range g.Entities {
		vector.DrawFilledRect(screen, e.Pos.X, e.Pos.Y, EntitySize, EntitySize, white, false)
	}
}
