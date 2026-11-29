package format

// cliRenderer renders a reply for the terminal.
//
// The CLI is the identity renderer: a terminal reads Markdown as it should.
// A table is the right answer in a terminal, and prose wraps to the window
// the terminal has.
type cliRenderer struct{}

func (cliRenderer) Render(markdown string) Message { return Message{Text: markdown} }

func (cliRenderer) Channel() string { return "cli" }
