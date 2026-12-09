package custom_bot

import (
	"context"
	"errors"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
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

func (s *pauseStore) SetCustomBotPlanPaused(_ context.Context, guildID common.ID, paused bool) (*model.CustomBot, error) {
	s.paused[guildID] = paused
	return &model.CustomBot{GuildID: guildID, Token: "token", PlanPaused: paused}, nil
}

func TestSyncPlanPauses(t *testing.T) {
	paying, lapsed, resubscribed := common.ID(1), common.ID(2), common.ID(3)
	plans := fakePlans{features: map[common.ID]model.PlanFeatures{
		paying:       {CustomBot: true},
		resubscribed: {CustomBot: true},
	}}
	s := &pauseStore{paused: map[common.ID]bool{}}
	m := NewCustomBotManager(s, plans, nil, common.NewShards(1, nil))

	bots := []model.CustomBot{
		{GuildID: paying, Token: "token"},
		{GuildID: lapsed, Token: "token"},
		{GuildID: resubscribed, Token: "token", PlanPaused: true},
	}
	m.syncPlanPauses(context.Background(), bots)

	if _, ok := s.paused[paying]; ok {
		t.Error("a bot whose plan didn't change was written")
	}
	if !s.paused[lapsed] || !bots[1].PlanPaused || bots[1].Active() {
		t.Error("the bot of a server without the plan wasn't paused")
	}
	if paused, ok := s.paused[resubscribed]; !ok || paused || !bots[2].Active() {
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
