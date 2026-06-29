package net

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func Net() {
	response, err := http.Get("https://httpbin.org/get?proglib=cool")
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(response.Status, string(body))
}
