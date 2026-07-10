// Package stream provides a tiny Server-Sent Events writer.
//
// SSE is a long-lived HTTP response with content-type text/event-stream where
// each message is `event: <name>\n` + `data: <json>\n` followed by a blank line.
// We flush after every message so the browser receives stops as they're produced.
package stream

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Writer streams SSE frames over a single HTTP response.
type Writer struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

// NewWriter sets the SSE headers and returns a Writer, or an error if the
// ResponseWriter can't flush (required for streaming).
func NewWriter(w http.ResponseWriter) (*Writer, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("streaming unsupported by this ResponseWriter")
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no") // disable proxy buffering (Render/nginx)
	w.WriteHeader(http.StatusOK)
	flusher.Flush()
	return &Writer{w: w, flusher: flusher}, nil
}

// Send marshals v to JSON and writes one named SSE event, then flushes.
func (s *Writer) Send(event string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, data); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}
