package agent

// channelHints tells the model where its reply is going, so it can write the
// answer for that place instead of for a terminal.
//
// A reply written for a terminal is a good reply in a terminal and a bad one
// on a phone: a Markdown table arrives as a row of pipes the reader cannot
// scan, and a 200-character line arrives as six wrapped fragments. Telling
// the model the channel is cheaper than rendering the wrong shape back into
// something readable.
//
// The hint is a nudge, not a contract: the renderers are what guarantee the
// shape. A model that ignores the hint still gets a readable reply.
var channelHints = map[string]string{
	"telegram": "You are replying on Telegram, where the reader is on a phone. " +
		"Do not use Markdown tables: Telegram has no tables, and a table arrives " +
		"as unreadable rows of pipes. Prefer a short list with one item per line. " +
		"Keep lines short -- under about 60 characters -- because long lines wrap " +
		"badly on a narrow screen.",
	"discord": "You are replying on Discord, where the reader is in a chat window. " +
		"Keep lines short and use a heading per section: a structured answer is " +
		"rendered as an embed, and an embed without headings is just a wall of " +
		"text.",
}

// channelHintFor returns the hint for a channel, and an empty string for a
// channel that needs none. The CLI is deliberately absent: the terminal
// renders Markdown as it should, and the hint would only make the model
// write less than the terminal can show.
func channelHintFor(channel string) string {
	return channelHints[channel]
}
