package types

// PutRequest is the JSON body for inserting or updating a key.
type PutRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// BatchPutRequest allows multiple key/value inserts in a single HTTP request.
type BatchPutRequest struct {
	Items []PutRequest `json:"items"`
}

// GetResponse is the JSON response for reading a single key.
type GetResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// RangeResponse is the response format for range scans.
// The Items map contains key -> value pairs for all keys in [Start, End].
type RangeResponse struct {
	Items map[string]string `json:"items"`
}

// ErrorResponse provides a consistent way to return errors.
type ErrorResponse struct {
	Error string `json:"error"`
}
