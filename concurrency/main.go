package main

import (
	"fmt"
	"sync"
)

// TODO 1 (Part A): Implement printWorkers() using sync.WaitGroup to wait for 3 goroutines.

func printWorkers(){
	var wg sync.WaitGroup;

	for i:=1;i<=3;i++{
		wg.Add(1);

		go func(id int){
			defer wg.Done();
			fmt.Printf("Worker %d done\n",id);
		}(i)
	}
	wg.Wait();
}

// TODO 2 (Part B): Implement sumFromChannel() where a goroutine sends 1..5 on a channel,
// closes it, and the receiver sums them using range.

func sumFromChannel(){
	ch:=make(chan int);

	go func(){
		for i:=1;i<=5;i++{
			ch<-i;
		}
		close(ch);
	}()

	sum:=0;

	for n:= range ch{
		sum+=n
	}

	fmt.Println("Total: ",sum);
}

// TODO 3 (Part C): Implement safeCounter() where 10 goroutines each increment
// a shared counter 100 times, protected by sync.Mutex and coordinated with sync.WaitGroup.

func safeCounter(){
	var counter int;
	var mu sync.Mutex;
	var wg sync.WaitGroup;

	for i:=0;i<10;i++{
		wg.Add(1);

		go func(){
			defer wg.Done();

			for j:=0;j<100;j++{
				mu.Lock()
				counter++;
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	fmt.Println("Counter: ",counter);
}


func main() {
	printWorkers();
	sumFromChannel();
	safeCounter();
}
