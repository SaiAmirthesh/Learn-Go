package main

import "fmt"

// TODO 1: Define Payer (Pay(amount int) string), Refundable (Refund(amount int) string),
// and PaymentProcessor composing both.

type Payer interface{
	Pay(amount int) string;	
}

type Refundable interface{
	Refund(amount int) string;
}

type PaymentProcessor interface{
	Payer
	Refundable
}


// TODO 2: Define Cash (implements Payer) and Card{Holder string} (implements Payer + Refundable).
type Cash struct{}


func (c Cash) Pay(amount int) string{
	return fmt.Sprintf("Paid ₹%d using cash", amount)
}


type Card struct{
	Holder string
}

func (c Card) Pay(amount int) string{
	return fmt.Sprintf(
		"Paid ₹%d using card belonging to %s",
		amount,
		c.Holder,
	)
}

func (c Card) Refund(amount int) string{
	return fmt.Sprintf(
		"Refunded ₹%d using card belonging to %s",
		amount,
		c.Holder,
	)
}


// TODO 3: Write Checkout(p Payer, amount int), ProcessRefund(r Refundable, amount int),
// and Inspect(v any) using a type switch.

func Checkout(p Payer, amount int){
	fmt.Println(p.Pay(amount));
}

func ProcessRefund(r Refundable, amount int){
	fmt.Println(r.Refund((amount)));
}

func Inspect(v any){
	switch value:= v.(type) {
	case int:
		fmt.Println("Integer: ",value)
	case string:
		fmt.Println("String: ",value)
	case Payer:
		fmt.Println("Payer detected: ",value.Pay(100));
	default:
		fmt.Printf("unknown type %T\n",value);
	}
}


func main() {
	// TODO 4: Test Checkout, ProcessRefund, Inspect, and nil interface vs typed nil.

	cash := Cash{}

	card := Card{
		Holder: "Sai",
	}

	//checkout
	Checkout(cash, 500)
	Checkout(card, 1000)

	//payment_processor
	var processor PaymentProcessor = card
	Checkout(processor, 2000)
	ProcessRefund(processor, 500)

	//inspect
	Inspect(100)
	Inspect("Hello Go")
	Inspect(card)

	//nil interface
	var p Payer
	fmt.Println("Nil interface:", p == nil)
	var typedNil Payer = (*Card)(nil)
	fmt.Println("Typed nil interface:", typedNil == nil)
	fmt.Printf("Typed nil type: %T\n", typedNil)

	//interface verification
	var payer Payer = card
	var refundable Refundable = card
	var paymentProcessor PaymentProcessor = card

	fmt.Println("Card satisfies Payer:", payer != nil)
	fmt.Println("Card satisfies Refundable:", refundable != nil)
	fmt.Println("Card satisfies PaymentProcessor:", paymentProcessor != nil)
}
