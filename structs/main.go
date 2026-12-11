package main

import "fmt"

type Device struct{
	ID int
	Name string
	IPAddress string
	Port int
	Connected bool
}

type Student struct{
	ID int;
	Name string;
	Age int;
	Marks int;
}



func main(){

	students := []Student{
		{
			ID:101,
			Name:"SaiAmirthesh",
			Age:21,
			Marks:90,
		},
		{
			ID:102,
			Name:"Hari",
			Age:20,
			Marks:95,
		},
		{
			ID:103,
			Name:"Ajay",
			Age:21,
			Marks:97,
		},
	}

	for _,student := range students{
		fmt.Println("ID: ",student.ID);
		fmt.Println("Name: ",student.Name);
		fmt.Println("Age: ",student.Age);
		fmt.Println("Marks: ",student.Marks);
		fmt.Println();
	}

	highest := 0; 
	var topper string;

	for i:=0;i<len(students);i++{
		if students[i].Marks>highest{
			highest = students[i].Marks;
			topper = students[i].Name;
		}
	}
	
	fmt.Println("Topper: ",topper,"with marks: ",highest);

	
	devices:=make(map[int]Device);

	devices[101] = Device{
		ID:101,
		Name:"Laptop",
		IPAddress:"10.0.0.1",
		Port:9001,
		Connected:true,
	}

	devices[102] = Device{
		ID:102,
		Name:"Mobile",
		IPAddress:"10.0.0.2",
		Port:9002,
		Connected:true,
	}
	
	device,exist:=devices[102]

	if exist{
		device.IPAddress="10.0.0.5";
		device.Connected=false;
	}

	fmt.Println("ID   Device");

	for key,value := range devices{
		fmt.Println(key,value);
	}
}