package main

import (
	"fmt"
	"sync"
)

type Database struct {
	users map[int]string
	sync.Mutex
}

func (db *Database) add(i int){
	db.Lock()
	db.users[i] = fmt.Sprintf("user-%d", i)
	defer db.Unlock()
}

func main() {
	db := Database{
		users: make(map[int]string),
	}

	wg := sync.WaitGroup{}

	wg.Add(1)

	// for i := 0; i <= 1000; i++ {
	// 	wg.Add(1)
	// 	go func() {
	// 		defer wg.Done()
	// 		db.add(i)
	// 	}()
	// }

	// for i := 0; i <= 1000; i++ {
	// 	wg.Add(1)
	// 	go func() {
	// 		defer wg.Done()
	// 		db.add(i)
	// 	}()
	// }

	go func() {
		defer wg.Done()
		for i := 0; i <= 1000; i++ {
			db.add(i)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i <= 1000; i++ {
			db.add(i)
		}
	}()

	wg.Wait()

	fmt.Println(db.users)
}