package worker

import (
	"context"
	"log"
	"time"
)

func Start(ctx context.Context, requests func() int64, keys func() int) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				log.Printf("stats: requests=%d keys=%d", requests(), keys())
			case <-ctx.Done():
				log.Println("worker stopped")
				return
			}
		}
	}()
	return done
}
