package agent

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/bigknoxy/joshbot/internal/bus"
	"github.com/bigknoxy/joshbot/internal/config"
	"github.com/bigknoxy/joshbot/internal/providers"
)

// The model has to know where its reply is going: a reply written for a
// terminal and read on a phone is a bad reply, and the model cannot guess
// which one it is writing.
func TestChannelHint_ReachesThePrompt(t *testing.T) {
	cases := []struct {
		channel string
		want    bool
	}{
		{"telegram", true},
		{"discord", true},
		{"cli", false},
		{"", false},
	}

	for _, tc := range cases {
		var prompt string
		provider := &mockProvider{
			chatFn: func(ctx context.Context, req providers.ChatRequest) (*providers.ChatResponse, error) {
				for _, m := range req.Messages {
					if m.Role == "system" {
						prompt = m.Content
					}
				}
				return &providers.ChatResponse{
					ID:    "mock-id",
					Model: req.Model,
					Choices: []providers.Choice{
						{Message: providers.Message{Role: "assistant", Content: "ok"}},
					},
				}, nil
			},
		}

		cfg := config.Defaults()
		agent := NewAgent(cfg, provider, &mockToolExecutor{}, newMockSessionManager(), newMockLogger())

		_, err := agent.Process(context.Background(), bus.InboundMessage{
			SenderID:  "user123",
			Content:   "hello",
			Channel:   tc.channel,
			Timestamp: time.Now(),
		})
		if err != nil {
			t.Fatalf("channel %q: process failed: %v", tc.channel, err)
		}

		hasHint := strings.Contains(prompt, "<channel>")
		if hasHint != tc.want {
			t.Errorf("channel %q: the prompt carries a channel hint = %v, want %v\nprompt:\n%s",
				tc.channel, hasHint, tc.want, prompt)
		}
		if tc.want && !strings.Contains(prompt, "Telegram") && !strings.Contains(prompt, "Discord") {
			t.Errorf("channel %q: the hint does not name the channel:\n%s", tc.channel, prompt)
		}
	}
}

// The CLI's prompt is unchanged: the terminal renders Markdown as it should,
// and a hint would only make the model write less than the terminal can show.
func TestChannelHint_TheCLIPromptIsUnchanged(t *testing.T) {
	var prompt string
	provider := &mockProvider{
		chatFn: func(ctx context.Context, req providers.ChatRequest) (*providers.ChatResponse, error) {
			for _, m := range req.Messages {
				if m.Role == "system" {
					prompt = m.Content
				}
			}
			return &providers.ChatResponse{
				ID:      "mock-id",
				Model:   req.Model,
				Choices: []providers.Choice{{Message: providers.Message{Role: "assistant", Content: "ok"}}},
			}, nil
		},
	}

	cfg := config.Defaults()
	agent := NewAgent(cfg, provider, &mockToolExecutor{}, newMockSessionManager(), newMockLogger())

	if _, err := agent.Process(context.Background(), bus.InboundMessage{
		SenderID:  "user123",
		Content:   "hello",
		Channel:   "cli",
		Timestamp: time.Now(),
	}); err != nil {
		t.Fatalf("process failed: %v", err)
	}

	if strings.Contains(prompt, "<channel>") {
		t.Errorf("the CLI prompt carries a channel hint:\n%s", prompt)
	}
}
