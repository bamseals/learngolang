package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	urlList := []string{
		"http://google.com",
		"http://facebook.com",
		"http://amazon.com",
		"http://golang.org",
	}

	c := make(chan string)

	for _, url := range urlList {
		go checkRes(url, c)
	}

	for url := range c {
		go func(l string) {
			time.Sleep(5 * time.Second)
			checkRes(l, c)
		}(url)
	}

}

func checkRes(url string, c chan string) {

	res, err := http.Get(url)
	if err != nil {
		fmt.Println(url, " is down with an error: ", err)
		c <- url
	} else if res.StatusCode != 200 {
		fmt.Println(url, " responded with questionable status ", res.StatusCode)
		c <- url
	} else {
		fmt.Println(url, " is online")
		c <- url
	}
}
