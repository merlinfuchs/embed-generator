package billing

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type fakePaddle struct {
	transactions map[string][]paddle.Transaction
	created      []paddle.CreateTransactionRequest
	byID         []paddle.Transaction
	canceled     []string
	updated      []paddle.UpdateSubscriptionRequest
	// subscription is what the subscription calls return, a minute newer on each call like Paddle's
	// updated_at.
	subscription paddle.Subscription
	calls        int
}

func (f *fakePaddle) next() paddle.Subscription {
	f.calls++
	sub := f.subscription
	sub.UpdatedAt = sub.UpdatedAt.Add(time.Duration(f.calls) * time.Minute)
	return sub
}

func (f *fakePaddle) GetTransaction(_ context.Context, id string) (*paddle.Transaction, error) {
	for _, txn := range f.byID {
		if txn.ID == id {
			return &txn, nil
		}
	}
	return nil, &paddle.APIError{Status: 404}
}

func (f *fakePaddle) UpdateSubscription(_ context.Context, _ string, req paddle.UpdateSubscriptionRequest) (*paddle.Subscription, error) {
	f.updated = append(f.updated, req)
	sub := f.next()
	sub.Items = items(req.Items[0].PriceID)
	return &sub, nil
}

func (f *fakePaddle) PreviewSubscriptionUpdate(context.Context, string, paddle.UpdateSubscriptionRequest) (*paddle.SubscriptionPreview, error) {
	return &paddle.SubscriptionPreview{}, nil
}

func (f *fakePaddle) CancelSubscription(_ context.Context, id string) (*paddle.Subscription, error) {
	f.canceled = append(f.canceled, id)
	sub := f.next()
	sub.ID = id
	sub.ScheduledChange = &paddle.ScheduledChange{Action: paddle.ScheduledChangeCancel, EffectiveAt: periodE}
	return &sub, nil
}

func (f *fakePaddle) RemoveScheduledChange(context.Context, string) (*paddle.Subscription, error) {
	sub := f.next()
	sub.ScheduledChange = nil
	return &sub, nil
}

func (f *fakePaddle) GetUpdatePaymentMethodTransaction(context.Context, string) (*paddle.Transaction, error) {
	return &paddle.Transaction{ID: "txn_card"}, nil
}

func (f *fakePaddle) CreateTransaction(_ context.Context, req paddle.CreateTransactionRequest) (*paddle.Transaction, error) {
	f.created = append(f.created, req)
	return &paddle.Transaction{ID: "txn_new", Origin: paddle.TransactionOriginAPI}, nil
}

func (f *fakePaddle) ListTransactionsForSubscription(_ context.Context, id string) ([]paddle.Transaction, error) {
	return f.transactions[id], nil
}

func (f *fakePaddle) ListSubscriptions(context.Context, func([]paddle.Subscription) error) error {
	return nil
}

// fakePlans looks plans up by price. Guilds and users have the plan named in guildPlans and
// userFeatures, the free plan otherwise.
type fakePlans struct {
	plans        []model.Plan
	guildPlans   map[string]string
	userFeatures model.PlanFeatures
}

func (p *fakePlans) GetPlanByPaddlePriceID(priceID string) *model.Plan {
	for _, plan := range p.plans {
		if plan.PaddlePriceID == priceID {
			return &plan
		}
	}
	return nil
}

func (p *fakePlans) GetPlanForGuild(_ context.Context, guildID common.ID) (string, model.PlanFeatures, error) {
	return p.guildPlans[guildID.String()], model.PlanFeatures{}, nil
}

func (p *fakePlans) GetPlanForUser(context.Context, common.ID) (string, model.PlanFeatures, error) {
	return "", p.userFeatures, nil
}

func (p *fakePlans) PlanRank(name string) int {
	for i, n := range []string{"Premium", "Ultimate"} {
		if n == name {
			return i
		}
	}
	return -1
}

type fakeStore struct {
	store.BillingStore
	subs         map[string]model.Subscription
	purchases    map[string]model.Purchase
	entitlements map[string]model.Entitlement
	refunded     []string
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		subs:         map[string]model.Subscription{},
		purchases:    map[string]model.Purchase{},
		entitlements: map[string]model.Entitlement{},
	}
}

func (s *fakeStore) GetSubscriptionsForUser(_ context.Context, userID common.ID) ([]model.Subscription, error) {
	var subs []model.Subscription
	for _, sub := range s.subs {
		if sub.UserID == userID {
			subs = append(subs, sub)
		}
	}
	return subs, nil
}

