package main

import "fmt"

type Car struct {
	Wheels        int
	YearPublished int
	Color         string
}

type CarBuilder struct {
	car Car
}

func NewBuilder() *CarBuilder {
	return &CarBuilder{}
}

func (cb *CarBuilder) SetWheels(wheels int) *CarBuilder {
	cb.car.Wheels = wheels
	return cb
}

func (cb *CarBuilder) SetYearPublished(year int) *CarBuilder {
	cb.car.YearPublished = year
	return cb
}

func (cb *CarBuilder) SetColor(color string) *CarBuilder {
	cb.car.Color = color
	return cb
}

func (cb *CarBuilder) Build() Car {
	return cb.car
}

func main() {
	car := NewBuilder().SetWheels(4).SetYearPublished(2020).SetColor("blue").Build()
	fmt.Println(car)
}
