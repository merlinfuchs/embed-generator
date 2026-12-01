package command

import (
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"gopkg.in/guregu/null.v4"
)

func TestDescribeMessageEntries(t *testing.T) {
	sent := time.Unix(1000, 0)
	edited := time.Unix(2000, 0)

	got := describeMessageEntries([]model.AuditLogEntry{
		{UserID: 1, Action: model.AuditLogActionSent, Data: model.AuditLogData{Source: model.MessageSourceDashboard}, CreatedAt: sent},
		{UserID: 2, Action: model.AuditLogActionEdited, Data: model.AuditLogData{Source: model.MessageSourceEmbedCommand}, CreatedAt: edited},
	})
	want := "<@1> sent this from the dashboard on <t:1000:f>.\n<@2> last edited this with /embed on <t:2000:f>."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	got = describeMessageEntries([]model.AuditLogEntry{
		{UserID: 3, Action: model.AuditLogActionSent, Data: model.AuditLogData{Source: model.MessageSourceScheduledMessage}, CreatedAt: sent},
	})
	want = "A scheduled message from <@3> sent this on <t:1000:f>."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDescribeWebhook(t *testing.T) {
	created := time.Unix(1000, 0)

	got := describeWebhook(model.GuildWebhook{Name: "*News*", CreatorID: common.NullIDFrom(5), CreatedAt: created})
	want := `This came through the webhook **\*News\***, which <@5> created on <t:1000:D>.`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	got = describeWebhook(model.GuildWebhook{Name: "News", CreatedAt: created, DeletedAt: null.TimeFrom(created)})
	want = "This came through the webhook **News**. Who created it isn't known. The webhook has been deleted since."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
