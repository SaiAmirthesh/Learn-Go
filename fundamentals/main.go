package main

import "fmt"


func evenOrOdd(x int)bool{
	if x%2==0{
		return true;
	}else{
		return false;
	}
}

func compare(x int,y int,z int) int{
	if x>=y && x>=z{
		return x;
	}else if y>=x && y>=z{
		return y;
	}else{
		return z;
	}
}


func multiples(m int){
	for i:=1;i<=10;i++{
		fmt.Print(m*i);
		fmt.Print(" ");
	}
	fmt.Println();
}

func fact(x int)int{
	n:=1;
	for i:=1;i<=x;i++{
		n*=i;
	}
	return n;
}


func main(){
	var x int;
	fmt.Println("Enter a number x: ");
	fmt.Scan(&x);
	res1 := evenOrOdd(x);
	fmt.Println(res1);

	var a int;
	var b int;
	var c int;
	fmt.Println("Enter 3 numbers a,b,c: ");
	fmt.Scan(&a,&b,&c);
	res2:= compare(a,b,c);
	fmt.Println(res2);

	var m int;
	fmt.Println("Enter a number for multiplication table");
	fmt.Scan(&m);
	multiples(m);
	
	var f int;
	fmt.Println("Enter a number for factorial");
	fmt.Scan(&f);
	res4:=fact(f);
	fmt.Print(res4);
}