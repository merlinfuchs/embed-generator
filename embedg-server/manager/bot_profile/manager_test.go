package bot_profile

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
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

type fakeStore struct {
	profiles map[common.ID]model.BotProfile
}

func newFakeStore(guildIDs ...common.ID) *fakeStore {
	s := &fakeStore{profiles: map[common.ID]model.BotProfile{}}
	for _, id := range guildIDs {
		s.profiles[id] = model.BotProfile{GuildID: id, Nick: null.StringFrom("Test")}
	}
	return s
}

func (s *fakeStore) UpsertBotProfile(_ context.Context, p model.BotProfile) (*model.BotProfile, error) {
	s.profiles[p.GuildID] = p
	return &p, nil
}

func (s *fakeStore) GetBotProfile(_ context.Context, guildID common.ID) (*model.BotProfile, error) {
	p, ok := s.profiles[guildID]
	if !ok {
		return nil, store.ErrNotFound
	}
	return &p, nil
}

func (s *fakeStore) GetBotProfiles(context.Context) ([]model.BotProfile, error) {
	var res []model.BotProfile
	for _, p := range s.profiles {
		res = append(res, p)
	}
	return res, nil
}

func (s *fakeStore) DeleteBotProfile(_ context.Context, guildID common.ID) error {
	delete(s.profiles, guildID)
	return nil
}

func (s *fakeStore) SetBotProfilePlanLapsedAt(_ context.Context, guildID common.ID, lapsedAt null.Time) error {
	s.setLapsedAt(guildID, lapsedAt)
	return nil
}

func (s *fakeStore) setLapsedAt(guildID common.ID, lapsedAt null.Time) {
	p := s.profiles[guildID]
	p.PlanLapsedAt = lapsedAt
	s.profiles[guildID] = p
}

// fakeRest answers profile updates like Discord, with the hash of any new image, and records them.
type fakeRest struct {
	rest.Rest
	updates map[common.ID]discord.CurrentMemberUpdate
	err     error
}

func (f *fakeRest) UpdateCurrentMember(guildID snowflake.ID, update discord.CurrentMemberUpdate, _ ...rest.RequestOpt) (*discord.Member, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.updates[guildID] = update

	member := &discord.Member{}
	if update.Nick != nil && *update.Nick != "" {
		member.Nick = update.Nick
	}
	if update.Avatar.OK && update.Avatar.Value != nil {
		member.Avatar = omit.Ptr("avatarhash")
	}
	return member, nil
}

func newTestManager(s *fakeStore, plans fakePlans, r *fakeRest) *BotProfileManager {
	return NewBotProfileManager(s, plans, r, common.NewShards(1, nil))
}

func TestSweepResetsProfilesAfterGracePeriod(t *testing.T) {
	renewed, justLapsed, inGrace, expired := common.ID(1), common.ID(2), common.ID(3), common.ID(4)
	s := newFakeStore(renewed, justLapsed, inGrace, expired)
	lapsedAt := func(ago time.Duration) null.Time { return null.TimeFrom(time.Now().Add(-ago)) }
	s.setLapsedAt(renewed, lapsedAt(time.Hour))
	s.setLapsedAt(inGrace, lapsedAt(model.PlanGracePeriod-time.Hour))
	s.setLapsedAt(expired, lapsedAt(model.PlanGracePeriod+time.Hour))
	r := &fakeRest{updates: map[common.ID]discord.CurrentMemberUpdate{}}
	m := newTestManager(s, fakePlans{features: map[common.ID]model.PlanFeatures{renewed: {BotProfile: true}}}, r)

	if err := m.sweep(context.Background()); err != nil {
		t.Fatal(err)
	}

	if p, ok := s.profiles[renewed]; !ok || p.PlanLapsedAt.Valid {
		t.Error("the profile of a server that renewed wasn't kept as paid")
	}
	if p, ok := s.profiles[justLapsed]; !ok || !p.PlanLapsedAt.Valid {
		t.Error("the profile of a server that just lost the plan wasn't kept with the lapse noted")
	}
	if _, ok := s.profiles[inGrace]; !ok {
		t.Error("the profile was reset during the grace period")
	}
	for _, id := range []common.ID{renewed, justLapsed, inGrace} {
		if _, ok := r.updates[id]; ok {
			t.Errorf("the profile of server %d was changed on Discord", id)
		}
	}

	if _, ok := s.profiles[expired]; ok {
		t.Error("the profile was kept after the grace period")
	}
	update := r.updates[expired]
	if update.Nick == nil || *update.Nick != "" || update.Bio == nil || *update.Bio != "" {
		t.Error("the reset didn't clear the name and bio")
	}
	if !update.Avatar.OK || update.Avatar.Value != nil {
		t.Error("the reset didn't remove the avatar")
	}
	if !update.Banner.OK || update.Banner.Value != nil {
		t.Error("the reset didn't remove the banner")
	}
}

