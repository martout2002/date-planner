package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/date-planner/api/internal/newsapi"
)

// Generator produces an itinerary as a stream of stops. The handler doesn't care
// whether stops come from mock data or, later, from a Bedrock token stream — it
// just forwards each one to the client via SSE.
//
// Generate calls emit once per stop, in order. If emit returns an error
// (e.g. the client disconnected) Generate must stop and return that error.
// It returns the final Summary once all stops are emitted.
type Generator interface {
	Generate(ctx context.Context, p Params, emit func(Stop) error) (Summary, error)
}

// MockGenerator is the MVP implementation: it greedily fits curated stops into
// the user's time + budget and emits them with a small delay to demonstrate
// real streaming end-to-end. Swap this for a BedrockGenerator later without
// touching the handler.
type MockGenerator struct {
	Delay      time.Duration
	NewsToken  string

	// ponytail: daily in-memory cache, one instance, no external store needed
	mu         sync.Mutex
	cacheDate  string
	cacheStops []Stop
}

func NewMockGenerator(newsToken string) *MockGenerator {
	return &MockGenerator{Delay: 450 * time.Millisecond, NewsToken: newsToken}
}

func (g *MockGenerator) Generate(ctx context.Context, p Params, emit func(Stop) error) (Summary, error) {
	extra := g.newsStops(ctx)
	candidates := append(pool, extra...)
	stops := fitToBudget(p, candidates)
	var sum Summary

	for i, stop := range stops {
		select {
		case <-ctx.Done():
			return sum, ctx.Err()
		case <-time.After(g.Delay):
		}

		stop.Order = i + 1
		if err := emit(stop); err != nil {
			return sum, err
		}
		sum.TotalCost += stop.CostPerCouple
		sum.TotalMinutes += stop.DurationMinutes
		sum.StopCount++
	}
	return sum, nil
}

// newsStops returns today's cached news stops, fetching once per day on first call.
func (g *MockGenerator) newsStops(ctx context.Context) []Stop {
	if g.NewsToken == "" {
		return nil
	}
	today := time.Now().Format("2006-01-02")
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cacheDate == today {
		return g.cacheStops
	}
	articles, err := newsapi.Fetch(ctx, g.NewsToken)
	if err != nil {
		log.Printf("news api fetch: %v", err)
		return g.cacheStops // return stale on error
	}
	stops := make([]Stop, len(articles))
	for i, a := range articles {
		stops[i] = articleToStop(i, a)
	}
	g.cacheStops = stops
	g.cacheDate = today
	return stops
}

func articleToStop(i int, a newsapi.Article) Stop {
	cat := CategoryCulture
	for _, c := range a.Categories {
		if c == "sports" {
			cat = CategoryActivity
			break
		}
	}
	desc := a.Description
	if desc == "" {
		desc = a.Title
	}
	return Stop{
		ID:              fmt.Sprintf("news-%d", i),
		Title:           a.Title,
		Description:     desc,
		Category:        cat,
		DurationMinutes: 90,
		CostPerCouple:   0,
	}
}

// pool is the curated set of candidate stops (mirrors the frontend mock data).
var pool = []Stop{
	{ID: "coffee-1", Title: "Slow coffee & people-watching", Description: "Grab a window seat at a quiet roaster and warm up the conversation.", Category: CategoryCoffee, DurationMinutes: 45, CostPerCouple: 16},
	{ID: "walk-1", Title: "Riverside walk", Description: "Stretch your legs along the water and find a good bench.", Category: CategoryOutdoors, DurationMinutes: 40, CostPerCouple: 0},
	{ID: "gallery-1", Title: "Pop into a small gallery", Description: "Wander a compact exhibition and rate everything out of ten.", Category: CategoryCulture, DurationMinutes: 50, CostPerCouple: 24},
	{ID: "dinner-1", Title: "Shared small plates", Description: "Order four things, agree on three, fight over the last bite.", Category: CategoryFood, DurationMinutes: 75, CostPerCouple: 68},
	{ID: "drinks-1", Title: "One good cocktail", Description: "A single, well-made drink somewhere with low lighting.", Category: CategoryDrinks, DurationMinutes: 45, CostPerCouple: 34},
	{ID: "dessert-1", Title: "Dessert to-go", Description: "Split something sweet on the walk back.", Category: CategoryDessert, DurationMinutes: 25, CostPerCouple: 14},
	{ID: "arcade-1", Title: "Retro arcade round", Description: "Best of three. Loser buys the next round.", Category: CategoryActivity, DurationMinutes: 40, CostPerCouple: 20},
}

var vibeCategories = map[string][]StopCategory{
	"romantic": {CategoryCoffee, CategoryDessert, CategoryDrinks, CategoryCulture},
	"active":   {CategoryActivity, CategoryOutdoors, CategoryFood},
	"foodie":   {CategoryFood, CategoryCoffee, CategoryDessert, CategoryDrinks},
	"artsy":    {CategoryCulture, CategoryOutdoors, CategoryCoffee},
}

func vibePool(vibe string, candidates []Stop) []Stop {
	cats, ok := vibeCategories[vibe]
	if !ok {
		return candidates
	}
	allowed := make(map[StopCategory]bool, len(cats))
	for _, c := range cats {
		allowed[c] = true
	}
	filtered := make([]Stop, 0, len(candidates))
	for _, s := range candidates {
		if allowed[s.Category] {
			filtered = append(filtered, s)
		}
	}
	if len(filtered) == 0 {
		return candidates
	}
	return filtered
}

// fitToBudget greedily selects stops that fit within the time + money envelope,
// optionally filtering by vibe.
func fitToBudget(p Params, candidates []Stop) []Stop {
	maxMinutes := p.DurationHours * 60
	minutes, cost := 0, 0
	chosen := make([]Stop, 0)

	for _, stop := range vibePool(p.Vibe, candidates) {
		if minutes+stop.DurationMinutes > maxMinutes {
			continue
		}
		if cost+stop.CostPerCouple > p.Budget {
			continue
		}
		minutes += stop.DurationMinutes
		cost += stop.CostPerCouple
		chosen = append(chosen, stop)
	}

	// Never return empty — the free walk always fits.
	if len(chosen) == 0 {
		chosen = append(chosen, pool[1])
	}
	return chosen
}
