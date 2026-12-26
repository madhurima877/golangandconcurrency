package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

type API struct {
	Name string
	URL  string
}
type Result struct {
	Name      string
	Data      interface{}
	Error     string
	TimeTaken time.Duration
}

func main() {
	apis := []API{
		{
			Name: "Example1",
			URL:  "https://example.com",
		},
		{
			Name: "Example2",
			URL:  "https://www.google.com",
		},
		{
			Name: "Example3",
			URL:  "https://httpbin.org/get",
		},
		{
			Name: "SlowAPI",
			URL:  "https://httpbin.org/delay/5",
		},
		{
			Name: "Example1",
			URL:  "https://example.com",
		},
		{
			Name: "Example2",
			URL:  "https://www.google.com",
		},
		{
			Name: "Example3",
			URL:  "https://httpbin.org/get",
		},
		{
			Name: "SlowAPI",
			URL:  "https://httpbin.org/delay/5",
		},
		{
			Name: "Example2",
			URL:  "https://www.google.com",
		},
		{
			Name: "Example3",
			URL:  "https://httpbin.org/get",
		},
		{
			Name: "SlowAPI",
			URL:  "https://httpbin.org/delay/5",
		},
	}

	jobs := make(chan API)
	result1 := make(chan Result)
	var result2 []Result
	var wg sync.WaitGroup
	concurrentStart := time.Now()

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go Worker(i, &wg, jobs, result1)

	}
	go func() {
		defer close(jobs)
		for _, api := range apis {
			jobs <- api
		}
	}()
	go func() {
		wg.Wait()
		close(result1)
	}()

	for val := range result1 {
		log.Println(val.Name, "----", val.Error)
	}
	concurrentTime := time.Since(concurrentStart)
	log.Println("Concurrent total time:", concurrentTime)
	start := time.Now()
	result2 = SequentialFetch(apis)
	sequentialTime := time.Since(start)

	log.Println("Sequential total time:", sequentialTime)

	for _, val := range result2 {
		log.Println(val.Name, "----", val.Error)
	}
}
func Worker(i int, wg *sync.WaitGroup, jobs <-chan API, result chan<- Result) {
	defer wg.Done()
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	for job := range jobs {
		start := time.Now()
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, job.URL, nil)
		if err != nil {
			result <- Result{
				Name:      job.Name,
				Data:      "0",
				Error:     err.Error(),
				TimeTaken: time.Since(start),
			}
			continue
		}
		ress := func() Result {

			resp, err := client.Do(req)
			if err != nil {
				return Result{
					Name:      job.Name,
					Data:      "0",
					Error:     err.Error(),
					TimeTaken: time.Since(start),
				}

			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return Result{
					Name:      job.Name,
					Data:      "0",
					Error:     err.Error(),
					TimeTaken: time.Since(start),
				}

			}

			return Result{
				Name:      job.Name,
				Data:      string(body),
				Error:     "",
				TimeTaken: time.Since(start),
			}
		}
		result <- ress()
	}
}
func SequentialFetch(apis []API) []Result {
	var results []Result

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	for _, api := range apis {
		start := time.Now()
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, api.URL, nil)
		if err != nil {
			results = append(results, Result{
				Name:      api.Name,
				Data:      "0",
				Error:     err.Error(),
				TimeTaken: time.Since(start),
			})
			continue
		}

		ress := func() Result {

			resp, err := client.Do(req)
			if err != nil {
				return Result{
					Name:      api.Name,
					Data:      "0",
					Error:     err.Error(),
					TimeTaken: time.Since(start),
				}

			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return Result{
					Name:      api.Name,
					Data:      "0",
					Error:     err.Error(),
					TimeTaken: time.Since(start),
				}

			}

			return Result{
				Name:      api.Name,
				Data:      string(body),
				Error:     "",
				TimeTaken: time.Since(start),
			}
		}
		results = append(results, ress())

	}
	return results
}
