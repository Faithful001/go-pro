package main

import (
	"fmt"
	"sync"
	"time"
)

type Order struct {
	TableNumber int
	PrepTime    time.Duration
}

func processOrder(waiterId int, order Order) {
	fmt.Printf("Waiter %d: Preparing order table %d...\n", waiterId, order.TableNumber)

	time.Sleep(order.PrepTime)

	fmt.Printf("Order ready for table %d!\n\n", order.TableNumber)
}

func main() {
	var wg sync.WaitGroup
	
	// responses := []{""}

	orders := []Order{
		{TableNumber: 1, PrepTime: 2 * time.Second},
		{TableNumber: 2, PrepTime: 3 * time.Second},
		{TableNumber: 3, PrepTime: 1 * time.Second},
		{TableNumber: 4, PrepTime: 2 * time.Second},
		{TableNumber: 5, PrepTime: 4 * time.Second},
	}

	for waiterId, order := range orders {
		// wg.Go(func(){
		// 	processOrder(waiterId, order)
		// })

		wg.Add(1)
		
		go func() {
			defer wg.Done()
			processOrder(waiterId, order)
		}()
	}

	wg.Wait()

	fmt.Println("All orders done!")
} 