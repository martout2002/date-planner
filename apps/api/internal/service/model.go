package service

// These structs mirror packages/shared/src/index.ts. The JSON tags are the
// wire contract for the SSE payloads — keep them in sync with the TS types.

type StopCategory string

const (
	CategoryFood     StopCategory = "food"
	CategoryDrinks   StopCategory = "drinks"
	CategoryCoffee   StopCategory = "coffee"
	CategoryActivity StopCategory = "activity"
	CategoryOutdoors StopCategory = "outdoors"
	CategoryCulture  StopCategory = "culture"
	CategoryDessert  StopCategory = "dessert"
)

// Stop is one stop in an itinerary (matches TS `Stop`).
type Stop struct {
	ID              string       `json:"id"`
	Order           int          `json:"order"`
	Title           string       `json:"title"`
	Description     string       `json:"description"`
	Category        StopCategory `json:"category"`
	DurationMinutes int          `json:"durationMinutes"`
	CostPerCouple   int          `json:"costPerCouple"`
}

// Params are the user's choices (matches TS `ItineraryParams`).
type Params struct {
	DurationHours int      `json:"durationHours"`
	Budget        int      `json:"budget"`
	Vibe          string   `json:"vibe,omitempty"`
	Places        []string `json:"places,omitempty"` // resolved place names/addresses
}

// Summary is the terminal `done` event payload (matches TS `DoneEvent`).
type Summary struct {
	TotalCost    int `json:"totalCost"`
	TotalMinutes int `json:"totalMinutes"`
	StopCount    int `json:"stopCount"`
}
