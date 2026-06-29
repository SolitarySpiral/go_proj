package main

import (
	"fmt"
	"time"

	"github.com/patrickmn/go-cache"
)

func main() {
	c := cache.New(5*time.Minute, 10*time.Minute)
	c.Set("test", "123", cache.DefaultExpiration)
	c.Set("anotherOne", 43, cache.NoExpiration)
	cache, found := c.Get("test")
	if found {
		fmt.Println(cache)
	}
}
