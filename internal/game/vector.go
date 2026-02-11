package game

import "math/rand"

type Vector struct {
	X, Y float32
}

func (v Vector) Add(other Vector) Vector {
	return Vector{X: v.X + other.X, Y: v.Y + other.Y}
}

func (v Vector) Sub(other Vector) Vector {
	return Vector{X: v.X - other.X, Y: v.Y - other.Y}
}

func (v Vector) Mult(scalar float32) Vector {
	return Vector{X: v.X * scalar, Y: v.Y * scalar}
}

func (v Vector) Div(scalar float32) Vector {
	return Vector{X: v.X / scalar, Y: v.Y / scalar}
}

func Zero() Vector {
	return Vector{}
}

func RandomInRange(min, max float32) float32 {
	return min + (max-min)*float32(rand.Float64())
}

func RandomVector(min, max float32) Vector {
	return Vector{
		X: RandomInRange(min, max),
		Y: RandomInRange(min, max),
	}
}
