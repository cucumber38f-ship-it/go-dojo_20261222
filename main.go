package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
)

func probe(ctx context.Context, target string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	return resp.Status, nil
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: go run . <url1> <url2>")
	}
	urls := os.Args[1:]

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	type result struct {
		url    string
		status string
		err    error
	}
	results := make(chan result, len(urls))

	for _, url := range urls {
		go func(url string) {
			status, err := probe(ctx, url)
			results <- result{url: url, status: status, err: err}
		}(url)
	}

	for range urls {
		select {
		case r := <-results:
			if r.err != nil {
				log.Printf("%s → 取得失敗: %v", r.url, r.err)
				continue
			}
			log.Printf("%s → %s", r.url, r.status)
		case <-ctx.Done():
			log.Print("時間切れ")
			return
		}
	}
}
