package worker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

type Job struct {
	ID      int
	Payload string
}

type Result struct {
	JobID int
	Hash  string
}

// RunPool processes jobs concurrently across a bounded worker pool using channels,
// preventing unbounded goroutine spawning under surge traffic.
func RunPool(ctx context.Context, workers int, jobs []Job) []Result {
	jobCh := make(chan Job, len(jobs))
	resCh := make(chan Result, len(jobs))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobCh:
					if !ok {
						return
					}
					sum := sha256.Sum256([]byte(job.Payload))
					resCh <- Result{
						JobID: job.ID,
						Hash:  hex.EncodeToString(sum[:]),
					}
				}
			}
		}()
	}

	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)

	wg.Wait()
	close(resCh)

	results := make([]Result, 0, len(jobs))
	for r := range resCh {
		results = append(results, r)
	}
	return results
}
