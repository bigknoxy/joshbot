package format

import (
	"strings"
)

// Discord's embed limits. A reply that does not fit inside them is sent as
// messages instead: a truncated embed is a reply with a hole in it.
const (
	discordEmbedTitleLimit       = 256
	discordEmbedDescriptionLimit = 4096
	discordEmbedFieldNameLimit   = 256
	discordEmbedFieldValueLimit  = 1024
	discordEmbedFieldLimit       = 25
	discordEmbedTotalLimit       = 6000
)

// discordWidth is the width a prose line is wrapped to. Discord reads a
// reply in a phone bubble as often as in a desktop window, and a client
// wraps a long line wherever it happens to end -- which is not the same as
// a line the reader can scan.
const discordWidth = 42

// discordRenderer renders a reply for Discord.
//
// Discord renders a narrow subset of Markdown and has an embed: a title, a
// description and named fields. A structured answer is an embed; a plain one
// is a message. Either way the text is the canonical Markdown, because
// Discord's own renderer already reads the subset it understands.
type discordRenderer struct{}

func (discordRenderer) Render(markdown string) Message {
	return Message{Text: renderDiscordText(markdown), Embed: discordEmbed(markdown)}
}

// renderDiscordText wraps the prose of a reply to a width a Discord reader
// can scan.
//
// The text is otherwise the canonical Markdown: Discord renders the subset
// it understands, and a table in it keeps its pipes. Only the prose is
// wrapped, and a line inside a code fence is left exactly as it was --
// wrapping code changes what it means.
func renderDiscordText(markdown string) string {
	lines := strings.Split(markdown, "\n")
	out := make([]string, 0, len(lines))
	inFence := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
		}
		if inFence {
			out = append(out, line)
			continue
		}
		out = append(out, wrapLineAt(line, discordWidth))
	}
	return strings.Join(out, "\n")
}

func (discordRenderer) Channel() string { return "discord" }

// Hint tells the model where its reply is going, so it can write the answer
// for that place instead of for a terminal.
//
// The hint is a nudge, not a contract: the renderers are what guarantee the
// shape. A model that ignores the hint still gets a readable reply.
func (discordRenderer) Hint() string {
	return "You are replying on Discord, where the reader is in a chat window. " +
		"Keep lines short and use a heading per section: a structured answer is " +
		"rendered as an embed, and an embed without headings is just a wall of " +
		"text."
}

