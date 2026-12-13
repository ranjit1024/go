package main

import (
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

}
