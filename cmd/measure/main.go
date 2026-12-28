// Command measure times user operations from POST until they are finished.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

func main() {
	base := flag.String("url", "http://localhost:8080", "server URL")
	n := flag.Int("n", 5, "number of operations")
	flag.Parse()

	var wg sync.WaitGroup
	for i := 1; i <= *n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			measure(*base, i)
		}(i)
		time.Sleep(100 * time.Millisecond)
	}
	wg.Wait()
}

func measure(base string, i int) {
	var stats struct {
		Background int `json:"background_queued"`
	}
	getJSON(base+"/stats", &stats)

	start := time.Now()
	res, err := http.Post(base+"/ops", "application/json", bytes.NewBufferString(`{"a":6,"op":"*","b":7}`))
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusAccepted {
		fmt.Printf("op %d: rejected with %s\n", i, res.Status)
		return
	}
	var created struct{ ID string }
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		log.Fatal(err)
	}

	for time.Since(start) < 30*time.Second {
		var rec struct{ Status string }
		getJSON(base+"/ops/"+created.ID, &rec)
		if rec.Status == "done" || rec.Status == "failed" {
			fmt.Printf("op %d: %s after %v (%d background jobs queued at submit)\n",
				i, rec.Status, time.Since(start).Round(time.Millisecond), stats.Background)
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	fmt.Printf("op %d: still not finished after 30s\n", i)
}

func getJSON(url string, v any) {
	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		log.Fatal(err)
	}
}
