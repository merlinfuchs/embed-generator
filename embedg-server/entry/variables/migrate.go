// Package variables moves stored messages and actions from the legacy Go templates to the new
// variables, where that sends the same. See variables.ConvertLegacy for what qualifies.
package variables

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/variables"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres/pgmodel"
)

// Counts are per table. Rows are what contains {{, or for action sets, the messages that have a
// set that does.
type Counts struct {
	Rows      int
	Converted int
	// Kept stay on the legacy engine because a template can't be converted.
	Kept int
	// Already use the new engine, where {{ is just text.
	Already int
	// Edited changed while the migration ran. They aren't written, a next run picks them up.
	Edited int
	// Failed can't be read. Their IDs are printed.
	Failed int
}

func (c Counts) String() string {
	return fmt.Sprintf("%d rows, %d converted, %d kept on the old variables, %d already on the new ones, %d edited during the run, %d failed",
		c.Rows, c.Converted, c.Kept, c.Already, c.Edited, c.Failed)
}

// add counts the result of converting a row, except a conversion, which written counts once it's
// known whether the row could be written. It returns whether the row has to be written.
func (c *Counts) add(out io.Writer, kind, id string, ok bool, err error) bool {
	c.Rows++
	switch {
	case errors.Is(err, variables.ErrNotConvertible):
		c.Kept++
	case err != nil:
		c.Failed++
		fmt.Fprintf(out, "%s %s: %v\n", kind, id, err)
	case !ok:
		c.Already++
	default:
		return true
	}
	return false
}

// written counts a row that converted. It's false when the row changed since it was read.
func (c *Counts) written(written bool) {
	if written {
		c.Converted++
	} else {
		c.Edited++
	}
}

// errEdited rolls back the sets of a message when one of them changed since it was read.
var errEdited = errors.New("edited during the migration")

// Migrate converts what can be converted, or only counts it with dryRun, and prints the counts
// per table to out.
func Migrate(ctx context.Context, pg *postgres.Client, dryRun bool, out io.Writer) error {
	steps := []struct {
		name string
		run  func(context.Context, *postgres.Client, bool, io.Writer) (Counts, error)
	}{
		{"saved_messages", savedMessages},
		{"message_action_sets", messageActionSets},
		{"custom_commands", customCommands},
		{"forms", forms},
	}

	for _, step := range steps {
		counts, err := step.run(ctx, pg, dryRun, out)
		if err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
		fmt.Fprintf(out, "%s: %s\n", step.name, counts)
	}
	if dryRun {
		fmt.Fprintln(out, "Dry run, nothing was changed.")
	}
	return nil
}

// convertRows converts the JSON of each row and writes what converted, unless dryRun. kind names
// a row in what's printed. write reports the rows it changed, 0 when the row was edited since.
func convertRows[R any](
	ctx context.Context,
	kind string,
	rows []R,
	read func(R) (id string, raw []byte),
	convert func([]byte) ([]byte, bool, error),
	write func(ctx context.Context, row R, raw, converted []byte) (int64, error),
	dryRun bool,
	out io.Writer,
) (Counts, error) {
	var c Counts
	for _, row := range rows {
		id, raw := read(row)
		converted, ok, err := convert(raw)
		if !c.add(out, kind, id, ok, err) {
			continue
		}
		if dryRun {
			c.written(true)
			continue
		}
		n, err := write(ctx, row, raw, converted)
		if err != nil {
			return c, fmt.Errorf("%s %s: %w", kind, id, err)
		}
		c.written(n > 0)
	}
	return c, nil
}

