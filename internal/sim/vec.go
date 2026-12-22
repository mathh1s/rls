package sim

import "math"

type Vec struct{ X, Y float64 }

func (a Vec) Add(b Vec) Vec           { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec           { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Scale(k float64) Vec     { return Vec{a.X * k, a.Y * k} }
func (a Vec) Dot(b Vec) float64       { return a.X*b.X + a.Y*b.Y }
func (a Vec) Len() float64            { return math.Hypot(a.X, a.Y) }
func (a Vec) RightPerpendicular() Vec { return Vec{a.Y, -a.X} }
func (a Vec) LeftPerpendicular() Vec  { return Vec{-a.Y, a.X} }
func (a Vec) Cross(b Vec) float64     { return a.X*b.Y - a.Y*b.X }

func (a Vec) Normalized() Vec {
	if length := a.Len(); length > 0 {
		return a.Scale(1 / length)
	}
	return Vec{}
}

func direction(angle float64) Vec { return Vec{math.Cos(angle), math.Sin(angle)} }

func approach(value, target, step float64) float64 {
	return value + min(max(target-value, -step), step)
}