func (s *fakeStore) GetOpenSubscriptionForGuild(_ context.Context, guildID common.ID) (*model.Subscription, error) {
	for _, sub := range s.subs {
		if sub.GuildID == guildID && (sub.Status == paddle.SubscriptionStatusActive || sub.Status == paddle.SubscriptionStatusTrialing || sub.Status == paddle.SubscriptionStatusPastDue) {
			return &sub, nil
		}
	}
	return nil, store.ErrNotFound
}

func (s *fakeStore) GetLatestCustomerID(_ context.Context, userID common.ID) (string, error) {
	var customerID string
	var latest time.Time
	for _, sub := range s.subs {
		if sub.UserID == userID && sub.CustomerID != "" && sub.CreatedAt.After(latest) {
			customerID, latest = sub.CustomerID, sub.CreatedAt
		}
	}
	for _, p := range s.purchases {
		if p.UserID == userID && p.CustomerID != "" && p.CreatedAt.After(latest) {
			customerID, latest = p.CustomerID, p.CreatedAt
		}
	}
	return customerID, nil
}

func (s *fakeStore) GetSubscription(_ context.Context, id string) (*model.Subscription, error) {
	sub, ok := s.subs[id]
	if !ok {
		return nil, store.ErrNotFound
	}
	return &sub, nil
}

func (s *fakeStore) UpsertSubscription(_ context.Context, sub model.Subscription, e model.Entitlement) (bool, error) {
	if old, ok := s.subs[sub.ID]; ok && old.EventOccurredAt.After(sub.EventOccurredAt) {
		return false, nil
	}
	s.subs[sub.ID] = sub
	s.entitlements[e.ID] = e
	return true, nil
}

func (s *fakeStore) InsertPurchase(_ context.Context, p model.Purchase, e model.Entitlement) error {
	if _, ok := s.purchases[p.ID]; ok {
		return nil
	}
	s.purchases[p.ID] = p
	s.entitlements[e.ID] = e
	return nil
}

func (s *fakeStore) RefundPurchase(_ context.Context, id string, _ time.Time) error {
	if _, ok := s.purchases[id]; !ok {
		return store.ErrNotFound
	}
	s.refunded = append(s.refunded, id)
	return nil
}

const (
	userID  = "100000000000000001"
	guildID = "200000000000000002"
)

var (
	t0        = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	periodE   = t0.AddDate(0, 1, 0)
	testPlans = []model.Plan{
		{ID: "premium_server", Name: "Premium", PaddlePriceID: "pri_premium"},
		{ID: "premium_lifetime", Name: "Premium", PaddlePriceID: "pri_lifetime", Consumable: true},
		{ID: "ultimate_server", Name: "Ultimate", PaddlePriceID: "pri_ultimate"},
		{ID: "embed_link_attribution", PaddlePriceID: "pri_attribution"},
	}
)

func newTestManager(txns map[string][]paddle.Transaction) (*BillingManager, *fakeStore) {
	s := newFakeStore()
	m := NewBillingManager(&fakePaddle{transactions: txns}, s, &fakePlans{plans: testPlans}, common.Shards{})
	m.now = func() time.Time { return t0 }
	return m, s
}

func event(t *testing.T, eventType string, occurredAt time.Time, data any) paddle.Event {
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return paddle.Event{EventType: eventType, OccurredAt: occurredAt, Data: raw}
}

func items(priceID string) []paddle.Item {
	item := paddle.Item{}
	item.Price.ID = priceID
	return []paddle.Item{item}
}

func ptr[T any](v T) *T { return &v }

func activeSub(priceID string) paddle.Subscription {
	return paddle.Subscription{
		ID:                   "sub_1",
		Status:               paddle.SubscriptionStatusActive,
		CustomerID:           "ctm_1",
		Items:                items(priceID),
		CurrentBillingPeriod: &paddle.BillingPeriod{StartsAt: t0, EndsAt: periodE},
		CreatedAt:            t0,
		UpdatedAt:            t0,
	}
}

func serverTxns(origin string) map[string][]paddle.Transaction {
	return map[string][]paddle.Transaction{"sub_1": {{
		ID:         "txn_1",
		Origin:     origin,
		CustomData: &paddle.CustomData{UserID: userID, GuildID: guildID},
	}}}
}