func savedMessages(ctx context.Context, pg *postgres.Client, dryRun bool, out io.Writer) (Counts, error) {
	rows, err := pg.Q.GetSavedMessagesWithLegacyVariables(ctx)
	if err != nil {
		return Counts{}, err
	}
	return convertRows(ctx, "saved message", rows,
		func(r pgmodel.GetSavedMessagesWithLegacyVariablesRow) (string, []byte) { return r.ID, r.Data },
		variables.ConvertLegacyMessageJSON,
		func(ctx context.Context, r pgmodel.GetSavedMessagesWithLegacyVariablesRow, old, data []byte) (int64, error) {
			return pg.Q.SetSavedMessageData(ctx, pgmodel.SetSavedMessageDataParams{ID: r.ID, Data: data, OldData: old})
		}, dryRun, out)
}

// messageActionSets converts the sets of a message together or not at all, since a restored
// message takes the engine of its first set.
func messageActionSets(ctx context.Context, pg *postgres.Client, dryRun bool, out io.Writer) (Counts, error) {
	rows, err := pg.Q.GetMessageActionSetsWithLegacyVariables(ctx)
	if err != nil {
		return Counts{}, err
	}

	var c Counts
	for start := 0; start < len(rows); {
		end := start
		for end < len(rows) && rows[end].MessageID == rows[start].MessageID {
			end++
		}
		group := rows[start:end]
		start = end

		converted := make([][]byte, len(group))
		groupOK := true
		var groupErr error
		for i, row := range group {
			actions, ok, err := variables.ConvertLegacyActionSetJSON(row.Actions)
			if err != nil {
				groupErr = fmt.Errorf("set %s: %w", row.ID, err)
				break
			}
			groupOK = groupOK && ok
			converted[i] = actions
		}
		if !c.add(out, "message", group[0].MessageID, groupOK, groupErr) {
			continue
		}
		if dryRun {
			c.written(true)
			continue
		}

		err = pgx.BeginFunc(ctx, pg.DB, func(tx pgx.Tx) error {
			qtx := pg.Q.WithTx(tx)
			for i, row := range group {
				n, err := qtx.SetMessageActionSetActions(ctx, pgmodel.SetMessageActionSetActionsParams{ID: row.ID, Actions: converted[i], OldActions: row.Actions})
				if err != nil {
					return err
				}
				if n == 0 {
					return errEdited
				}
			}
			return nil
		})
		if err != nil && !errors.Is(err, errEdited) {
			return c, fmt.Errorf("message %s: %w", group[0].MessageID, err)
		}
		c.written(err == nil)
	}
	return c, nil
}

func customCommands(ctx context.Context, pg *postgres.Client, dryRun bool, out io.Writer) (Counts, error) {
	rows, err := pg.Q.GetCustomCommandsWithLegacyVariables(ctx)
	if err != nil {
		return Counts{}, err
	}
	return convertRows(ctx, "custom command", rows,
		func(r pgmodel.GetCustomCommandsWithLegacyVariablesRow) (string, []byte) { return r.ID, r.Actions },
		variables.ConvertLegacyActionSetJSON,
		func(ctx context.Context, r pgmodel.GetCustomCommandsWithLegacyVariablesRow, old, actions []byte) (int64, error) {
			return pg.Q.SetCustomCommandActions(ctx, pgmodel.SetCustomCommandActionsParams{ID: r.ID, Actions: actions, OldActions: old})
		}, dryRun, out)
}

func forms(ctx context.Context, pg *postgres.Client, dryRun bool, out io.Writer) (Counts, error) {
	rows, err := pg.Q.GetFormsWithLegacyVariables(ctx)
	if err != nil {
		return Counts{}, err
	}
	return convertRows(ctx, "form", rows,
		func(r pgmodel.GetFormsWithLegacyVariablesRow) (string, []byte) { return r.ID, r.Actions },
		variables.ConvertLegacyActionSetJSON,
		func(ctx context.Context, r pgmodel.GetFormsWithLegacyVariablesRow, old, actions []byte) (int64, error) {
			return pg.Q.SetFormActions(ctx, pgmodel.SetFormActionsParams{ID: r.ID, Actions: actions, OldActions: old})
		}, dryRun, out)
}
