package custom_bot

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

type fakePlans struct {
	store.PlanStore
	features map[common.ID]model.PlanFeatures
	err      error
}

func (f fakePlans) GetPlanFeaturesForGuild(_ context.Context, guildID common.ID) (model.PlanFeatures, error) {
	return f.features[guildID], f.err
}

type pauseStore struct {
	store.CustomBotStore
	paused map[common.ID]bool
}

func (s *pauseStore) SetCustomBotPlanState(_ context.Context, guildID common.ID, paused bool, _ null.Time) error {
	s.paused[guildID] = paused
	return nil
}

func TestSyncPlanPauses(t *testing.T) {
	paying, justLapsed, expired, resubscribed := common.ID(1), common.ID(2), common.ID(3), common.ID(4)
	plans := fakePlans{features: map[common.ID]model.PlanFeatures{
		paying:       {CustomBot: true},
		resubscribed: {CustomBot: true},
	}}
	s := &pauseStore{paused: map[common.ID]bool{}}
	m := NewCustomBotManager(s, plans, nil, common.NewShards(1, nil))

	longAgo := null.TimeFrom(time.Now().Add(-model.PlanGracePeriod - time.Hour))
	bots := []model.CustomBot{
		{GuildID: paying, Token: "token"},
		{GuildID: justLapsed, Token: "token"},
		{GuildID: expired, Token: "token", PlanLapsedAt: longAgo},
		{GuildID: resubscribed, Token: "token", PlanPaused: true, PlanLapsedAt: longAgo},
	}
	m.syncPlanPauses(context.Background(), bots)

	if _, ok := s.paused[paying]; ok {
		t.Error("a bot whose plan didn't change was written")
	}
	if paused, ok := s.paused[justLapsed]; !ok || paused || !bots[1].PlanLapsedAt.Valid || !bots[1].Active() {
		t.Error("the bot of a server that just lost the plan wasn't kept running with the lapse noted")
	}
	if !s.paused[expired] || !bots[2].PlanPaused || bots[2].Active() {
		t.Error("the bot wasn't paused after the grace period")
	}
	if paused, ok := s.paused[resubscribed]; !ok || paused || bots[3].PlanLapsedAt.Valid || !bots[3].Active() {
		t.Error("the bot of a server that has the plan again wasn't resumed")
	}
}

func TestSyncPlanPausesKeepsBotsWhenPlanLookupFails(t *testing.T) {
	s := &pauseStore{paused: map[common.ID]bool{}}
	m := NewCustomBotManager(s, fakePlans{err: errors.New("db down")}, nil, common.NewShards(1, nil))

	bots := []model.CustomBot{{GuildID: 1, Token: "token"}}
	m.syncPlanPauses(context.Background(), bots)

	if len(s.paused) != 0 || !bots[0].Active() {
		t.Error("a failed plan lookup paused the bot")
	}
}
