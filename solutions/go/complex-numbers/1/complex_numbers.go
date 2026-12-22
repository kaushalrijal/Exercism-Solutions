package complexnumbers

import "math"

// Number represents a complex number a + bi.
type Number struct {
	real, imaginary float64
}

func (n Number) Real() float64 {
	return n.real
}

func (n Number) Imaginary() float64 {
	return n.imaginary
}

func (n1 Number) Add(n2 Number) Number {
	n1.real += n2.real
	n1.imaginary += n2.imaginary
	return n1
}

func (n1 Number) Subtract(n2 Number) Number {
	n1.real -= n2.real
	n1.imaginary -= n2.imaginary
	return n1
}

func (n1 Number) Multiply(n2 Number) Number {
	real := n1.real*n2.real - n1.imaginary*n2.imaginary
	imag := n1.imaginary*n2.real + n1.real*n2.imaginary
	return Number{real: real, imaginary: imag}
}

func (n Number) Times(factor float64) Number {
	n.real *= factor
	n.imaginary *= factor
	return n
}

func (n1 Number) Divide(n2 Number) Number {
	a := n1.real
	b := n1.imaginary
	c := n2.real
	d := n2.imaginary
	denom := c*c + d*d
	n1.real = (a*c + b*d) / denom
	n1.imaginary = (b*c - a*d) / denom
	return n1
}

func (n Number) Conjugate() Number {
	n.imaginary *= -1
	return n
}

func (n Number) Abs() float64 {
	return math.Sqrt(n.real*n.real + n.imaginary*n.imaginary)
}

func (n Number) Exp() Number {
	scale := math.Exp(n.real)
	return Number{
		real:      scale * math.Cos(n.imaginary),
		imaginary: scale * math.Sin(n.imaginary),
	}
}