package main

import (
	"fmt"
	"time"
)

var c = make(chan int, 3)

func consumer() {
	for {
		a := <-c
		timestamp := time.Now()
		fmt.Println("removed:", a, timestamp)
		time.Sleep(5 * time.Second)
	}
}

func producer() {
	for i := 1; i <= 10; i++ {
		c <- i
		timestamp := time.Now()
		fmt.Println("inserted:", i, timestamp)
	}
}

func main() {
	go consumer()
	producer()
	fmt.Println("done")
}
