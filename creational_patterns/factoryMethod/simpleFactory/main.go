package main

import (
	"errors"
	"fmt"
	"strings"
)

type IGun interface {
	Power() int
}

// concrete class of IGun
type Gun struct {
	power int
}

type Ak47 struct {
	Gun
}

func NewAk47(power int) *Ak47 {
	return &Ak47{
		Gun{power: power},
	}
}

func (ak *Ak47) Power() int {
	return ak.power
}

type AMW struct {
	Gun
}

func NewAMW(power int) *AMW {
	return &AMW{
		Gun{power: power},
	}
}

func (amw *AMW) Power() int {
	return amw.power
}

// creation
func GetGun(name string) (IGun, error) {
	name = strings.ToLower(name)

	switch name {
	case "ak47":
		return NewAk47(47), nil

	case "amw":
		return NewAMW(80), nil

	default:
		return nil, errors.New("can't create Gun")
	}
}

// Def: The creation of object is soly depend on a function

func main() {
	ak47, _ := GetGun("ak47")
	amw, _ := GetGun("amw")

	fmt.Println("Power of ak47", ak47.Power())
	fmt.Println("Power of amw", amw.Power())
}
