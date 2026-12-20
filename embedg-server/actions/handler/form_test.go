package handler

import (
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func TestBuildFormModal(t *testing.T) {
	modal := buildFormModal(&model.Form{
		ID:    "abc",
		Title: "Report a user",
		Fields: []actions.FormField{
			{Key: "user", Label: "User", Placeholder: "Who?", Required: true, MaxLength: 40},
			{Key: "reason", Label: "Reason", Paragraph: true, MinLength: 10, Value: "Because"},
		},
	})

	if modal.CustomID != "form:abc" || modal.Title != "Report a user" {
		t.Fatalf("unexpected modal %q %q", modal.CustomID, modal.Title)
	}
	if len(modal.Components) != 2 {
		t.Fatalf("expected 2 components, got %d", len(modal.Components))
	}

	first := modal.Components[0].(discord.LabelComponent)
	firstInput := first.Component.(discord.TextInputComponent)
	if first.Label != "User" || firstInput.CustomID != "user" || firstInput.Style != discord.TextInputStyleShort ||
		!firstInput.Required || firstInput.MaxLength != 40 || firstInput.MinLength != nil || firstInput.Placeholder != "Who?" {
		t.Fatalf("unexpected first input %+v", firstInput)
	}

	second := modal.Components[1].(discord.LabelComponent)
	secondInput := second.Component.(discord.TextInputComponent)
	if secondInput.Style != discord.TextInputStyleParagraph || secondInput.Required ||
		secondInput.MinLength == nil || *secondInput.MinLength != 10 || secondInput.Value != "Because" {
		t.Fatalf("unexpected second input %+v", secondInput)
	}
}

func TestBuildFormModalSelects(t *testing.T) {
	modal := buildFormModal(&model.Form{
		ID:    "abc",
		Title: "Pick",
		Fields: []actions.FormField{
			{Key: "u", Type: actions.FormFieldTypeUser, Label: "User", Required: true, Placeholder: "Who?"},
			{Key: "r", Type: actions.FormFieldTypeRole, Label: "Roles", MaxValues: 3},
			{Key: "m", Type: actions.FormFieldTypeMentionable, Label: "Mention", Required: true, MaxValues: 25},
			{Key: "c", Type: actions.FormFieldTypeChannel, Label: "Channel"},
		},
	})

	user := modal.Components[0].(discord.LabelComponent).Component.(discord.UserSelectMenuComponent)
	if user.CustomID != "u" || !user.Required || user.Placeholder != "Who?" ||
		user.MinValues == nil || *user.MinValues != 1 || user.MaxValues != 1 {
		t.Fatalf("unexpected user select %+v", user)
	}

	role := modal.Components[1].(discord.LabelComponent).Component.(discord.RoleSelectMenuComponent)
	if role.Required || role.MinValues == nil || *role.MinValues != 0 || role.MaxValues != 3 {
		t.Fatalf("unexpected role select %+v", role)
	}

	mentionable := modal.Components[2].(discord.LabelComponent).Component.(discord.MentionableSelectMenuComponent)
	if mentionable.MinValues == nil || *mentionable.MinValues != 1 || mentionable.MaxValues != 25 {
		t.Fatalf("unexpected mentionable select %+v", mentionable)
	}

	channel := modal.Components[3].(discord.LabelComponent).Component.(discord.ChannelSelectMenuComponent)
	if channel.CustomID != "c" || channel.MaxValues != 1 {
		t.Fatalf("unexpected channel select %+v", channel)
	}
}

func TestSubmittedFormValues(t *testing.T) {
	fields := []actions.FormField{
		{Key: "reason", Label: "Reason"},
		{Key: "who", Type: actions.FormFieldTypeUser},
		{Key: "roles", Type: actions.FormFieldTypeRole},
		{Key: "both", Type: actions.FormFieldTypeMentionable},
		{Key: "where", Type: actions.FormFieldTypeChannel},
		{Key: "nobody", Type: actions.FormFieldTypeUser},
	}

	label := func(c discord.LabelSubComponent) discord.LayoutComponent {
		return discord.LabelComponent{Label: "x", Component: c}
	}
	values, ids := submittedFormValues(formAnswers(fields, discord.ModalSubmitInteractionData{
		CustomID: "form:abc",
		Components: []discord.LayoutComponent{
			label(discord.TextInputComponent{CustomID: "reason", Value: "spam"}),
			label(discord.UserSelectMenuComponent{CustomID: "who", Values: []snowflake.ID{1, 2}}),
			label(discord.RoleSelectMenuComponent{CustomID: "roles", Values: []snowflake.ID{3}}),
			label(discord.MentionableSelectMenuComponent{CustomID: "both", Values: []snowflake.ID{4, 5}}),
			label(discord.ChannelSelectMenuComponent{CustomID: "where", Values: []snowflake.ID{6}}),
			label(discord.UserSelectMenuComponent{CustomID: "nobody"}),
		},
		Resolved: discord.ResolvedData{
			Roles: map[snowflake.ID]discord.Role{5: {}},
		},
	}))

	want := map[string]string{
		"reason": "spam",
		"who":    "<@1> <@2>",
		"roles":  "<@&3>",
		"both":   "<@4> <@&5>",
		"where":  "<#6>",
		"nobody": "",
	}
	for k, v := range want {
		if values[k] != v {
			t.Errorf("value %q: want %q, got %q", k, v, values[k])
		}
	}

	wantIDs := map[string]string{"who": "1 2", "roles": "3", "both": "4 5", "where": "6", "nobody": ""}
	for k, v := range wantIDs {
		if ids[k] != v {
			t.Errorf("ids %q: want %q, got %q", k, v, ids[k])
		}
	}
	if _, ok := ids["reason"]; ok {
		t.Errorf("text fields have no IDs")
	}
}

func TestBuildFormOptionFields(t *testing.T) {
	opts := []actions.FormFieldOption{
		{Label: "Bug", Value: "bug", Description: "Something broke", Default: true},
		{Label: "Idea", Value: "idea"},
		{Label: "Other", Value: "other"},
	}
	modal := buildFormModal(&model.Form{ID: "a", Title: "t", Fields: []actions.FormField{
		{Key: "s", Type: actions.FormFieldTypeSelect, Label: "S", Required: true, Options: opts, MaxValues: 2, Placeholder: "Pick"},
		{Key: "r", Type: actions.FormFieldTypeRadio, Label: "R", Required: true, Options: opts},
		{Key: "c", Type: actions.FormFieldTypeCheckboxes, Label: "C", Options: opts},
		{Key: "b", Type: actions.FormFieldTypeCheckbox, Label: "B", Default: true},
	}})

	sel := modal.Components[0].(discord.LabelComponent).Component.(discord.StringSelectMenuComponent)
	if len(sel.Options) != 3 || sel.Options[0].Value != "bug" || !sel.Options[0].Default || sel.Options[0].Description != "Something broke" ||
		sel.MaxValues != 2 || sel.MinValues == nil || *sel.MinValues != 1 || sel.Placeholder != "Pick" || !sel.Required {
		t.Fatalf("unexpected select %+v", sel)
	}

	radio := modal.Components[1].(discord.LabelComponent).Component.(discord.RadioGroupComponent)
	if len(radio.Options) != 3 || !radio.Required || !radio.Options[0].Default || radio.CustomID != "r" {
		t.Fatalf("unexpected radio %+v", radio)
	}

	boxes := modal.Components[2].(discord.LabelComponent).Component.(discord.CheckboxGroupComponent)
	if len(boxes.Options) != 3 || boxes.MaxValues != 3 || boxes.MinValues == nil || *boxes.MinValues != 0 || boxes.Required {
		t.Fatalf("unexpected checkboxes %+v", boxes)
	}

	box := modal.Components[3].(discord.LabelComponent).Component.(discord.CheckboxComponent)
	if box.CustomID != "b" || !box.Default {
		t.Fatalf("unexpected checkbox %+v", box)
	}
}

func TestSubmittedOptionFields(t *testing.T) {
	opts := []actions.FormFieldOption{{Label: "Bug", Value: "bug"}, {Label: "Idea", Value: "idea"}}
	fields := []actions.FormField{
		{Key: "s", Type: actions.FormFieldTypeSelect, Options: opts},
		{Key: "r", Type: actions.FormFieldTypeRadio, Options: opts},
		{Key: "norad", Type: actions.FormFieldTypeRadio, Options: opts},
		{Key: "c", Type: actions.FormFieldTypeCheckboxes, Options: opts},
		{Key: "yes", Type: actions.FormFieldTypeCheckbox},
		{Key: "no", Type: actions.FormFieldTypeCheckbox},
	}
	idea := "idea"
	label := func(c discord.LabelSubComponent) discord.LayoutComponent {
		return discord.LabelComponent{Label: "x", Component: c}
	}
	values, ids := submittedFormValues(formAnswers(fields, discord.ModalSubmitInteractionData{
		Components: []discord.LayoutComponent{
			label(discord.StringSelectMenuComponent{CustomID: "s", Values: []string{"bug", "gone"}}),
			label(discord.RadioGroupComponent{CustomID: "r", Value: &idea}),
			label(discord.RadioGroupComponent{CustomID: "norad"}),
			label(discord.CheckboxGroupComponent{CustomID: "c", Values: []string{"idea", "bug"}}),
			label(discord.CheckboxComponent{CustomID: "yes", Value: true}),
			label(discord.CheckboxComponent{CustomID: "no"}),
		},
	}))

	want := map[string]string{"s": "Bug, gone", "r": "Idea", "norad": "", "c": "Idea, Bug", "yes": "Yes", "no": "No"}
	for k, v := range want {
		if values[k] != v {
			t.Errorf("value %q: want %q, got %q", k, v, values[k])
		}
	}
	wantIDs := map[string]string{"s": "bug, gone", "r": "idea", "norad": "", "c": "idea, bug", "yes": "true", "no": "false"}
	for k, v := range wantIDs {
		if ids[k] != v {
			t.Errorf("ids %q: want %q, got %q", k, v, ids[k])
		}
	}
}

func TestFormColorFields(t *testing.T) {
	blurple := 0x5865F2
	fields := []actions.FormField{
		{Key: "picked", Label: "Color", Type: actions.FormFieldTypeColor, Required: true, DefaultColor: &blurple},
		{Key: "unset", Label: "Other color", Type: actions.FormFieldTypeColor},
	}

	modal := buildFormModal(&model.Form{ID: "abc", Title: "Colors", Fields: fields})
	picker := modal.Components[0].(discord.LabelComponent).Component.(discord.ColorPickerComponent)
	if picker.CustomID != "picked" || !picker.Required || picker.Default == nil || *picker.Default != blurple {
		t.Fatalf("unexpected color picker %+v", picker)
	}
	if optional := modal.Components[1].(discord.LabelComponent).Component.(discord.ColorPickerComponent); optional.Required || optional.Default != nil {
		t.Fatalf("unexpected optional color picker %+v", optional)
	}

	red := 0xFF0000
	label := func(c discord.LabelSubComponent) discord.LayoutComponent {
		return discord.LabelComponent{Label: "x", Component: c}
	}
	answers := formAnswers(fields, discord.ModalSubmitInteractionData{
		Components: []discord.LayoutComponent{
			label(discord.ColorPickerComponent{CustomID: "picked", Value: &red}),
			label(discord.ColorPickerComponent{CustomID: "unset"}),
		},
	})
	values, ids := submittedFormValues(answers)
	if values["picked"] != "#ff0000" || ids["picked"] != "16711680" {
		t.Errorf("unexpected picked color %q, %q", values["picked"], ids["picked"])
	}
	if v, ok := ids["unset"]; values["unset"] != "" || !ok || v != "" {
		t.Errorf("unexpected unset color %q, %q", values["unset"], v)
	}
	if a := answers[1]; a.ids == nil {
		t.Error("an unset color should have an empty list of IDs")
	}
}

func TestFormSubmission(t *testing.T) {
	interaction := mustInteraction(t, `{"id":"1","application_id":"2","type":5,"token":"t","version":1,
		"guild_id":"10","channel":{"id":"11","type":0},
		"member":{"user":{"id":"12","username":"ana","global_name":"Ana"},"roles":[],"permissions":"0"},
		"data":{"custom_id":"form:f1","components":[]}}`)
	form := &model.Form{ID: "f1", GuildID: 10, Name: "Report"}
	answers := []formAnswer{
		{field: actions.FormField{Key: "reason", Label: "Reason"}, value: "spam"},
		{field: actions.FormField{Key: "who", Label: "Who", Type: actions.FormFieldTypeUser}, value: "<@1> <@2>", ids: []string{"1", "2"}},
	}

	sub := formSubmission(form, interaction, answers)
	if sub.GuildID != "10" || sub.ChannelID != "11" || sub.User.ID != "12" || sub.User.GlobalName != "Ana" {
		t.Fatalf("unexpected submission %+v", sub)
	}
	if f := sub.Fields[0]; f.Type != actions.FormFieldTypeText || f.Value != "spam" || f.IDs == nil || len(f.IDs) != 0 {
		t.Fatalf("unexpected text field %+v", f)
	}
	if f := sub.Fields[1]; f.Type != actions.FormFieldTypeUser || f.Value != "<@1> <@2>" || len(f.IDs) != 2 {
		t.Fatalf("unexpected user field %+v", f)
	}
}

func TestBuildFormModalTextDisplay(t *testing.T) {
	modal := buildFormModal(&model.Form{
		ID:    "abc",
		Title: "Report a user",
		Fields: []actions.FormField{
			{Type: actions.FormFieldTypeTextDisplay, Content: "**Read the rules first.**"},
			{Key: "reason", Label: "Reason"},
		},
	})

	if len(modal.Components) != 2 {
		t.Fatalf("expected 2 components, got %d", len(modal.Components))
	}
	display := modal.Components[0].(discord.TextDisplayComponent)
	if display.Content != "**Read the rules first.**" {
		t.Fatalf("unexpected text display %+v", display)
	}
	if _, ok := modal.Components[1].(discord.LabelComponent); !ok {
		t.Fatalf("expected the input after the text display, got %T", modal.Components[1])
	}
}

func TestFormAnswersSkipTextDisplays(t *testing.T) {
	fields := []actions.FormField{
		{Type: actions.FormFieldTypeTextDisplay, Content: "Hi"},
		{Key: "reason", Label: "Reason"},
	}
	answers := formAnswers(fields, discord.ModalSubmitInteractionData{
		CustomID: "form:abc",
		Components: []discord.LayoutComponent{
			discord.LabelComponent{Label: "Reason", Component: discord.TextInputComponent{CustomID: "reason", Value: "spam"}},
		},
	})
	if len(answers) != 1 || answers[0].field.Key != "reason" || answers[0].value != "spam" {
		t.Fatalf("unexpected answers %+v", answers)
	}
}

func TestFormFileFields(t *testing.T) {
	fields := []actions.FormField{
		{Key: "proof", Label: "Proof", Type: actions.FormFieldTypeFile, Required: true, MaxValues: 3, FileTypes: []string{"image", ".pdf"}},
		{Key: "extra", Label: "Extra", Type: actions.FormFieldTypeFile},
	}

	modal := buildFormModal(&model.Form{ID: "abc", Title: "Files", Fields: fields})
	upload := modal.Components[0].(discord.LabelComponent).Component.(discord.FileUploadComponent)
	if upload.CustomID != "proof" || !upload.Required || upload.MinValues == nil || *upload.MinValues != 1 ||
		upload.MaxValues != 3 || len(upload.FileTypes) != 2 || upload.FileTypes[0] != discord.FileTypeGroupImage || upload.FileTypes[1] != ".pdf" {
		t.Fatalf("unexpected file upload %+v", upload)
	}
	optional := modal.Components[1].(discord.LabelComponent).Component.(discord.FileUploadComponent)
	if optional.Required || optional.MinValues == nil || *optional.MinValues != 0 || optional.MaxValues != 1 || optional.FileTypes != nil {
		t.Fatalf("unexpected optional file upload %+v", optional)
	}

	contentType := "image/png"
	label := func(c discord.LabelSubComponent) discord.LayoutComponent {
		return discord.LabelComponent{Label: "x", Component: c}
	}
	answers := formAnswers(fields, discord.ModalSubmitInteractionData{
		Components: []discord.LayoutComponent{
			label(discord.FileUploadComponent{CustomID: "proof", Values: []snowflake.ID{1, 2}}),
			label(discord.FileUploadComponent{CustomID: "extra"}),
		},
		Resolved: discord.ResolvedData{Attachments: map[snowflake.ID]discord.Attachment{
			1: {ID: 1, Filename: "a.png", URL: "https://cdn.example/a.png", ContentType: &contentType, Size: 10},
			2: {ID: 2, Filename: "b.pdf", URL: "https://cdn.example/b.pdf", Size: 20},
		}},
	})
	values, ids := submittedFormValues(answers)
	if values["proof"] != "https://cdn.example/a.png https://cdn.example/b.pdf" || ids["proof"] != "1 2" {
		t.Errorf("unexpected uploaded files %q, %q", values["proof"], ids["proof"])
	}
	if v, ok := ids["extra"]; values["extra"] != "" || !ok || v != "" {
		t.Errorf("unexpected empty upload %q, %q", values["extra"], v)
	}

	interaction := mustInteraction(t, `{"id":"1","application_id":"2","type":5,"token":"t","version":1,
		"guild_id":"10","channel":{"id":"11","type":0},
		"member":{"user":{"id":"12","username":"ana"},"roles":[],"permissions":"0"},
		"data":{"custom_id":"form:abc","components":[]}}`)
	sub := formSubmission(&model.Form{ID: "abc", GuildID: 10, Name: "Files"}, interaction, answers)
	files := sub.Fields[0].Files
	if sub.Fields[0].Type != actions.FormFieldTypeFile || len(files) != 2 ||
		files[0].Filename != "a.png" || files[0].ContentType != "image/png" || files[0].Size != 10 ||
		files[1].ID != "2" || files[1].URL != "https://cdn.example/b.pdf" || files[1].ContentType != "" {
		t.Fatalf("unexpected submitted files %+v", sub.Fields[0])
	}
	if len(sub.Fields[1].Files) != 0 {
		t.Fatalf("unexpected files of an empty upload %+v", sub.Fields[1])
	}
}
