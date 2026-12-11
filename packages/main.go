package main

import (
	"fmt"
	"packages-demo/greet"
	"packages-demo/mathutil"
)

func main() {
	fmt.Println("Add(3, 4) =", mathutil.Add(3, 4))

	// TODO 3: Create packages/greet/greet.go, import "packages-demo/greet",
	// and call Multiply, Counter, and greet.Hello here.
	fmt.Println("Multiply(5,4) = ",mathutil.Multiply(4,5));

	var counter mathutil.Counter;
	
	fmt.Println("Counter Intialised")
	fmt.Println(mathutil.Value(&counter));
	fmt.Println("Increment Counter")
	mathutil.Increment(&counter);
	fmt.Println(mathutil.Value(&counter));


	fmt.Println(greet.Hello(" SaiAmirthesh"));
}
