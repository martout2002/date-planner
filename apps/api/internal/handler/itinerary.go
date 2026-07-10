package handler

import (
	"log"
	"net/http"
	"strconv"

	mapsutil "github.com/date-planner/api/internal/maps"
	"github.com/date-planner/api/internal/service"
	"github.com/date-planner/api/internal/stream"
)

// ItineraryHandler streams a generated itinerary over SSE.
type ItineraryHandler struct {
	gen service.Generator
}

func NewItineraryHandler(gen service.Generator) *ItineraryHandler {
	return &ItineraryHandler{gen: gen}
}

// Stream handles GET /api/itinerary/stream?duration=<hours>&budget=<dollars>.
// It emits one `stop` event per itinerary stop, then a `done` event with totals.
func (h *ItineraryHandler) Stream(w http.ResponseWriter, r *http.Request) {
	params := parseParams(r)

	sse, err := stream.NewWriter(w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	ctx := r.Context() // cancelled when the client disconnects

	summary, genErr := h.gen.Generate(ctx, params, func(s service.Stop) error {
		return sse.Send("stop", s)
	})

	if genErr != nil {
		if ctx.Err() != nil {
			return // client went away; nothing to send
		}
		log.Printf("itinerary generate error: %v", genErr)
		_ = sse.Send("error", map[string]string{"message": "failed to generate itinerary"})
		return
	}

	_ = sse.Send("done", summary)
}

// parseParams reads + clamps query params to safe ranges.
func parseParams(r *http.Request) service.Params {
	duration := clamp(atoiOr(r.URL.Query().Get("duration"), 3), 1, 8)
	budget := clamp(atoiOr(r.URL.Query().Get("budget"), 120), 0, 5000)
	vibe := r.URL.Query().Get("vibe")
	rawPlaces := r.URL.Query()["places"]
	places := mapsutil.ExtractPlaceNames(r.Context(), rawPlaces)
	return service.Params{DurationHours: duration, Budget: budget, Vibe: vibe, Places: places}
}

func atoiOr(s string, fallback int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return fallback
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
