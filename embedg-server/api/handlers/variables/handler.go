package variables

import (
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/variables"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"gopkg.in/guregu/null.v4"
)

type VariablesHandler struct {
	am         *access.AccessManager
	guildState *guildstate.Provider
}

func New(am *access.AccessManager, guildState *guildstate.Provider) *VariablesHandler {
	return &VariablesHandler{am: am, guildState: guildState}
}

// HandleGetVariables lists the variables of a scope for the editor's picker. They're the same for
// every server, so it needs no login.
func (h *VariablesHandler) HandleGetVariables(c *fiber.Ctx) error {
	scope, err := variables.ParseScope(c.Query("scope"))
	if err != nil {
		return handlers.BadRequest("invalid_scope", "Scope must be webhook, message, component, command or form.")
	}

	fns := make([]wire.VariableFunctionWire, len(variables.Functions))
	for i, f := range variables.Functions {
		fns[i] = wire.VariableFunctionWire{Name: f.Name, Signature: f.Signature, Description: f.Desc}
	}

	return c.JSON(wire.GetVariablesResponseWire{
		Success: true,
		Data: wire.VariablesWire{
			Variables: variablesToWire(variables.VariablesFor(scope)),
			Functions: fns,
		},
	})
}

func variablesToWire(vars []variables.Variable) []wire.VariableWire {
	res := make([]wire.VariableWire, len(vars))
	for i, v := range vars {
		res[i] = wire.VariableWire{
			Name:        v.Name,
			Description: v.Desc,
			Type:        v.Type,
			Fields:      variablesToWire(v.Fields),
		}
	}
	return res
}

// HandlePreviewVariables fills in the placeholders of a message's texts for the editor's preview,
// with the values of the server and channel it's sent to and the logged in user as the member who
// uses it. What only exists when the message is sent, like command options, shows as its name in
// brackets.
func (h *VariablesHandler) HandlePreviewVariables(c *fiber.Ctx, req wire.VariablesPreviewRequestWire) error {
	// Validate has checked the scope.
	scope := variables.Scope(req.Scope)

	src := variables.NewSource(c.UserContext(), h.guildState)
	var providers []variables.Provider
	if req.GuildID.Valid && scope != variables.ScopeWebhook {
		sess, _ := c.Locals("session").(*session.Session)
		if sess == nil {
			return handlers.Unauthorized("missing_session", "Log in to preview the variables of a server.")
		}

		guildID := req.GuildID.ID
		if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityAny); err != nil {
			return err
		}
		providers = append(providers, variables.NewGuildProvider(src, guildID, nil))

		if req.ChannelID.Valid {
			channel, err := h.am.CheckChannelAccessForRequestInGuild(c, req.ChannelID.ID, guildID, model.CapabilityAny)
			if err != nil {
				return err
			}
			providers = append(providers, variables.NewChannelProvider(src, req.ChannelID.ID, channel))
		}

		if scope != variables.ScopeMessage {
			member, err := h.am.GetMemberForUser(c.UserContext(), sess, guildID)
			if err != nil {
				return err
			}
			providers = append(providers, variables.NewMemberProvider(src, guildID, *member))
		}
	}
	providers = append(providers, variables.NewPlaceholderProvider(scope))
	vars := variables.NewContext(providers...)

	texts := make([][]wire.PlaceholderPreviewWire, len(req.Texts))
	for i, text := range req.Texts {
		previews := vars.Preview(text)
		texts[i] = make([]wire.PlaceholderPreviewWire, len(previews))
		for j, p := range previews {
			texts[i][j] = wire.PlaceholderPreviewWire{
				Start:   p.Start,
				End:     p.End,
				Value:   null.StringFromPtr(p.Value),
				StandIn: p.StandIn,
				Reason:  p.Reason,
				Detail:  p.Detail,
			}
		}
	}
	if err := src.Err(); err != nil {
		return fmt.Errorf("failed to preview variables: %w", err)
	}

	return c.JSON(wire.VariablesPreviewResponseWire{
		Success: true,
		Data:    wire.VariablesPreviewWire{Texts: texts},
	})
}

// HandleConvertVariables converts a message, or the actions of a command or form, from the old
// {{ }} variables to the new ones, for the editor's Convert button. It reads and stores nothing,
// so it needs no login.
func (h *VariablesHandler) HandleConvertVariables(c *fiber.Ctx, req wire.VariablesConvertRequestWire) error {
	// Validate has checked that exactly one is set.
	isMessage := req.IsMessage()
	convert, raw := variables.ConvertLegacyActionSetJSON, req.ActionSet
	if isMessage {
		convert, raw = variables.ConvertLegacyMessageJSON, req.Message
	}

	// A value already on the new variables has nothing to convert either.
	res, ok, err := convert(raw)
	if errors.Is(err, variables.ErrNotConvertible) || (err == nil && !ok) {
		return c.JSON(wire.VariablesConvertResponseWire{
			Success: true,
			Data:    wire.VariablesConvertWire{},
		})
	}
	if err != nil {
		return handlers.BadRequest("invalid_body", err.Error())
	}

	data := wire.VariablesConvertWire{Convertible: true}
	if isMessage {
		data.Message = res
	} else {
		data.ActionSet = res
	}
	return c.JSON(wire.VariablesConvertResponseWire{Success: true, Data: data})
}
