package main

import (
	"fmt"
	"os"
)

func readEnv() {
	fmt.Println("Data is the key")
	apiKey := os.Getenv("SERVER_KEY")
	fmt.Println(apiKey)
}
