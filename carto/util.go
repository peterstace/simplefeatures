package carto

import (
	"math"

	"github.com/peterstace/simplefeatures/geom"
)

// This file contains utility functions that make projection formulas terser.
// While terse code is usually _harder_ to read, the opposite is true for
// mathematical formulas.

func dtor(d float64) float64 {
	return d * π / 180
}

func rtod(r float64) float64 {
	return r * 180 / π
}

func rtodxy(λ, φ float64) geom.XY {
	return geom.XY{X: rtod(λ), Y: rtod(φ)}
}

const (
	π = math.Pi
)

func sqrt(x float64) float64 {
	return math.Sqrt(x)
}

func tan(x float64) float64 {
	return math.Tan(x)
}

func ln(x float64) float64 {
	return math.Log(x)
}

func sin(x float64) float64 {
	return math.Sin(x)
}

func cos(x float64) float64 {
	return math.Cos(x)
}

func atan(x float64) float64 {
	return math.Atan(x)
}

func atan2(y, x float64) float64 {
	return math.Atan2(y, x)
}

// asin is math.Asin, except that rounding errors that move x just outside of
// [-1, 1] don't cause a NaN result.
func asin(x float64) float64 {
	if abs := math.Abs(x); abs > 1 && abs < 1+1e-12 {
		x = sign(x)
	}
	return math.Asin(x)
}

func exp(x float64) float64 {
	return math.Exp(x)
}

func pow(x, y float64) float64 {
	return math.Pow(x, y)
}

func sign(x float64) float64 {
	return math.Copysign(1, x)
}

func sec(x float64) float64 {
	return 1 / cos(x)
}

func cot(x float64) float64 {
	return 1 / tan(x)
}

func sq(x float64) float64 {
	return x * x
}

// coneAngle returns the angle of (x, y) around the apex of a conic projection,
// which is at (0, ρ0). The cone constant is n. The angle is undefined at the
// apex, so 0 (the central meridian) is used for points that only differ from
// it by rounding errors.
func coneAngle(n, x, y, ρ0, radius float64) float64 {
	// Only y includes the offset ρ0, which can be enormous when the
	// origin is near the opposite pole. Scale the x tolerance by the
	// sphere radius instead, so a distinct point keeps its longitude.
	if math.Abs(x) <= 1e-12*radius && math.Abs(ρ0-y) <= 1e-12*math.Abs(ρ0) {
		return 0
	}
	return atan2(sign(n)*x, sign(n)*(ρ0-y))
}
