package main

import "fmt"

type PaymentStrategy interface {
	pay(amount float64) string
}

type CreditCard struct {
	cardNumber string
}

func (c *CreditCard) pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using Credit Card ending in %s", amount, c.cardNumber[len(c.cardNumber)-4:])
}

type PayPal struct {
	email string
}

func (p *PayPal) pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using PayPal account %s", amount, p.email)
}

type Crypto struct {
	walletAddress string
}

func (c *Crypto) pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using Crypto wallet %s", amount, c.walletAddress[:6]+"...")
}

// context
type ShopingCart struct {
	payment PaymentStrategy
}

func (s *ShopingCart) SetPayment(pay PaymentStrategy) {
	s.payment = pay
}

func (s *ShopingCart) CheckOut(amount float64) string {
	if s.payment == nil {
		return "No payment method selected!"
	}

	return s.payment.pay(amount)
}

func main() {
	cart := &ShopingCart{}

	cart.SetPayment(&CreditCard{cardNumber: "23824325782938472193847"})
	fmt.Println(cart.CheckOut(99.99))

	cart.SetPayment(&PayPal{email: "yoyo@email.com"})
	fmt.Println(cart.CheckOut(12.99))

	cart.SetPayment(&Crypto{walletAddress: "0xAbCdEf1234567890"})
	fmt.Println(cart.CheckOut(333.99))

}
