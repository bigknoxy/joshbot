// Package format renders one canonical Markdown reply into the shape a
// gateway channel can actually show.
//
// The agent always writes the same Markdown. What differs is where the reply
// is read: a terminal can show a table, Telegram cannot, and Discord has an
// embed the others do not. The renderers are the only place that difference
// lives, so the agent's answer stays one thing -- which keeps the session
// history readable, and keeps a message read on Telegram and re-read in the
// CLI the same message.
package format

// Message is one rendered reply: the text a channel sends, plus the embed it
// sends it in when the channel has one and the reply is structured enough to
// deserve it.
type Message struct {
	Text  string
	Embed *Embed
}

// Embed is a channel-native structured message. Discord's embed is the one
// that exists today; Telegram has no equivalent, so its renderer never fills
// this in.
type Embed struct {
	Title       string
	Description string
	Fields      []EmbedField
}

// EmbedField is one named section of an embed.
type EmbedField struct {
	Name  string
	Value string
}

// Renderer turns canonical Markdown into what one channel can show.
type Renderer interface {
	// Render takes canonical Markdown and returns the channel's own shape.
	Render(markdown string) Message
	// Channel is the channel name this renderer serves ("telegram", ...).
	Channel() string
	// Hint tells the model where its reply is going, so it can write the
	// answer for that place instead of for a terminal. An empty hint means
	// the channel needs none.
	Hint() string
}

// Telegram returns the renderer for Telegram.
func Telegram() Renderer { return telegramRenderer{} }

// Discord returns the renderer for Discord.
func Discord() Renderer { return discordRenderer{} }

// CLI returns the renderer for the terminal.
func CLI() Renderer { return cliRenderer{} }

// For returns the renderer for a channel name.
//
// The CLI is the identity renderer: a terminal reads Markdown as it should,
// so the CLI's answer is the canonical answer. An unknown channel gets the
// canonical text too, rather than a guess.
func For(channel string) Renderer {
	if r, ok := renderers[channel]; ok {
		return r
	}
	return identity{}
}

// renderers maps a channel name to its renderer.
var renderers = map[string]Renderer{
	"telegram": telegramRenderer{},
	"discord":  discordRenderer{},
	"cli":      cliRenderer{},
}

// identity renders Markdown unchanged.
type identity struct{}

func (identity) Render(markdown string) Message { return Message{Text: markdown} }
func (identity) Channel() string                { return "identity" }
func (identity) Hint() string                   { return "" }
