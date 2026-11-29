package channels

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/bigknoxy/joshbot/internal/bus"
	"github.com/bigknoxy/joshbot/internal/config"
	"github.com/bigknoxy/joshbot/internal/format"
)

// fakeTelegramAPI is enough of the Bot API to let a message go out, and to
// capture the bytes Telegram would have received. The send path is measured
// on those bytes: what the reader sees is what the API is handed.
type fakeTelegramAPI struct {
	mu       sync.Mutex
	sent     []string
	requests []string
}

func (f *fakeTelegramAPI) server(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.requests = append(f.requests, r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/sendMessage") {
			f.sent = append(f.sent, string(body))
		}
		f.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/getMe"):
			io.WriteString(w, `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"joshbot","username":"joshbot_bot"}}`)
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			io.WriteString(w, `{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":42,"type":"private"}}}`)
		default:
			io.WriteString(w, `{"ok":true,"result":true}`)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// sentMessages returns the text of every message that was sent.
func (f *fakeTelegramAPI) sentMessages(t *testing.T) []string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0, len(f.sent))
	for _, raw := range f.sent {
		var payload struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatalf("the send body is not JSON: %v\n%s", err, raw)
		}
		out = append(out, payload.Text)
	}
	return out
}

// newTelegramWithFakeAPI returns a channel wired to a fake Bot API, with its
// bot already created.
func newTelegramWithFakeAPI(t *testing.T) (*TelegramChannel, *fakeTelegramAPI) {
	t.Helper()
	api := &fakeTelegramAPI{}
	srv := api.server(t)

	ch := NewTelegramChannel(bus.NewMessageBus(), &config.TelegramConfig{
		Token:  "test-token",
		APIURL: srv.URL,
	})
	bot, err := ch.createBot(context.Background())
	if err != nil {
		t.Fatalf("creating the bot against the fake API failed: %v", err)
	}
	ch.bot = bot
	return ch, api
}

// The reply that started this: a Proxmox container roster with eight
// columns, sent over Telegram and read on a phone.
const telegramRoster = "## Proxmox Containers — 20 total, 14 running\n" +
	"\n" +
	"| CTID | Name | OS | vCPU | RAM | Disk | IP | Notes |\n" +
	"|------|------|----|------|-----|------|----|----|\n" +
	"| 102 | immich | Debian | 1 | 3.6 GB | 20 GB | .101 | Photo mgmt, NAS mount |\n" +
	"| 118 | ai-groot | Debian | 3 | 16 GB | 40 GB | DHCP | AI workloads, cgroup-capped |\n"

// A table sent over Telegram has to arrive as something a phone can read:
// no rows of pipes, and every column name still attached to its value.
func TestTelegramChannel_SendRendersATableForAPhone(t *testing.T) {
	ch, api := newTelegramWithFakeAPI(t)

	err := ch.Send(bus.OutboundMessage{
		Content:   telegramRoster,
		Channel:   "telegram",
		ChannelID: "42",
		// The gateway sends its replies as Markdown, and the channel renders
		// Markdown for the phone it is going to.
		Metadata: map[string]any{"parse_mode": "markdown"},
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	sent := api.sentMessages(t)
	if len(sent) != 1 {
		t.Fatalf("expected one message, got %d: %v", len(sent), sent)
	}
	text := sent[0]

	if strings.Contains(text, "|---") || strings.Contains(text, "| CTID |") {
		t.Errorf("the table arrived as pipe rows:\n%s", text)
	}
	for _, want := range []string{"CTID", "Name", "immich", "3.6 GB", "Photo mgmt"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing from the message Telegram received:\n%s", want, text)
		}
	}
}

// The heading has to arrive bold, which means the message is sent as HTML
// with the marker converted -- not as literal asterisks.
func TestTelegramChannel_SendRendersAHeadingAsBold(t *testing.T) {
	ch, api := newTelegramWithFakeAPI(t)

	err := ch.Send(bus.OutboundMessage{
		Content:   "## Proxmox Containers\n\nAll of them are up.\n",
		Channel:   "telegram",
		ChannelID: "42",
		Metadata:  map[string]any{"parse_mode": "markdown"},
	})
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	sent := api.sentMessages(t)
	if len(sent) != 1 {
		t.Fatalf("expected one message, got %d: %v", len(sent), sent)
	}
	if !strings.Contains(sent[0], "<b>Proxmox Containers</b>") {
		t.Errorf("the heading is not bold in the message Telegram received:\n%s", sent[0])
	}
	if strings.Contains(sent[0], "## Proxmox Containers") {
		t.Errorf("the heading arrived as literal markup:\n%s", sent[0])
	}
}

// The CLI's answer is the canonical answer -- a terminal reads Markdown as it
// should -- and that is the format package's own test, on the format package.
func TestFormat_TheRenderersArePerChannel(t *testing.T) {
	if format.CLI().Channel() != "cli" {
		t.Fatalf("the CLI renderer's channel is %q, want %q", format.CLI().Channel(), "cli")
	}
	if format.Telegram().Channel() != "telegram" {
		t.Fatalf("the Telegram renderer's channel is %q, want %q", format.Telegram().Channel(), "telegram")
	}
	if format.Discord().Channel() != "discord" {
		t.Fatalf("the Discord renderer's channel is %q, want %q", format.Discord().Channel(), "discord")
	}
}
