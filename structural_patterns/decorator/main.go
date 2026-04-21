package main

import "fmt"

type IBasicPizza interface {
	getPrice() int
}

// concrete class
type BasicPizza struct {
}

func (p *BasicPizza) getPrice() int {
	return 15
}

type TomatoTopping struct {
	pizza IBasicPizza
}

func (tp *TomatoTopping) getPrice() int {
	return tp.pizza.getPrice() + 8
}

type CheeseTopping struct {
	pizza IBasicPizza
}

func (ct *CheeseTopping) getPrice() int {
	return ct.pizza.getPrice() + 10
}

func main() {
	pizza := &BasicPizza{}

	// adding TomatoTopping
	pizzaWithTomato := &TomatoTopping{
		pizza: pizza,
	}

	// adding CheeseTopping

	pizzaWithCheeseAndTomato := &CheeseTopping{
		pizza: pizzaWithTomato,
	}

	fmt.Printf("Price of veggeMania with tomato and cheese topping is %d\n", pizzaWithCheeseAndTomato.getPrice())

}