func TestNewSubscription(t *testing.T) {
	m, s := newTestManager(serverTxns(paddle.TransactionOriginAPI))

	if err := m.HandleEvent(context.Background(), event(t, "subscription.created", t0, activeSub("pri_premium"))); err != nil {
		t.Fatal(err)
	}

	e, ok := s.entitlements["sub_1"]
	if !ok {
		t.Fatal("no entitlement stored")
	}
	if e.GuildID.ID.String() != guildID || e.UserID.ID.String() != userID || e.SkuID != "pri_premium" {
		t.Errorf("entitlement = %+v, want guild %s, user %s and pri_premium", e, guildID, userID)
	}
	if want := periodE.Add(renewalGrace); !e.EndsAt.Time.Equal(want) {
		t.Errorf("ends at %v, want %v", e.EndsAt.Time, want)
	}
}

func TestSubscriptionFromUntrustedCheckout(t *testing.T) {
	m, s := newTestManager(serverTxns("web"))

	if err := m.HandleEvent(context.Background(), event(t, "subscription.created", t0, activeSub("pri_premium"))); err != nil {
		t.Fatal(err)
	}
	if len(s.entitlements) != 0 {
		t.Errorf("stored %v for a checkout the server didn't create", s.entitlements)
	}
}

func TestSubscriptionWithoutTransactionsRetries(t *testing.T) {
	m, _ := newTestManager(nil)

	if err := m.HandleEvent(context.Background(), event(t, "subscription.created", t0, activeSub("pri_premium"))); err == nil {
		t.Error("want an error so Paddle sends the event again")
	}
}

func TestSubscriptionKeepsStoredOwner(t *testing.T) {
	// Updates use the stored user and server, not whatever the transactions say now.
	m, s := newTestManager(map[string][]paddle.Transaction{"sub_1": {{
		ID: "txn_2", Origin: paddle.TransactionOriginAPI,
		CustomData: &paddle.CustomData{UserID: "300000000000000003", GuildID: "400000000000000004"},
	}}})
	s.subs["sub_1"] = model.Subscription{ID: "sub_1", UserID: common.DefinitelyID(userID), GuildID: common.DefinitelyID(guildID), EventOccurredAt: t0}

	if err := m.HandleEvent(context.Background(), event(t, "subscription.updated", t0.Add(time.Hour), activeSub("pri_premium"))); err != nil {
		t.Fatal(err)
	}
	if got := s.entitlements["sub_1"].GuildID.ID.String(); got != guildID {
		t.Errorf("guild = %s, want the stored %s", got, guildID)
	}
}

