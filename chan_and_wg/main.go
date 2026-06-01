package main

import (
	"fmt"
	"sync"
	"time"
)

func sendMessage(num int, msgChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Sending message %d\n", num)

	time.Sleep(time.Second * time.Duration(num))

	msg := fmt.Sprintf("Message %d sent!", num)

	msgChan <- msg
}

func receiveMessage(msgs <-chan string) {
	fmt.Println("Waiting for message")

	for msg := range msgs {
		fmt.Println("Received:", msg)
	}

}

func main() {
	msgs := make(chan string)

	var wg sync.WaitGroup
	wg.Add(2)
	
	go sendMessage(5, msgs, &wg)
	go sendMessage(6, msgs, &wg)
	
	go func(){
		// defer wg.Done()
		receiveMessage(msgs)
	}()

	wg.Wait()


	close(msgs)

}