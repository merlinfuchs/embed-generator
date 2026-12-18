package actions

import "github.com/disgoorg/disgo/discord"

// RenderText replaces every string of the message that variables can be used in with what render
// returns for it. Both variable engines go through this, so they cover the same fields.
func (m *MessageWithActions) RenderText(render func(string) (string, error)) error {
	r := textRenderer(render)

	if err := r.text(&m.Content); err != nil {
		return err
	}
	if err := r.text(&m.Username); err != nil {
		return err
	}
	if err := r.text(&m.AvatarURL); err != nil {
		return err
	}

	for i := range m.Embeds {
		if err := r.embed(&m.Embeds[i].Embed); err != nil {
			return err
		}
	}

	if m.Poll != nil {
		if err := r.poll(m.Poll); err != nil {
			return err
		}
	}

	return r.components(m.Components)
}

type textRenderer func(string) (string, error)

func (r textRenderer) text(text *string) error {
	rendered, err := r(*text)
	if err != nil {
		return err
	}
	*text = rendered
	return nil
}

func (r textRenderer) texts(texts ...*string) error {
	for _, text := range texts {
		if err := r.text(text); err != nil {
			return err
		}
	}
	return nil
}

// optionalText renders text that may be missing, which stays missing.
func (r textRenderer) optionalText(text **string) error {
	if *text == nil {
		return nil
	}

	rendered, err := r(**text)
	if err != nil {
		return err
	}
	*text = &rendered
	return nil
}

// poll renders the question and the answers of a poll in place.
func (r textRenderer) poll(poll *Poll) error {
	if err := r.optionalText(&poll.Question.Text); err != nil {
		return err
	}
	for i := range poll.Answers {
		if err := r.optionalText(&poll.Answers[i].PollMedia.Text); err != nil {
			return err
		}
	}
	return nil
}

// embed renders every string of one embed in place. Everything below takes a pointer: ranging
// over the slices by value rendered a copy and threw it away, so nothing outside the message
// content ever came out templated.
func (r textRenderer) embed(embed *discord.Embed) error {
	if err := r.texts(&embed.Title, &embed.Description, &embed.URL); err != nil {
		return err
	}

	if embed.Author != nil {
		if err := r.texts(&embed.Author.Name, &embed.Author.URL, &embed.Author.IconURL); err != nil {
			return err
		}
	}

	if embed.Footer != nil {
		if err := r.texts(&embed.Footer.Text, &embed.Footer.IconURL); err != nil {
			return err
		}
	}

	if embed.Image != nil {
		if err := r.text(&embed.Image.URL); err != nil {
			return err
		}
	}

	if embed.Thumbnail != nil {
		if err := r.text(&embed.Thumbnail.URL); err != nil {
			return err
		}
	}

	for i := range embed.Fields {
		if err := r.texts(&embed.Fields[i].Name, &embed.Fields[i].Value); err != nil {
			return err
		}
	}

	return nil
}

func (r textRenderer) components(components []ComponentWithActions) error {
	for i := range components {
		if err := r.component(&components[i]); err != nil {
			return err
		}
	}

	return nil
}

// component renders one component and everything nested under it. Components v2 puts the text of
// a message inside containers and sections, so this has to recurse to reach it.
func (r textRenderer) component(component *ComponentWithActions) error {
	err := r.texts(
		&component.Label,
		&component.URL,
		&component.Placeholder,
		&component.Content,
		&component.Description,
	)
	if err != nil {
		return err
	}

	for i := range component.Options {
		if err := r.texts(&component.Options[i].Label, &component.Options[i].Description); err != nil {
			return err
		}
	}

	for _, media := range []*UnfurledMediaItem{component.Media, component.File} {
		if media == nil {
			continue
		}
		if err := r.text(&media.URL); err != nil {
			return err
		}
	}

	for i := range component.Items {
		item := &component.Items[i]
		if err := r.texts(&item.Media.URL, &item.Description, &item.Label); err != nil {
			return err
		}
		if err := r.components(item.Components); err != nil {
			return err
		}
	}

	if component.Accessory != nil {
		if err := r.component(component.Accessory); err != nil {
			return err
		}
	}

	for i := range component.Groups {
		group := &component.Groups[i]
		if err := r.text(&group.Label); err != nil {
			return err
		}
		if err := r.components(group.Components); err != nil {
			return err
		}
	}

	return r.components(component.Components)
}
