// Package supabase is a SCAFFOLD for persistence (saved itineraries, venue seed
// data). Nothing in the MVP imports it. It exists so the data layer has an
// obvious home and a typed surface to grow into.
//
// To implement, either hit the Supabase REST endpoint with net/http using the
// service key, or add a Postgres driver and connect to the Supabase DB directly.
package supabase

import (
	"context"
	"errors"

	"github.com/date-planner/api/internal/service"
)

// Config carries Supabase connection settings (filled from config.Config).
type Config struct {
	URL string
	Key string
}

// Client is the stubbed persistence client.
type Client struct {
	cfg Config
}

// New returns a Supabase client. No network calls yet.
func New(cfg Config) *Client {
	return &Client{cfg: cfg}
}

// SaveItinerary will persist a finished itinerary. Stub for now.
func (c *Client) SaveItinerary(_ context.Context, _ service.Params, _ []service.Stop) (string, error) {
	return "", errors.New("supabase persistence not implemented (MVP is stateless)")
}

// VenuePool will return curated venue rows used to ground generation. Stub.
func (c *Client) VenuePool(_ context.Context) ([]service.Stop, error) {
	return nil, errors.New("supabase venue pool not implemented (MVP uses in-memory data)")
}
