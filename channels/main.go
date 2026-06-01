package main

import (
	"fmt"
	"time"
)

func sendMessage(num int, msgChan chan<- string) {
	fmt.Printf("Sending message %d\n", num)

	time.Sleep(time.Second * time.Duration(num))

	msg := fmt.Sprintf("Message %d sent!", num)

	msgChan <- msg
}

func main() {
	msgChan := make(chan string)

	go sendMessage(5, msgChan)
	go sendMessage(6, msgChan)

	msg1 := <- msgChan
	fmt.Println(msg1)

	msg2 := <- msgChan
	fmt.Println(msg2)

	close(msgChan)
}
