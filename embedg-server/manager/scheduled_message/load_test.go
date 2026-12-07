package scheduled_messages

import (
	"context"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/actions/template"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type fakeSaved struct {
	store.SavedMessageStore
	data string
}

func (f fakeSaved) GetSavedMessageForGuild(context.Context, common.ID, string) (*model.SavedMessage, error) {
	return &model.SavedMessage{Data: []byte(f.data)}, nil
}

func TestLoadMessageNoPoll(t *testing.T) {
	ctx := context.Background()
	features := model.PlanFeatures{MaxActionsPerComponent: 5}

	for _, tt := range []struct {
		name   string
		data   string
		noPoll bool
		wantOK bool
	}{
		{"poll allowed", `{"poll":{}}`, false, true},
		{"poll rejected", `{"poll":{}}`, true, false},
		{"no poll", `{"content":"hi"}`, true, true},
		{"components v2 sends no poll", `{"poll":{},"flags":32768}`, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := &ScheduledMessageManager{savedMessageStore: fakeSaved{data: tt.data}}
			_, _, err := m.loadMessage(ctx, model.ScheduledMessage{NoPoll: tt.noPoll}, features, template.NewSource(ctx, nil))
			if (err == nil) != tt.wantOK {
				t.Fatalf("err = %v, want ok %v", err, tt.wantOK)
			}
			if err != nil {
				if _, ok := UserFailure(err); !ok {
					t.Errorf("%v isn't shown to the user", err)
				}
			}
		})
	}
}
