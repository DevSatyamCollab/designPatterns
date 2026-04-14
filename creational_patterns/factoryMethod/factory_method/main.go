package main

import "fmt"

// product

type IGun interface {
	GetPower() int
	GetName() string
}

// concrete class of IGun
type Gun struct {
	name  string
	power int
}

type Ak47 struct {
	Gun
}

func NewAk47(power int) *Ak47 {
	return &Ak47{
		Gun{power: power, name: "Ak47"},
	}
}

func (ak *Ak47) GetPower() int {
	return ak.power
}

func (ak *Ak47) GetName() string {
	return ak.name
}

type AMW struct {
	Gun
}

func NewAMW(power int) *AMW {
	return &AMW{
		Gun{power: power, name: "AMW"},
	}
}

func (amw *AMW) GetPower() int {
	return amw.power
}

func (amw *AMW) GetName() string {
	return amw.name
}

// creation

type IGunFactory interface {
	CreateGun() IGun
}

// concrete class of IGunFactory

type Ak47Factory struct {
}

func (akf *Ak47Factory) CreateGun() IGun {
	return NewAk47(47)
}

type AMWFactory struct {
}

func (awmF *AMWFactory) CreateGun() IGun {
	return NewAMW(80)
}

func main() {
	akfactory := &Ak47Factory{}
	akr47 := akfactory.CreateGun()

	amwfactory := &AMWFactory{}
	amw := amwfactory.CreateGun()

	printDetails(akr47)
	printDetails(amw)
}

func printDetails(g IGun) {
	fmt.Println(g.GetName())
	fmt.Println(g.GetPower())
}
