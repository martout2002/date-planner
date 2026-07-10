package bedrock

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	brtypes "github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/date-planner/api/internal/service"
)

// Config carries what the Bedrock client needs.
type Config struct {
	Region  string
	ModelID string
}

// Generator is the Bedrock-backed implementation of service.Generator.
type Generator struct {
	cfg    Config
	client *bedrockruntime.Client
}

// New loads AWS credentials via the default credential chain (env vars, ~/.aws, IAM role).
// Returns an error if no credentials are available so callers can fall back gracefully.
func New(ctx context.Context, cfg Config) (*Generator, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.Region))
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}
	return &Generator{cfg: cfg, client: bedrockruntime.NewFromConfig(awsCfg)}, nil
}

// Generate streams stops via emit and returns a Summary.
// It asks Claude to produce NDJSON (one stop JSON per line) so stops stream in as they are generated.
func (g *Generator) Generate(ctx context.Context, p service.Params, emit func(service.Stop) error) (service.Summary, error) {
	body, err := buildBody(p)
	if err != nil {
		return service.Summary{}, err
	}

	out, err := g.client.InvokeModelWithResponseStream(ctx, &bedrockruntime.InvokeModelWithResponseStreamInput{
		ModelId:     aws.String(g.cfg.ModelID),
		ContentType: aws.String("application/json"),
		Body:        body,
	})
	if err != nil {
		return service.Summary{}, fmt.Errorf("bedrock invoke: %w", err)
	}

	return consumeStream(ctx, out.GetStream(), emit)
}

// bedrockRequest is the Claude Messages API body for Bedrock.
type bedrockRequest struct {
	AnthropicVersion string       `json:"anthropic_version"`
	MaxTokens        int          `json:"max_tokens"`
	System           string       `json:"system"`
	Messages         []bedrockMsg `json:"messages"`
}

type bedrockMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

const systemPrompt = `You are a date planner. Return each stop as one JSON object per line (NDJSON). No markdown, no explanation, no arrays, no trailing commas.
Each line must be exactly: {"id":"stop-N","order":N,"title":"short name","description":"one engaging sentence","category":"food|drinks|coffee|activity|outdoors|culture|dessert","durationMinutes":N,"costPerCouple":N}`

func buildBody(p service.Params) ([]byte, error) {
	stops := p.DurationHours
	if stops < 2 {
		stops = 2
	}
	if stops > 6 {
		stops = 6
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Plan a %d-hour date with a $%d budget", p.DurationHours, p.Budget)
	if p.Vibe != "" {
		fmt.Fprintf(&sb, " with a %s vibe", p.Vibe)
	}
	if len(p.Places) > 0 {
		fmt.Fprintf(&sb, ". Include 1–3 of these places the user suggested (skip any that don't fit): %s", strings.Join(p.Places, ", "))
	}
	fmt.Fprintf(&sb, ". Create %d stops. Total duration ≤ %d minutes, total cost ≤ $%d.", stops, p.DurationHours*60, p.Budget)

	req := bedrockRequest{
		AnthropicVersion: "bedrock-2023-05-31",
		MaxTokens:        1024,
		System:           systemPrompt,
		Messages:         []bedrockMsg{{Role: "user", Content: sb.String()}},
	}
	return json.Marshal(req)
}

// streamChunk is the shape of each SSE chunk from Bedrock for Claude models.
type streamChunk struct {
	Type  string `json:"type"`
	Delta struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"delta"`
}

func consumeStream(ctx context.Context, evtStream *bedrockruntime.InvokeModelWithResponseStreamEventStream, emit func(service.Stop) error) (service.Summary, error) {
	defer evtStream.Close()

	var textBuf strings.Builder
	var sum service.Summary

	for event := range evtStream.Events() {
		if ctx.Err() != nil {
			return sum, ctx.Err()
		}
		chunk, ok := event.(*brtypes.ResponseStreamMemberChunk)
		if !ok {
			continue
		}
		var sc streamChunk
		if json.Unmarshal(chunk.Value.Bytes, &sc) != nil {
			continue
		}
		if sc.Type != "content_block_delta" || sc.Delta.Type != "text_delta" {
			continue
		}
		textBuf.WriteString(sc.Delta.Text)

		// Parse any complete NDJSON lines that have arrived.
		content := textBuf.String()
		if nl := strings.LastIndexByte(content, '\n'); nl >= 0 {
			for _, line := range strings.Split(content[:nl], "\n") {
				if err := parseLine(strings.TrimSpace(line), &sum, emit); err != nil {
					return sum, err
				}
			}
			textBuf.Reset()
			textBuf.WriteString(content[nl+1:])
		}
	}

	if err := evtStream.Err(); err != nil {
		return sum, fmt.Errorf("bedrock stream error: %w", err)
	}

	// Flush any trailing partial line.
	if tail := strings.TrimSpace(textBuf.String()); tail != "" {
		_ = parseLine(tail, &sum, emit)
	}

	return sum, nil
}

func parseLine(line string, sum *service.Summary, emit func(service.Stop) error) error {
	if line == "" {
		return nil
	}
	var s service.Stop
	if json.Unmarshal([]byte(line), &s) != nil {
		return nil // skip malformed lines
	}
	sum.TotalCost += s.CostPerCouple
	sum.TotalMinutes += s.DurationMinutes
	sum.StopCount++
	return emit(s)
}

// Compile-time assertion that Generator satisfies the service contract.
var _ service.Generator = (*Generator)(nil)
