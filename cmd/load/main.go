package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/darinaadil/assignment2/internal/model"
)

const (
	baseURL    = "http://localhost:8080"
	goroutines = 50
	perWorker  = 20
)

func main() {
	var wg sync.WaitGroup
	var sent atomic.Int64

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				body := fmt.Sprintf(`{"key":"k%d-%d","value":"v"}`, i, j)
				resp, err := http.Post(baseURL+"/data", "application/json", strings.NewReader(body))
				if err != nil {
					log.Println("post:", err)
					continue
				}
				resp.Body.Close()
				sent.Add(1)
			}
		}()
	}
	wg.Wait()

	resp, err := http.Get(baseURL + "/stats")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var stats model.Stats
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("sent: %d POST + 1 GET /stats\n", sent.Load())
	fmt.Printf("server reports: requests=%d keys=%d\n", stats.Requests, stats.Keys)
}
