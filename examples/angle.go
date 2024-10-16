package main

import (
	fmt "fmt"
	mat "math"
)

/********************************* Package.go *********************************/

// Types

/*
Units is a constrained type representing the possible units for an angle.
*/
type Units uint8

const (
	Degrees Units = iota
	Radians
	Gradians
)

// Aspects

/*
Angular is an aspect interface that defines a set of method signatures that
must be supported by each instance of an angular concrete class.
*/
type Angular interface {
	// Methods
	AsNormalized() AngleLike
	InUnits(units Units) AngleLike
}

/*
Continuous is an aspect interface that defines the set of method signatures
that must be supported by each instance of a continuous concrete class.
*/
type Continuous interface {
	// Methods
	AsFloat() float64
	IsZero() bool
}

// Classes

/*
AngleClassLike is a class interface that defines the set of class constants,
constructors and functions that must be supported by each angle-like concrete
class.
*/
type AngleClassLike interface {
	// Constants
	Pi() AngleLike
	Tau() AngleLike

	// Constructors
	MakeFromFloat(value float64) AngleLike
	MakeFromString(value string) AngleLike

	// Functions
	Sine(angle AngleLike) float64
	Cosine(angle AngleLike) float64
	Tangent(angle AngleLike) float64
}

// Instances

/*
AngleLike is an instance interface that defines the complete set of attributes,
abstractions and methods that must be supported by each instance of a concrete
angle-like class.
*/
type AngleLike interface {
	// Attributes
	GetClass() AngleClassLike

	// Abstractions
	Angular
	Continuous
}

/********************************** angle.go **********************************/

// CLASS ACCESS

// Reference

var angleClass = &angleClass_{
	pi_:  angle_(mat.Pi),
	tau_: angle_(2.0 * mat.Pi),
}

// Function

func Angle() AngleClassLike {
	return angleClass
}

// CLASS METHODS

// Target

type angleClass_ struct {
	pi_  AngleLike
	tau_ AngleLike
}

// Constants

func (c *angleClass_) Pi() AngleLike {
	return c.pi_
}

func (c *angleClass_) Tau() AngleLike {
	return c.tau_
}

// Constructors

func (c *angleClass_) MakeFromFloat(float float64) AngleLike {
	return angle_(float)
}

func (c *angleClass_) MakeFromString(string_ string) AngleLike {
	var angle AngleLike
	switch string_ {
	case "pi", "π":
		angle = c.pi_
	case "tau", "τ":
		angle = c.tau_
	default:
		var message = fmt.Sprintf(
			"Attempted to construct an angle from an invalid string: %v",
			string_,
		)
		panic(message)
	}
	return angle
}

// Functions

func (c *angleClass_) Sine(angle AngleLike) float64 {
	return mat.Sin(angle.AsFloat())
}

func (c *angleClass_) Cosine(angle AngleLike) float64 {
	return mat.Cos(angle.AsFloat())
}

func (c *angleClass_) Tangent(angle AngleLike) float64 {
	return mat.Tan(angle.AsFloat())
}

// INSTANCE METHODS

// Target

type angle_ float64

// Attributes

func (v angle_) GetClass() AngleClassLike {
	return Angle()
}

// Angular

func (v angle_) AsNormalized() AngleLike {
	var angle = v.normalize(float64(v))
	return angle_(angle)
}

func (v angle_) InUnits(units Units) AngleLike {
	var total float64
	var base = Angle().Tau().AsFloat()
	switch units {
	case Degrees:
		total = 360.0
	case Radians:
		total = base
	case Gradians:
		total = 400.0
	default:
		panic("Unknown units for an angle.")
	}
	var angle = total * float64(v) / base
	return angle_(angle)
}

// Continuous

func (v angle_) AsFloat() float64 {
	return float64(v)
}

func (v angle_) IsZero() bool {
	return v == 0
}

// Private

func (v angle_) normalize(angle float64) float64 {
	var tau = 2.0 * mat.Pi
	if angle <= -tau || angle >= tau {
		// Normalize the angle to the range (-τ..τ).
		angle = mat.Remainder(angle, tau)
	}
	if angle == -0 {
		// This is annoying so fix it.
		angle = 0
	}
	if angle < 0.0 {
		// Normalize the angle to the range [0..τ).
		angle = angle + tau
	}
	return angle
}

/******************************************************************************/

// USAGE EXAMPLE

func main() {
	// Retrieve the angle class.
	var Angle = Angle()

	// Retrieve a class constant.
	var pi = Angle.Pi()

	// Call a class constructor.
	var angle = Angle.MakeFromFloat(-1.23)

	// Call some class functions.
	var sineOfAngle = Angle.Sine(angle)
	var cosineOfPi = Angle.Cosine(pi)

	// Call some instance methods.
	var normalized = angle.AsNormalized()
	var degrees = angle.InUnits(Degrees)
	var radians = angle.InUnits(Radians)

	// Print out the results.
	fmt.Printf("normalized angle: %v\n", normalized)
	fmt.Printf("angle in degrees: %v\n", degrees)
	fmt.Printf("angle in radians: %v\n", radians)
	fmt.Printf("sine of angle: %v\n", sineOfAngle)
	fmt.Printf("cosine of pi: %v\n", cosineOfPi)
}
