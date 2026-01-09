package main

type triangle struct {
	height float64
	base   float64
}

func (tr triangle) printArea() float64 {
	return (0.5 * tr.height * tr.base)
}
