package sim

import "math"

type Vec struct{ X, Y float64 }

func (a Vec) Add(b Vec) Vec           { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec           { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Scale(k float64) Vec     { return Vec{a.X * k, a.Y * k} }
func (a Vec) Dot(b Vec) float64       { return a.X*b.X + a.Y*b.Y }
func (a Vec) Len() float64            { return math.Hypot(a.X, a.Y) }
func (a Vec) RightPerpendicular() Vec { return Vec{a.Y, -a.X} }
