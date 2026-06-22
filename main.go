package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"
)

const word = "the"

var urls = []string{
	"https://code-pilot.me/how-ive-made-this-platform",
	"https://code-pilot.me/making-a-beautiful-error-handler-in-go",
	"https://code-pilot.me/mastering-goroutines-and-channels",
	"https://code-pilot.me/why-should-you-curry",
	"https://code-pilot.me/not-a-real-page",
	"not@validURL",
}

func get(url string) (string, error) {
	client := http.Client{Timeout: 10 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return "", fmt.Errorf("not found: %s", url)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func main() {
	// We’ll write a program that requests a bunch of web pages and sums up the number
	// of occurrences, the word “the” shows up on all the pages.

	// But instead of requesting and processing each web page synchronously,
	// We will put every request in its own goroutine, and accumulate
	// the results into our main goroutine.

	// resChan to receive the sum of occurrences on each page
	// errChan to receive errors if there are any
	// sigChan to receive OS signals such as INTERRUPT (Ctrl+C)
	resChan := make(chan int)
	errChan := make(chan error)
	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan, os.Interrupt)

	for _, url := range urls {
		go func(url string) {
			body, err := get(url)
			if err != nil {
				errChan <- err
				return
			}

			y := strings.Count(strings.ToLower(body), word)
			fmt.Printf("found %d occurrences of the word \"%s\" in %s\n", y, word, url)
			resChan <- y
		}(url)
	}

	sum := 0
	for completed := 0; completed < len(urls); completed++ {
		select {
		case x := <-resChan:
			sum += x
		case err := <-errChan:
			fmt.Println(err.Error())
		case <-sigChan:
			fmt.Printf("\nfound %d occurrences of the word \"%s\" in total\n", sum, word)
			os.Exit(0)
		}
	}

	fmt.Printf("\nfound %d occurrences of the word \"%s\" in total\n", sum, word)
}
