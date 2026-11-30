package agent

import "github.com/bigknoxy/joshbot/internal/format"

// channelHintFor returns the hint for a channel, and an empty string for a
// channel that needs none.
//
// The hint belongs to the renderer: the renderer is the one thing that knows
// how a channel shows a reply, so a second copy of the channel vocabulary
// here would be a second thing to keep in step with it.
//
// The CLI is deliberately absent: the terminal renders Markdown as it should,
// and the hint would only make the model write less than the terminal can
// show.
func channelHintFor(channel string) string {
	return format.For(channel).Hint()
}