// discordEmbed builds an embed for a structured reply, and returns nil when
// the reply is not structured enough to deserve one.
//
// "Structured" means the reply has headings, or a table. A paragraph with
// bold words in it is a message, not an embed: an embed for every reply
// turns the channel into a wall of boxes.
//
// The classification and the build are one pass. A second, fence-blind copy
// of the heading rule disagreed with the builder: a plain answer whose only
// heading-looking line was inside a code fence was classified as structured
// and arrived as an embed with an empty title.
func discordEmbed(markdown string) *Embed {
	trimmed := strings.TrimSpace(markdown)
	if trimmed == "" {
		return nil
	}

	lines := strings.Split(trimmed, "\n")

	embed := &Embed{}
	var description strings.Builder
	var currentName string
	var currentValue strings.Builder

	hasHeading := false
	hasTable := false
	inFence := false
	inTable := false

	// write appends a line to the section that is currently open: the field
	// under the last heading, or the description when there is no field.
	write := func(line string) {
		if currentName != "" {
			if currentValue.Len() > 0 {
				currentValue.WriteString("\n")
			}
			currentValue.WriteString(line)
			return
		}
		if description.Len() > 0 {
			description.WriteString("\n")
		}
		description.WriteString(line)
	}

	flush := func() {
		value := strings.TrimSpace(currentValue.String())
		if currentName != "" && value != "" {
			embed.Fields = append(embed.Fields, EmbedField{
				Name:  currentName,
				Value: value,
			})
		}
		currentName = ""
		currentValue.Reset()
	}

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// A table ends where the rows end. The code fence that holds it is
		// closed before the next line is written, so the block does not run
		// on into the prose under it.
		if inTable && !(strings.HasPrefix(trimmedLine, "|") && !inFence) {
			inTable = false
			write("```")
		}

		if strings.HasPrefix(trimmedLine, "```") {
			inFence = !inFence
		}

		// A table is a block of text, not a set of fields. Discord has no
		// table syntax, so the rows go out in a code block: that keeps the
		// columns in line, which is the whole reason a table is a table.
		if strings.HasPrefix(trimmedLine, "|") && !inFence {
			hasTable = true
			if !inTable {
				inTable = true
				write("```")
			}
			write(line)
			continue
		}

		if inFence {
			write(line)
			continue
		}

		if strings.HasPrefix(trimmedLine, "#") {
			hasHeading = true
			flush()
			text := strings.TrimSpace(strings.TrimLeft(trimmedLine, "#"))
			if embed.Title == "" && text != "" {
				// The title is not truncated. Every other part of the embed
				// that does not fit makes the whole embed nil, and a
				// truncated title is a reply with a hole in it: the reader
				// sees a heading that stops mid-word and nobody records
				// that anything was lost.
				embed.Title = text
				continue
			}
			currentName = text
			continue
		}

		if trimmedLine == "" {
			continue
		}

		write(wrapLineAt(line, discordWidth))
	}
	if inTable {
		write("```")
	}
	flush()

	if !hasHeading && !hasTable {
		return nil
	}

	embed.Description = strings.TrimSpace(description.String())

	if embed.Title == "" && embed.Description == "" && len(embed.Fields) == 0 {
		return nil
	}

	// The content is placed against the bucket that can hold it. A section
	// whose body does not fit a field is split across fields rather than
	// throwing the whole embed away: the embed limits are larger than the
	// message limit, so whether a long structured answer arrives as an
	// embed must not depend on the heading depth the model happened to
	// choose.
	embed.Description, embed.Fields = discordPlace(embed.Description, embed.Fields)

	// An embed is used only when the whole reply fits inside Discord's
	// limits. A truncated embed is a reply with a hole in it; a reply that
	// does not fit goes out as messages, where every word survives.
	if len(embed.Title) > discordEmbedTitleLimit {
		return nil
	}
	if len(embed.Description) > discordEmbedDescriptionLimit {
		return nil
	}
	if len(embed.Fields) > discordEmbedFieldLimit {
		return nil
	}
	for _, f := range embed.Fields {
		if len(f.Name) > discordEmbedFieldNameLimit || len(f.Value) > discordEmbedFieldValueLimit {
			return nil
		}
	}
	if embedTotal(embed) > discordEmbedTotalLimit {
		return nil
	}
	return embed
}

// discordPlace moves content that does not fit its bucket into one that
// does. The description that does not fit becomes a field, and a field value
// that does not fit is split across fields of the same name.
func discordPlace(description string, fields []EmbedField) (string, []EmbedField) {
	if len(description) > discordEmbedDescriptionLimit {
		head := description[:discordEmbedDescriptionLimit]
		rest := strings.TrimSpace(description[discordEmbedDescriptionLimit:])
		fields = append(fields, EmbedField{Name: "Details", Value: rest})
		description = strings.TrimSpace(head)
	}

	out := make([]EmbedField, 0, len(fields))
	for _, f := range fields {
		if len(f.Value) <= discordEmbedFieldValueLimit {
			out = append(out, f)
			continue
		}
		// A long section becomes several fields of the same name: Discord
		// stacks them in order, so the reader sees one section that
		// continues rather than one section that stops in the middle.
		parts := splitAtLimit(f.Value, discordEmbedFieldValueLimit)
		for i, part := range parts {
			name := f.Name
			if i > 0 {
				name = f.Name + " (continued)"
			}
			out = append(out, EmbedField{Name: name, Value: part})
		}
	}
	return description, out
}

// splitAtLimit splits a string into pieces of at most limit characters,
// breaking at a line boundary where there is one.
func splitAtLimit(s string, limit int) []string {
	var parts []string
	for len(s) > limit {
		cut := strings.LastIndex(s[:limit], "\n")
		if cut <= 0 {
			cut = limit
		}
		parts = append(parts, strings.TrimSpace(s[:cut]))
		s = strings.TrimSpace(s[cut:])
	}
	if s != "" {
		parts = append(parts, s)
	}
	return parts
}

// embedTotal is the number of characters an embed spends.
func embedTotal(e *Embed) int {
	total := len(e.Title) + len(e.Description)
	for _, f := range e.Fields {
		total += len(f.Name) + len(f.Value)
	}
	return total
}
