package main

import (
	"fmt"
	"net/http"
)

func heelo(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hellow for go!")
}

func main() {
	http.HandleFunc("/hello", heelo)
	http.ListenAndServe(":8080", nil)
	fmt.Println("Heelow World")

}
