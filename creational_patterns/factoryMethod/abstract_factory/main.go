package main

import (
	"errors"
	"fmt"
	"strings"
)

// product A
type IShirt interface {
	setLogo(logo string)
	setSize(size int)
	getLogo() string
	getSize() int
}

type Shirt struct {
	logo string
	size int
}

func (s *Shirt) setSize(size int) {
	s.size = size
}

func (s *Shirt) setLogo(logo string) {
	s.logo = logo
}

func (s *Shirt) getLogo() string {
	return s.logo
}

func (s *Shirt) getSize() int {
	return s.size
}

type AdidasShirt struct {
	Shirt
}

type NikeShirt struct {
	Shirt
}

// product B
type IShoe interface {
	setLogo(logo string)
	setSize(size int)
	getLogo() string
	getSize() int
}

type Shoe struct {
	logo string
	size int
}

func (s *Shoe) setSize(size int) {
	s.size = size
}

func (s *Shoe) setLogo(logo string) {
	s.logo = logo
}

func (s *Shoe) getLogo() string {
	return s.logo
}

func (s *Shoe) getSize() int {
	return s.size
}

type AdidasShoe struct {
	Shoe
}

type NikeShoe struct {
	Shoe
}

// creation
type ISportsFactory interface {
	MakeShoe() IShoe
	MakeShirt() IShirt
}

func GetSportsFactory(brand string) (ISportsFactory, error) {
	brand = strings.ToLower(brand)
	if brand == "adidas" {
		return &AdidasFactory{}, nil
	}

	if brand == "nike" {
		return &NikeFactory{}, nil
	}

	return nil, errors.New("wrong brand type passed")
}

type AdidasFactory struct {
}

func (af *AdidasFactory) MakeShoe() IShoe {
	return &AdidasShoe{
		Shoe{logo: "adidas", size: 10},
	}

}

func (af *AdidasFactory) MakeShirt() IShirt {
	return &AdidasShirt{
		Shirt{logo: "adidas", size: 40},
	}
}

type NikeFactory struct {
}

func (nf *NikeFactory) MakeShoe() IShoe {
	return &NikeShoe{
		Shoe{logo: "nike", size: 10},
	}
}

func (nf *NikeFactory) MakeShirt() IShirt {
	return &NikeShirt{
		Shirt{logo: "nike", size: 42},
	}
}

func main() {
	adidasFactory, _ := GetSportsFactory("adidas")
	nikeFactory, _ := GetSportsFactory("nike")

	adidasShirt := adidasFactory.MakeShirt()
	adidasShoe := adidasFactory.MakeShoe()

	nikeshirt := nikeFactory.MakeShirt()
	nikeShoe := nikeFactory.MakeShoe()

	fmt.Println("\nShirt Details")
	printShirtDetails(nikeshirt)
	printShirtDetails(adidasShirt)

	fmt.Println("\nShoe Details")
	printShoeDetails(nikeShoe)
	printShoeDetails(adidasShoe)
}

func printShoeDetails(s IShoe) {
	fmt.Printf("Logo: %s", s.getLogo())
	fmt.Println()
	fmt.Printf("Size: %d", s.getSize())
	fmt.Println()
}

func printShirtDetails(s IShirt) {
	fmt.Printf("Logo: %s", s.getLogo())
	fmt.Println()
	fmt.Printf("Size: %d", s.getSize())
	fmt.Println()
}
