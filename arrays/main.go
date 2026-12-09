package main

import (
	"fmt"
)

func main(){
	number:=[10]int{1,2,3,4,5,6,7,8,9,10}	

	var sum int;
	large:=number[0];
	small:=number[0];

	for i:=0;i<len(number);i++{
		if number[i]>large{
			large = number[i];
		}

		if number[i]<small{
			small = number[i];
		}
		
		sum+=number[i];
	}

	fmt.Println(sum);
	avg:= float32(sum)/float32(len(number));
	fmt.Println(avg);
	fmt.Println(large);
	fmt.Println(small);


	names:=[]string{"Sai","Ajay","Frank"};
	var name string;
	fmt.Scan(&name);
	names = append(names, name);
	fmt.Println(names);

	var ind int;
	fmt.Scan(&ind);
	names = append(names[:ind],names[ind+1:]...)
	fmt.Println(names);

	device:=make(map[int]string)

	for i:=0;i<2;i++{
		var add string;
		fmt.Println("Enter device name: ");
		_,err := fmt.Scan(&add);
		
		if err!=nil{
			fmt.Println("Error",err);
			return;
		}	
		device[i+1] = add;
	}

	for key,value := range device{
		fmt.Println(key,value);
	}

	var index int;
	fmt.Scan(&index);
	delete(device,index);

	value,exists :=device[1];

	if exists{
		fmt.Println(value);
	}else{
		fmt.Println("User not found");
	}


	for key,value := range device{
		fmt.Println(key,value);
	}


}