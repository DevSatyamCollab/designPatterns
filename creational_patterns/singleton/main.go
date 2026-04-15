package main

import (
	"fmt"
	"sync"
)

type single struct {
}

var once sync.Once

// global access
var singleInstance *single

func getInstance() *single {
	if singleInstance == nil {
		once.Do(func() {
			fmt.Println("Creating a single instance now.")
			singleInstance = &single{}
		})
	}

	fmt.Println("Single instance already created.")
	return singleInstance
}

func main() {
	for i := 0; i < 10; i++ {
		go getInstance()
	}

	fmt.Scanln()
}