func TestSweepKeepsProfilesWhenPlanLookupFails(t *testing.T) {
	s := newFakeStore(1)
	r := &fakeRest{updates: map[common.ID]discord.CurrentMemberUpdate{}}
	m := newTestManager(s, fakePlans{err: errors.New("db down")}, r)

	if err := m.sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(s.profiles) != 1 || len(r.updates) != 0 {
		t.Error("a failed plan lookup reset the profile")
	}
}

func TestResetForgetsProfileWhenBotLeft(t *testing.T) {
	s := newFakeStore(1)
	r := &fakeRest{err: &rest.Error{Response: &http.Response{StatusCode: http.StatusNotFound}, Code: rest.JSONErrorCodeUnknownGuild}}
	m := newTestManager(s, fakePlans{}, r)

	if err := m.Reset(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if len(s.profiles) != 0 {
		t.Error("the profile of a server the bot left was kept")
	}
}

func TestUpdateStoresWhatDiscordReturned(t *testing.T) {
	s := newFakeStore()
	r := &fakeRest{updates: map[common.ID]discord.CurrentMemberUpdate{}}
	m := newTestManager(s, fakePlans{}, r)

	profile, err := m.Update(context.Background(), 1, 5, ProfileUpdate{
		Nick:   "Test",
		Avatar: omit.New(discord.NewIconRaw(discord.IconTypePNG, []byte("png"))),
	})
	if err != nil {
		t.Fatal(err)
	}
	if profile == nil || profile.Nick.String != "Test" || profile.AvatarHash.String != "avatarhash" || profile.Bio.Valid || profile.UpdatedBy != 5 {
		t.Errorf("unexpected profile %+v", profile)
	}

	profile, err = m.Update(context.Background(), 1, 5, ProfileUpdate{Avatar: omit.NewNilPtr[discord.Icon]()})
	if err != nil {
		t.Fatal(err)
	}
	if profile != nil || len(s.profiles) != 0 {
		t.Error("an update back to the bot's own profile kept a row")
	}
}

// nickRest refuses any update with a nick, like Discord does without Change Nickname.
type nickRest struct {
	fakeRest
}

func (f *nickRest) UpdateCurrentMember(guildID snowflake.ID, update discord.CurrentMemberUpdate, opts ...rest.RequestOpt) (*discord.Member, error) {
	if update.Nick != nil {
		return nil, &rest.Error{Response: &http.Response{StatusCode: http.StatusForbidden}, Code: rest.JSONErrorCodeLackPermissionsToPerformAction}
	}
	return f.fakeRest.UpdateCurrentMember(guildID, update, opts...)
}

func TestResetWithoutChangeNicknameClearsTheRest(t *testing.T) {
	s := newFakeStore(1)
	r := &nickRest{fakeRest{updates: map[common.ID]discord.CurrentMemberUpdate{}}}
	m := NewBotProfileManager(s, fakePlans{}, r, common.NewShards(1, nil))

	if err := m.Reset(context.Background(), 1); err != nil {
		t.Fatalf("reset failed: %v", err)
	}
	if update, ok := r.updates[1]; !ok || update.Avatar.Value != nil || !update.Avatar.OK {
		t.Error("the avatar wasn't removed when the nick couldn't be")
	}
	if _, ok := s.profiles[1]; ok {
		t.Error("the profile was kept after the reset")
	}
}
