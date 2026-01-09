package main

type square struct {
	sideLength float64
}

func (sqr square) printArea() float64 {
	return (sqr.sideLength * sqr.sideLength)
}
