# Assignment 2 – Concurrent Web Server

## Run
    go run .
The server listens on port 8080. Ctrl+C stops it.

## Sample session (PowerShell)
    Invoke-RestMethod -Method Post -Uri http://localhost:8080/data -Body '{"key":"k1","value":"v1"}'
    curl.exe -i http://localhost:8080/data
    curl.exe -i http://localhost:8080/data/k1
    curl.exe -i http://localhost:8080/stats
    curl.exe -i -X DELETE http://localhost:8080/data/k1
    curl.exe -i http://localhost:8080/data/k1

The last request returns 404.

## Race test
Start the server with `go run -race .`, then run `go run ./cmd/load` in a second terminal.
The final code reports 1001 requests and 1000 keys, with no data race.