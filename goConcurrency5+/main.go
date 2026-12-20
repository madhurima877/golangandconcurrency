package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	URL  string
	Body map[string]interface{}
	Err  error
}

func main() {
	urls := []string{"", ""}
	jobs := make(chan string)
	results := make(chan Result)
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go Worker(i, &wg, jobs, results, ctx)
	}
	go func() {
		defer close(jobs)
		for _, url := range urls {
			select {
			case <-ctx.Done():
				return
			case jobs <- url:
			}
		}

	}()
	go func() {
		wg.Wait()
		close(results)

	}()
	for {
		select {
		case <-ctx.Done():
			log.Println("time out")
			return
		case res, ok := <-results:
			if !ok {
				log.Println("jobs done")
				return
			}
			if res.Err != nil {
				log.Println("error getting data", res.URL, res.Err)
				continue

			}

		}

	}

}
func Worker(i int, wg *sync.WaitGroup, jobs <-chan string, results chan<- Result, ctx context.Context) {
	defer wg.Done()
	for job := range jobs {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, job, nil)
		if err != nil {
			select {
			case <-ctx.Done():
				return
			case results <- Result{URL: job, Body: nil, Err: err}:
			}
			continue
		}
		ress := func() Result {
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return Result{URL: job, Body: nil, Err: err}

			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return Result{URL: job, Body: nil, Err: err}

			}
			var data map[string]interface{}
			err = json.Unmarshal(body, &data)
			if err != nil {
				return Result{URL: job, Body: nil, Err: err}

			}
			return Result{URL: job, Body: data, Err: err}
		}()
		select {
		case <-ctx.Done():
			return
		case results <- ress:
		}

	}

}
