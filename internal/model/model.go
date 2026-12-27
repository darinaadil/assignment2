package model

// Pair is the body of POST /data and the response with one pair.
type Pair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ErrorResponse is returned for every error.
type ErrorResponse struct {
	Error string `json:"error"`
}

// Stats is the response of GET /stats.
type Stats struct {
	Requests      int64 `json:"requests"`
	Keys          int   `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}
