# Design Decisions

1. Race experiment

| Version | Requests sent | /stats reports | What -race or the program printed |
|---|---|---|---|
| 1 · final code | 1001 (1000 POST + 1 GET) | requests=1001, keys=1000 | no race reported |
| 2 · counter not protected | 1001 (1000 POST + 1 GET) | requests=892, keys=1000 | WARNING: DATA RACE (server.go:51) |
| 3 · store not protected | not completed, server crashed | no response | DATA RACE, fatal error: concurrent map writes (store.go:15) |

When I removed the protection from the counter in internal/server/server.go, /stats reported 892 instead of 1001, so 109 increments were lost. s.requests++ reads the value, adds one and writes it back, and two goroutines can do this at the same time. All 1000 pairs were still stored (keys=1000). In my run without protection the count did not come out right. It could happen by chance if goroutines did not overlap, but -race would still report unsynchronized access.

2. RLock, Lock and Snapshot

In internal/store/store.go, Get and Snapshot use RLock, so many readers can work at the same time. Set and Delete use Lock, because they change the map and must work alone. Snapshot returns a copy of the map. If it returned s.data, the caller would read the map without the lock while another goroutine writes to it. This can crash the program with a fatal error.

3. Stopping the worker

The worker in internal/worker/worker.go waits in select for the ticker or ctx.Done(). Ctrl+C cancels the context, so the worker prints "worker stopped", stops the ticker and closes the done channel. main.go waits with <-workerDone before it shuts down the server. Without this wait the program could exit before the worker finishes.

4. Change request: counting 4xx

I would count them in the count function in internal/server/server.go, because every request goes through it. I would wrap http.ResponseWriter to remember the status passed to WriteHeader. After the handler returns, a status from 400 to 499 increases a second counter. The counter would be an atomic.Int64, and model.Stats would get a new field for it.

5. Checkpoint
This was a self-check. go run -race . started. PUT /data returned 405 and an unknown path returned 404. A POST without a value returned 400 and a missing key returned 404, and /stats counted all requests. The load generator counts matched with no DATA RACE. Ctrl+C during the load test stopped the worker and the server with exit code 0. One comment: the store lock was held longer than needed, because Snapshot copied the whole map just to count keys, so I added Store.Len() in internal/store/store.go.