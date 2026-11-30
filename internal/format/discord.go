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

// discordRenderer renders a reply for Discord.
//
// Discord renders a narrow subset of Markdown and has an embed: a title, a
// description and named fields. A structured answer is an embed; a plain one
// is a message. Either way the text is the canonical Markdown, because
// Discord's own renderer already reads the subset it understands.
type discordRenderer struct{}

func (discordRenderer) Render(markdown string) Message {
	return Message{Text: markdown, Embed: discordEmbed(markdown)}
}

func (discordRenderer) Channel() string { return "discord" }

// discordEmbed builds an embed for a structured reply, and returns nil when
// the reply is not structured enough to deserve one.
//
// "Structured" means the reply has headings, or a table. A paragraph with
// bold words in it is a message, not an embed: an embed for every reply
// turns the channel into a wall of boxes.
func discordEmbed(markdown string) *Embed {
	trimmed := strings.TrimSpace(markdown)
	if trimmed == "" {
		return nil
	}

	lines := strings.Split(trimmed, "\n")
	hasHeading := false
	hasTable := false
	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "#") {
			hasHeading = true
		}
		if strings.HasPrefix(trimmedLine, "|") {
			hasTable = true
		}
	}
	if !hasHeading && !hasTable {
		return nil
	}

	embed := &Embed{}
	var description strings.Builder
	var currentName string
	var currentValue strings.Builder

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

	inFence := false
	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		if strings.HasPrefix(trimmedLine, "```") {
			inFence = !inFence
		}

		// A table is a block of text, not a set of fields: Discord renders it
		// in a code block, which keeps the columns in line. It belongs to
		// the section it appears under.
		if strings.HasPrefix(trimmedLine, "|") && !inFence {
			if currentName != "" {
				currentValue.WriteString("\n")
				currentValue.WriteString(line)
				continue
			}
			description.WriteString(line)
			description.WriteString("\n")
			continue
		}

		if inFence {
			if currentName != "" {
				currentValue.WriteString("\n")
				currentValue.WriteString(line)
				continue
			}
			description.WriteString(line)
			description.WriteString("\n")
			continue
		}

		if strings.HasPrefix(trimmedLine, "#") {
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

		if currentName != "" {
			if currentValue.Len() > 0 {
				currentValue.WriteString("\n")
			}
			currentValue.WriteString(line)
			continue
		}
		if description.Len() > 0 {
			description.WriteString("\n")
		}
		description.WriteString(line)
	}
	flush()

	embed.Description = strings.TrimSpace(description.String())

	if embed.Title == "" && embed.Description == "" && len(embed.Fields) == 0 {
		return nil
	}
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

// embedTotal is the number of characters an embed spends.
func embedTotal(e *Embed) int {
	total := len(e.Title) + len(e.Description) + len(e.Footer)
	for _, f := range e.Fields {
		total += len(f.Name) + len(f.Value)
	}
	return total
}