func TestSubscriptionEndsAt(t *testing.T) {
	canceledAt := t0.Add(48 * time.Hour)

	tests := []struct {
		name string
		edit func(*paddle.Subscription)
		want time.Time
	}{
		{"active renews", func(*paddle.Subscription) {}, periodE.Add(renewalGrace)},
		{"past due keeps the plan", func(s *paddle.Subscription) { s.Status = paddle.SubscriptionStatusPastDue }, periodE.Add(renewalGrace)},
		{"scheduled cancel ends with the period", func(s *paddle.Subscription) {
			s.ScheduledChange = &paddle.ScheduledChange{Action: paddle.ScheduledChangeCancel, EffectiveAt: periodE}
		}, periodE},
		{"canceled", func(s *paddle.Subscription) {
			s.Status = paddle.SubscriptionStatusCanceled
			s.CurrentBillingPeriod = nil
			s.CanceledAt = &canceledAt
		}, canceledAt},
		{"paused", func(s *paddle.Subscription) {
			s.Status = paddle.SubscriptionStatusPaused
			s.CurrentBillingPeriod = nil
			s.PausedAt = &canceledAt
		}, canceledAt},
		{"unknown status ends now", func(s *paddle.Subscription) { s.Status = "something" }, t0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub := activeSub("pri_premium")
			tt.edit(&sub)
			if got := subscriptionEndsAt(sub, t0); !got.Equal(tt.want) {
				t.Errorf("ends at %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOlderSubscriptionEventIsDropped(t *testing.T) {
	m, s := newTestManager(serverTxns(paddle.TransactionOriginAPI))
	ctx := context.Background()

	canceled := activeSub("pri_premium")
	canceled.Status = paddle.SubscriptionStatusCanceled
	canceled.CanceledAt = &t0

	if err := m.HandleEvent(ctx, event(t, "subscription.canceled", t0.Add(time.Hour), canceled)); err != nil {
		t.Fatal(err)
	}
	if err := m.HandleEvent(ctx, event(t, "subscription.created", t0, activeSub("pri_premium"))); err != nil {
		t.Fatal(err)
	}
	if got := s.entitlements["sub_1"].EndsAt.Time; !got.Equal(t0) {
		t.Errorf("ends at %v, want the cancel at %v to stay", got, t0)
	}
}

func TestUnknownPriceGrantsNothing(t *testing.T) {
	m, s := newTestManager(serverTxns(paddle.TransactionOriginAPI))

	if err := m.HandleEvent(context.Background(), event(t, "subscription.created", t0, activeSub("pri_other"))); err != nil {
		t.Fatal(err)
	}
	if len(s.entitlements) != 0 {
		t.Errorf("stored %v for an unknown price", s.entitlements)
	}
}

func completedTxn(priceID string, origin string, guild string) paddle.Transaction {
	return paddle.Transaction{
		ID:         "txn_9",
		Origin:     origin,
		CustomerID: ptr("ctm_1"),
		CustomData: &paddle.CustomData{UserID: userID, GuildID: guild},
		Items:      items(priceID),
		CreatedAt:  t0,
	}
}

func TestPurchases(t *testing.T) {
	tests := []struct {
		name         string
		txn          paddle.Transaction
		wantStored   bool
		wantGuild    string
		wantConsumed bool
	}{
		{"lifetime activates on the server", completedTxn("pri_lifetime", paddle.TransactionOriginAPI, guildID), true, guildID, true},
		{"lifetime without a server", completedTxn("pri_lifetime", paddle.TransactionOriginAPI, ""), false, "", false},
		{"user purchase ignores the server", completedTxn("pri_attribution", paddle.TransactionOriginAPI, guildID), true, "", false},
		{"checkout the server didn't create", completedTxn("pri_lifetime", "web", guildID), false, "", false},
		{"unknown price", completedTxn("pri_other", paddle.TransactionOriginAPI, guildID), false, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, s := newTestManager(nil)
			if err := m.HandleEvent(context.Background(), event(t, "transaction.completed", t0, tt.txn)); err != nil {
				t.Fatal(err)
			}

			e, stored := s.entitlements["txn_9"]
			if stored != tt.wantStored {
				t.Fatalf("stored = %v, want %v", stored, tt.wantStored)
			}
			if !stored {
				return
			}
			gotGuild := ""
			if e.ConsumedGuildID.Valid {
				gotGuild = e.ConsumedGuildID.ID.String()
			}
			if gotGuild != tt.wantGuild || e.Consumed != tt.wantConsumed || e.GuildID.Valid || e.UserID.ID.String() != userID {
				t.Errorf("entitlement = %+v, want consumed %v on %q for user %s", e, tt.wantConsumed, tt.wantGuild, userID)
			}
		})
	}
}

func TestSubscriptionPaymentIsNotAPurchase(t *testing.T) {
	m, s := newTestManager(nil)
	txn := completedTxn("pri_premium", paddle.TransactionOriginAPI, guildID)
	txn.SubscriptionID = ptr("sub_1")

	if err := m.HandleEvent(context.Background(), event(t, "transaction.completed", t0, txn)); err != nil {
		t.Fatal(err)
	}
	if len(s.purchases) != 0 {
		t.Errorf("stored %v as a purchase", s.purchases)
	}
}

func TestAdjustments(t *testing.T) {
	tests := []struct {
		name         string
		adj          paddle.Adjustment
		wantRefunded bool
	}{
		{"full refund", paddle.Adjustment{Action: "refund", Type: ptr("full"), Status: "approved"}, true},
		{"chargeback", paddle.Adjustment{Action: "chargeback", Status: "approved"}, true},
		{"partial refund keeps the plan", paddle.Adjustment{Action: "refund", Type: ptr("partial"), Status: "approved"}, false},
		{"refund without a type is partial", paddle.Adjustment{Action: "refund", Status: "approved"}, false},
		{"pending refund", paddle.Adjustment{Action: "refund", Type: ptr("full"), Status: "pending_approval"}, false},
		{"subscription refund", paddle.Adjustment{Action: "refund", Type: ptr("full"), Status: "approved", SubscriptionID: ptr("sub_1")}, false},
		{"credit", paddle.Adjustment{Action: "credit", Type: ptr("full"), Status: "approved"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, s := newTestManager(nil)
			s.purchases["txn_9"] = model.Purchase{ID: "txn_9"}
			tt.adj.TransactionID = "txn_9"
			if err := m.HandleEvent(context.Background(), event(t, "adjustment.created", t0, tt.adj)); err != nil {
				t.Fatal(err)
			}
			if got := len(s.refunded) == 1; got != tt.wantRefunded {
				t.Errorf("refunded = %v, want %v", got, tt.wantRefunded)
			}
		})
	}
}

func TestCreateCheckout(t *testing.T) {
	ctx := context.Background()
	user := common.DefinitelyID(userID)
	guild := common.NullID{ID: common.DefinitelyID(guildID), Valid: true}

	newCheckoutTest := func() (*BillingManager, *fakeStore, *fakePaddle, *fakePlans) {
		f := &fakePaddle{}
		s := newFakeStore()
		p := &fakePlans{plans: testPlans, guildPlans: map[string]string{}, userFeatures: model.PlanFeatures{}}
		return NewBillingManager(f, s, p, common.Shards{}), s, f, p
	}

	t.Run("new customer, server plan", func(t *testing.T) {
		m, _, f, _ := newCheckoutTest()
		id, err := m.CreateCheckout(ctx, user, guild, "pri_premium")
		if err != nil || id != "txn_new" {
			t.Fatalf("got %q, %v", id, err)
		}
		req := f.created[0]
		if req.CustomerID != "" || req.CustomData.UserID != userID || req.CustomData.GuildID != guildID ||
			len(req.Items) != 1 || req.Items[0].PriceID != "pri_premium" || req.Items[0].Quantity != 1 {
			t.Errorf("request = %+v", req)
		}
	})

	t.Run("reuses the latest customer, user plan drops the server", func(t *testing.T) {
		m, s, f, _ := newCheckoutTest()
		s.subs["sub_old"] = model.Subscription{ID: "sub_old", UserID: user, CustomerID: "ctm_old", CreatedAt: t0, Status: paddle.SubscriptionStatusCanceled}
		s.purchases["txn_new"] = model.Purchase{ID: "txn_new", UserID: user, CustomerID: "ctm_new", CreatedAt: t0.Add(time.Hour)}
		s.purchases["txn_other"] = model.Purchase{ID: "txn_other", UserID: common.DefinitelyID("999"), CustomerID: "ctm_other", CreatedAt: t0.Add(2 * time.Hour)}

		if _, err := m.CreateCheckout(ctx, user, guild, "pri_attribution"); err != nil {
			t.Fatal(err)
		}
		req := f.created[0]
		if req.CustomerID != "ctm_new" || req.CustomData.GuildID != "" {
			t.Errorf("request = %+v, want customer ctm_new and no server", req)
		}
		raw, _ := json.Marshal(req.CustomData)
		if string(raw) != `{"user_id":"`+userID+`"}` {
			t.Errorf("custom data = %s, want no guild_id", raw)
		}
	})

	refusals := []struct {
		name    string
		setup   func(*fakeStore, *fakePlans)
		guild   common.NullID
		priceID string
		check   func(error) bool
	}{
		{"unknown price", nil, guild, "pri_other", func(err error) bool { return errors.Is(err, ErrUnknownPrice) }},
		{"server plan without a server", nil, common.NullID{}, "pri_premium", func(err error) bool { return errors.Is(err, ErrGuildRequired) }},
		{"user already has it", func(_ *fakeStore, p *fakePlans) {
			p.userFeatures = model.PlanFeatures{RemoveEmbedLinkAttribution: true}
		}, common.NullID{}, "pri_attribution", func(err error) bool { return errors.Is(err, ErrAlreadyOwned) }},
		{"same plan", func(_ *fakeStore, p *fakePlans) { p.guildPlans[guildID] = "Premium" }, guild, "pri_premium", func(err error) bool {
			var active *PlanActiveError
			return errors.As(err, &active) && active.Plan == "Premium"
		}},
		{"higher plan", func(_ *fakeStore, p *fakePlans) { p.guildPlans[guildID] = "Ultimate" }, guild, "pri_premium", func(err error) bool {
			var active *PlanActiveError
			return errors.As(err, &active) && active.Plan == "Ultimate"
		}},
		{"second subscription, even someone else's", func(s *fakeStore, p *fakePlans) {
			p.guildPlans[guildID] = "Premium"
			s.subs["sub_1"] = model.Subscription{ID: "sub_1", UserID: common.DefinitelyID("999"), GuildID: guild.ID, Status: paddle.SubscriptionStatusActive}
		}, guild, "pri_ultimate", func(err error) bool { return errors.Is(err, ErrSubscriptionExists) }},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			m, s, f, p := newCheckoutTest()
			if tt.setup != nil {
				tt.setup(s, p)
			}
			_, err := m.CreateCheckout(ctx, user, tt.guild, tt.priceID)
			if !tt.check(err) {
				t.Errorf("err = %v", err)
			}
			if len(f.created) != 0 {
				t.Error("created a transaction anyway")
			}
		})
	}

	t.Run("lifetime waits for the subscription to be canceled", func(t *testing.T) {
		m, s, _, _ := newCheckoutTest()
		s.subs["sub_1"] = model.Subscription{ID: "sub_1", UserID: user, GuildID: guild.ID, Status: paddle.SubscriptionStatusActive}
		if _, err := m.CreateCheckout(ctx, user, guild, "pri_lifetime"); !errors.Is(err, ErrSubscriptionExists) {
			t.Errorf("err = %v, the subscription would keep renewing", err)
		}
	})

	t.Run("a paused subscription doesn't block buying again", func(t *testing.T) {
		m, s, _, _ := newCheckoutTest()
		s.subs["sub_1"] = model.Subscription{ID: "sub_1", UserID: user, GuildID: guild.ID, Status: paddle.SubscriptionStatusPaused}
		if _, err := m.CreateCheckout(ctx, user, guild, "pri_premium"); err != nil {
			t.Errorf("err = %v", err)
		}
	})
}

func TestSecondSubscriptionForServerIsCanceled(t *testing.T) {
	m, s := newTestManager(serverTxns(paddle.TransactionOriginAPI))
	f := m.paddle.(*fakePaddle)
	f.subscription = activeSub("pri_premium")
	s.subs["sub_0"] = model.Subscription{ID: "sub_0", UserID: common.DefinitelyID(userID), GuildID: common.DefinitelyID(guildID), Status: paddle.SubscriptionStatusActive, EventOccurredAt: t0}

	if err := m.HandleEvent(context.Background(), event(t, "subscription.created", t0.Add(time.Minute), activeSub("pri_premium"))); err != nil {
		t.Fatal(err)
	}
	if len(f.canceled) != 1 || f.canceled[0] != "sub_1" {
		t.Fatalf("canceled = %v, want the second subscription", f.canceled)
	}
	if got := s.entitlements["sub_1"].EndsAt.Time; !got.Equal(periodE) {
		t.Errorf("second subscription ends at %v, want the end of its period %v", got, periodE)
	}
}

func TestRefundBeforePurchase(t *testing.T) {
	m, s := newTestManager(nil)
	f := m.paddle.(*fakePaddle)
	f.byID = []paddle.Transaction{completedTxn("pri_lifetime", paddle.TransactionOriginAPI, guildID)}

	adj := paddle.Adjustment{Action: "refund", Type: ptr("full"), Status: "approved", TransactionID: "txn_9"}
	if err := m.HandleEvent(context.Background(), event(t, "adjustment.updated", t0, adj)); err != nil {
		t.Fatal(err)
	}
	if len(s.refunded) != 1 {
		t.Fatalf("refunded = %v, want the purchase stored and refunded", s.refunded)
	}

	// The late transaction.completed finds the purchase stored and leaves it refunded.
	if err := m.HandleEvent(context.Background(), event(t, "transaction.completed", t0, f.byID[0])); err != nil {
		t.Fatal(err)
	}
	if len(s.refunded) != 1 {
		t.Errorf("refunded = %v", s.refunded)
	}
}

func TestRefundOfUnknownTransaction(t *testing.T) {
	m, s := newTestManager(nil)
	f := m.paddle.(*fakePaddle)
	f.byID = []paddle.Transaction{completedTxn("pri_lifetime", "web", guildID)}

	adj := paddle.Adjustment{Action: "refund", Type: ptr("full"), Status: "approved", TransactionID: "txn_9"}
	if err := m.HandleEvent(context.Background(), event(t, "adjustment.updated", t0, adj)); err != nil {
		t.Errorf("err = %v, a refund of someone else's checkout has nothing to do", err)
	}
	if len(s.refunded) != 0 || len(s.purchases) != 0 {
		t.Error("stored a purchase the server didn't create")
	}
}
