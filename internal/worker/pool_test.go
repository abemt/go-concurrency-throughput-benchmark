package worker

import (
	"context"
	"fmt"
	"testing"
)

func BenchmarkRunPool(b *testing.B) {
	jobs := make([]Job, 1000)
	for i := range jobs {
		jobs[i] = Job{ID: i, Payload: fmt.Sprintf("tx-payload-%d-audit", i)}
	}
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res := RunPool(ctx, 8, jobs)
		if len(res) != len(jobs) {
			b.Fatalf("expected %d results, got %d", len(jobs), len(res))
		}
	}
}
