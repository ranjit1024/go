package main

import (
	"bufio"
	"fmt"
	"net/http"
)

func httpClient() {
	resp, err := http.Get("https://gobyexample.com")
	if err != nil {
		panic(err)
	}
	fmt.Println("Response Status: ", resp.Status)
	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	for i := 0; scanner.Scan() && i < 5; i++ {
		fmt.Println(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
