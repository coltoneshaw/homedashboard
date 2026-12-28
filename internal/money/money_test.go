package money_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	clientID     = "ynab-client-id"
	clientSecret = "ynab-client-secret"
)

// fakeYNAB is a YNAB this test runs: the token endpoint, which gives a new
// refresh token every time one is used as YNAB does, and the API, which
// takes only the access token that was given last.
type fakeYNAB struct {
	mu sync.Mutex
	// status, when not 200, is what the API answers whatever is asked.
	status int
	// revoked makes the token endpoint refuse every refresh token.
	revoked bool
	issued  int
	// tokenCalls are the grant types the token endpoint was asked for.
	tokenCalls []string
	apiCalls   int
	month      string
	// ledgerCalls are the reads of the ledger: the kind, then how far the
	// caller said it had read and from which day.
	ledgerCalls []string
	// plans, when set, is what YNAB answers for the list of budgets.
	plans string
	// later is what each kind has changed since its first read.
	later map[string]string
}

func (f *fakeYNAB) set(change func(*fakeYNAB)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}

func (f *fakeYNAB) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == "/oauth/token" {
		_ = r.ParseForm()
		grant := r.PostForm.Get("grant_type")
		f.tokenCalls = append(f.tokenCalls, grant)
		good := r.PostForm.Get("client_id") == clientID && r.PostForm.Get("client_secret") == clientSecret
		switch grant {
		case "authorization_code":
			good = good && r.PostForm.Get("code") == "a-code" &&
				r.PostForm.Get("redirect_uri") == apitest.PublicURL+"/api/v1/integrations/ynab/authorize/callback"
		case "refresh_token":
			good = good && !f.revoked && r.PostForm.Get("refresh_token") == fmt.Sprintf("refresh-%d", f.issued)
		default:
			good = false
		}
		if !good {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		f.issued++
		_, _ = fmt.Fprintf(w, `{"access_token":"access-%d","refresh_token":"refresh-%d","expires_in":7200,"scope":"read-only"}`,
			f.issued, f.issued)
		return
	}
	f.apiCalls++
	switch {
	case f.status != http.StatusOK:
		w.WriteHeader(f.status)
	case r.Header.Get("Authorization") != fmt.Sprintf("Bearer access-%d", f.issued):
		w.WriteHeader(http.StatusUnauthorized)
	case r.URL.Path == "/v1/plans":
		if f.plans != "" {
			_, _ = w.Write([]byte(f.plans))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"plans":[{"id":"family","name":"Family"}]}}`))
	case r.URL.Path == "/v1/user":
		_, _ = w.Write([]byte(`{"data":{"user":{"id":"u"}}}`))
	case r.URL.Path == "/v1/plans/family/months":
		// The budget began in October. A month before the year that is
		// kept, and one that has not come, are YNAB's to list and not ours
		// to read.
		_, _ = w.Write([]byte(`{"data":{"months":[{"month":"2027-01-01"},{"month":"2026-12-01"},{"month":"2026-11-01"},
			{"month":"2026-10-01"},{"month":"2025-11-01"}]}}`))
	case r.URL.Path == "/v1/plans/family/months/2026-12-01":
		_, _ = w.Write([]byte(f.month))
	case strings.HasSuffix(r.URL.Path, "/months/2026-11-01"), strings.HasSuffix(r.URL.Path, "/months/2026-10-01"):
		_, _ = w.Write([]byte(`{"data":{"month":{"categories":[
		{"id":"c-groceries","category_group_id":"g-everyday","category_group_name":"Everyday","name":"Groceries","budgeted":700000,"activity":-650000,
		 "balance":50000,"goal_type":"NEED","goal_target":700000,"goal_percentage_complete":100}]}}}`))
	case strings.HasSuffix(r.URL.Path, "/accounts"), strings.HasSuffix(r.URL.Path, "/payees"),
		strings.HasSuffix(r.URL.Path, "/transactions"), strings.HasSuffix(r.URL.Path, "/scheduled_transactions"):
		f.ledger(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// ledger answers for the accounts, payees, transactions and what is
// scheduled. Asked from nothing it sends everything; asked from where the
// last read stopped it sends only what changed since, which is `later`.
func (f *fakeYNAB) ledger(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	known := r.URL.Query().Get("last_knowledge_of_server")
	f.ledgerCalls = append(f.ledgerCalls, kind+"@"+known+r.URL.Query().Get("since_date"))
	if known != "" && kind != "scheduled_transactions" {
		_, _ = fmt.Fprintf(w, `{"data":{%q:[%s],"server_knowledge":20}}`, kind, f.later[kind])
		return
	}
	_, _ = w.Write([]byte(map[string]string{
		"accounts": `{"data":{"server_knowledge":10,"accounts":[
			{"id":"a-check","name":"Checking","type":"checking","on_budget":true,"closed":false,"balance":2500000,
			 "cleared_balance":2400000,"uncleared_balance":100000,"deleted":false},
			{"id":"a-old","name":"Old card","type":"creditCard","on_budget":true,"closed":true,"balance":0,
			 "cleared_balance":0,"uncleared_balance":0,"deleted":false}]}}`,
		"payees": `{"data":{"server_knowledge":10,"payees":[
			{"id":"p-market","name":"The market","transfer_account_id":null,"deleted":false},
			{"id":"p-gone","name":"Gone","transfer_account_id":null,"deleted":true}]}}`,
		"transactions": `{"data":{"server_knowledge":10,"transactions":[
			{"id":"t-shop","date":"2026-12-10","amount":-93210,"memo":"weekly","cleared":"cleared","approved":true,
			 "flag_color":null,"account_id":"a-check","payee_id":"p-market","payee_name":"The market",
			 "category_id":"c-split","category_name":"Split","transfer_account_id":null,"deleted":false,
			 "subtransactions":[
			  {"id":"s-food","transaction_id":"t-shop","amount":-80000,"memo":"food","payee_id":null,"payee_name":null,
			   "category_id":"c-groceries","category_name":"Groceries","transfer_account_id":null,"deleted":false},
			  {"id":"s-soap","transaction_id":"t-shop","amount":-13210,"memo":null,"payee_id":null,"payee_name":null,
			   "category_id":"c-home","category_name":"Household","transfer_account_id":null,"deleted":false}]},
			{"id":"t-cafe","date":"2026-12-12","amount":-4500,"memo":null,"cleared":"uncleared","approved":false,
			 "flag_color":"red","account_id":"a-check","payee_id":"p-cafe","payee_name":"Cafe",
			 "category_id":"c-eating","category_name":"Eating out","transfer_account_id":null,"deleted":false,
			 "subtransactions":[]}]}}`,
		"scheduled_transactions": `{"data":{"server_knowledge":10,"scheduled_transactions":[
			{"id":"sch-music","date_first":"2026-01-05","date_next":"2027-01-05","frequency":"monthly","amount":-15990,
			 "memo":null,"account_id":"a-check","payee_name":"Music","category_name":"Split","deleted":false,"subtransactions":[
			  {"id":"sch-music-a","scheduled_transaction_id":"sch-music","amount":-9990,"memo":null,"payee_name":null,
			   "category_name":"Subscriptions","deleted":false},
			  {"id":"sch-music-b","scheduled_transaction_id":"sch-music","amount":-6000,"memo":"family plan","payee_name":null,
			   "category_name":"Kids","deleted":false}]}]}}`,
	}[kind]))
}

// The budget, start to finish, against a YNAB this test runs: not set up,
// set up, connected by a parent, an access token that runs out and is
// renewed, failing, a permission taken back, and recovered. Nothing here
// reaches the internet.
func TestTheBudgetIsReadFromYNAB(t *testing.T) {
	t.Parallel()
	fake := &fakeYNAB{status: http.StatusOK, month: `{"data":{"month":{"month":"2026-12-01","income":7400000,"categories":[
		{"id":"c-groceries","category_group_id":"g-everyday","category_group_name":"Everyday","name":"Groceries","budgeted":800000,"activity":-412340},
		{"id":"c-eating","category_group_id":"g-everyday","category_group_name":"Everyday","name":"Eating out","budgeted":200000,"activity":-200000},
		{"id":"c-old","category_group_name":"Everyday","name":"Old","deleted":true,"budgeted":0,"activity":0},
		{"id":"c-card","category_group_id":"g-cards","category_group_name":"Credit Card Payments","name":"Visa","budgeted":90000,"activity":-90000},
		{"id":"c-ready","category_group_id":"g-internal","category_group_name":"Internal Master Category","name":"Inflow: Ready to Assign","budgeted":0,"activity":500000}]}}}`}
	yn := httptest.NewServer(fake)
	t.Cleanup(yn.Close)
	api, app := apitest.WithOutside("https://api.ynab.com", yn.URL), apitest.WithOutside("https://app.ynab.com", yn.URL)

	find := func(t *testing.T, env *apitest.Env) wire.Integration {
		t.Helper()
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
			if i.Key == ynab.Key {
				return i
			}
		}
		t.Fatal("the budget is not among the integrations")
		return wire.Integration{}
	}
	tick := func(t *testing.T, env *apitest.Env) error {
		t.Helper()
		for _, job := range env.Modules.Jobs() {
			if job.Name == "ynab.sync" {
				return job.Run(t.Context())
			}
		}
		t.Fatal("the budget's job is not among the registry's")
		return nil
	}
	month := dates.MustParse("2026-12-01")
	kept := func(t *testing.T, env *apitest.Env) []money.Category {
		t.Helper()
		rows, err := money.ListCategories(context.WithoutCancel(t.Context()), env.DB, month)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}

	// Not set up: it names the variables, the job asks YNAB nothing, and
	// nobody can be sent to connect.
	bare := moduletest.New(t, api, app)
	if got := find(t, bare); got.State != "needs_setup" || got.Module != "money" || !slices.Equal(got.MissingEnv,
		[]string{"INTEGRATION_YNAB_CLIENT_ID", "INTEGRATION_YNAB_CLIENT_SECRET"}) {
		t.Fatalf("with no client: %+v", got)
	}
	if err := tick(t, bare); err != nil || fake.apiCalls+len(fake.tokenCalls) != 0 {
		t.Fatalf("a sync that is not set up: %v", err)
	}
	apitest.WantStatus(t, apitest.Do(t, bare.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/authorize", nil),
		http.StatusConflict)

	// Set up, and waiting for a parent to connect.
	env := moduletest.New(t, api, app, apitest.WithSecrets(map[string]map[string]string{
		ynab.Key: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret},
	}))
	alex := env.AsParent(t)
	if got := find(t, env); got.State != "needs_connecting" || !got.IsPerPerson || len(got.Accounts) != 0 || got.NextSyncAt != nil {
		t.Fatalf("set up, nobody connected: %+v", got)
	}
	if err := tick(t, env); err != nil || fake.apiCalls != 0 {
		t.Fatalf("a sync with nobody connected: %v after %d calls", err, fake.apiCalls)
	}
	// Only a parent, as themselves, may begin; a state nobody was sent with
	// connects nothing.
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodPost, "/api/v1/integrations/ynab/authorize", nil),
		http.StatusForbidden)
	if to := apitest.Callback(t, env, ynab.Key, "made-up", "a-code"); !strings.HasSuffix(to, "/admin/integrations?connect=expired&integration=ynab") {
		t.Fatalf("a made-up state was sent on to %q", to)
	}

	// Connected: the parent comes back with a code, it is traded, and the
	// month is read into the module's table at once.
	if to := apitest.Authorize(t, alex, ynab.Key, "a-code"); to != apitest.PublicURL+"/admin/integrations?connect=done&integration=ynab" {
		t.Fatalf("sent on to %q", to)
	}
	connected := find(t, env)
	if connected.State != "connected" || len(connected.Accounts) != 1 || connected.Accounts[0].PersonID != alex.PersonID ||
		connected.Accounts[0].State != "connected" || !connected.NextSyncAt.Equal(apitest.Now.Add(time.Hour)) {
		t.Fatalf("after connecting: %+v", connected)
	}
	rows := kept(t, env)
	// Kept by group then name: YNAB's own order is not steady. What YNAB
	// keeps for paying cards and for what is ready to assign is not spending,
	// and is not kept.
	if len(rows) != 2 || rows[1].Name != "Groceries" || rows[1].BudgetedMilli != 800000 || rows[1].SpentMilli != 412340 ||
		rows[0].Name != "Eating out" || rows[0].Group != "Everyday" {
		t.Fatalf("kept after the first sync: %+v", rows)
	}
	// What came in is kept with the month, as YNAB counts it.
	if in, ok, err := money.IncomeOf(context.WithoutCancel(t.Context()), env.DB, month); err != nil || !ok || in != 7_400_000 {
		t.Fatalf("income kept after the first sync: %d, %v, %v", in, ok, err)
	}

	// The budget is listed for a parent to show to some of the family as the
	// budget app arranges it: a group under the budget, a category under
	// its group, and all of it the parents' alone until one of them says.
	var budget []wire.VisibleThing
	for _, thing := range apitest.Decode[wire.Visibility](t,
		apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/visibility", nil)).Things {
		// Its page is a thing too; this is what it keeps.
		if thing.Module == "money" && !strings.HasPrefix(thing.ID, "money.page") {
			budget = append(budget, thing)
		}
	}
	if len(budget) != 8 || budget[7].ID != "money.account.a-check" || budget[4].ID != "money.ledger" || budget[0].ID != "money.budget" || budget[1].Name != "Everyday" || budget[1].Parent != "money.budget" ||
		budget[2].Parent != budget[1].ID || budget[3].ID != "money.category.c-groceries" || budget[6].ID != "money.accounts" ||
		budget[5].ID != "money.flow" || budget[5].Parent != "" || budget[5].Name != "Money in and out" ||
		slices.ContainsFunc(budget, func(thing wire.VisibleThing) bool { return thing.IsOpen }) {
		t.Fatalf("the budget as things: %+v", budget)
	}

	// The same month sent in another order is no change at all.
	fake.set(func(f *fakeYNAB) {
		f.month = `{"data":{"month":{"month":"2026-12-01","income":7400000,"categories":[
		{"id":"c-eating","category_group_id":"g-everyday","category_group_name":"Everyday","name":"Eating out","budgeted":200000,"activity":-200000},
		{"id":"c-groceries","category_group_id":"g-everyday","category_group_name":"Everyday","name":"Groceries","budgeted":800000,"activity":-412340}]}}}`
	})
	env.Clock.Advance(time.Minute)
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/sync", nil), http.StatusOK)
	for _, row := range kept(t, env) {
		if !row.UpdatedAt.Equal(rows[0].UpdatedAt) {
			t.Fatalf("a month in another order rewrote %s", row.Name)
		}
	}

	// What came in in a month before the year that is kept goes with that
	// month at the next read.
	stale := dates.MustParse("2025-11-01")
	if err := money.SaveIncome(context.WithoutCancel(t.Context()), env.DB, stale, 6_000_000); err != nil {
		t.Fatal(err)
	}

	// It is hourly, and the access token it was given is used while it
	// lasts: nothing is asked before it is due, and no token is bought.
	before := fake.apiCalls
	env.Clock.Advance(59 * time.Minute)
	if err := tick(t, env); err != nil || fake.apiCalls != before {
		t.Fatalf("a tick before it is due: %v, %d calls", err, fake.apiCalls-before)
	}
	env.Clock.Advance(2 * time.Minute)
	// A read asks YNAB for its data and buys one token.
	if err := tick(t, env); err != nil || fake.apiCalls <= before || len(fake.tokenCalls) != 1 {
		t.Fatalf("a tick when it is due: %v, %d calls, tokens %v", err, fake.apiCalls-before, fake.tokenCalls)
	}
	// The year that is kept: the three months the budget has, with what is
	// left and the target of each category, and nothing from before it.
	for _, older := range []string{"2026-11-01", "2026-10-01"} {
		rows, err := money.ListCategories(context.WithoutCancel(t.Context()), env.DB, dates.MustParse(older))
		if err != nil || len(rows) != 1 || rows[0].BalanceMilli != 50000 || rows[0].TargetKind != source.TargetSpend ||
			rows[0].TargetMilli != 700000 || rows[0].TargetPercent != 100 {
			t.Fatalf("kept for %s: %+v, %v", older, rows, err)
		}
	}
	if rows, err := money.ListCategories(context.WithoutCancel(t.Context()), env.DB, dates.MustParse("2025-11-01")); err != nil || len(rows) != 0 {
		t.Fatalf("a month before the year that is kept: %+v, %v", rows, err)
	}
	if in, ok, err := money.IncomeOf(context.WithoutCancel(t.Context()), env.DB, stale); err != nil || ok {
		t.Fatalf("income of a month before the year that is kept: %d, %v, %v", in, ok, err)
	}
	holds := find(t, env).Holds
	held := make([]string, 0, len(holds))
	for _, h := range holds {
		held = append(held, h.Name+": "+h.Detail)
	}
	if !slices.Equal(held, []string{"Months: 3", "Accounts: 2", "Transactions: 2", "Scheduled: 1", "Payees: 1"}) {
		t.Fatalf("what the budget holds: %v", held)
	}
	// The ledger. The first read asked for everything from a year back; the
	// ones since say how far they had read, and are sent only what changed.
	if !slices.Equal(fake.ledgerCalls[:4], []string{
		"accounts@", "payees@", "transactions@2025-12-01",
		"scheduled_transactions@",
	}) || len(fake.ledgerCalls) < 7 || fake.ledgerCalls[6] != "transactions@102025-12-01" {
		t.Fatalf("the reads of the ledger: %v", fake.ledgerCalls)
	}
	ledger := func(t *testing.T) (rows, lines []money.Transaction) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		rows, err := money.ListTransactions(ctx, env.DB)
		if err != nil {
			t.Fatal(err)
		}
		lines, err = money.ListLines(ctx, env.DB, "t-shop")
		if err != nil {
			t.Fatal(err)
		}
		return rows, lines
	}
	// A split is its transaction and a row for each line, which takes the
	// day, the account and who was paid from it.
	paid, lines := ledger(t)
	if len(paid) != 2 || paid[0].Ref != "t-cafe" || paid[0].Approved ||
		paid[1].Ref != "t-shop" || paid[1].AmountMilli != -93210 || paid[1].Cleared != "cleared" || paid[1].Memo != "weekly" ||
		len(lines) != 2 || lines[0].CategoryName != "Groceries" || lines[0].AmountMilli != -80000 ||
		lines[0].PayeeName != "The market" || lines[0].On != paid[1].On || lines[0].AccountRef != "a-check" {
		t.Fatalf("the transactions kept: %+v\nlines: %+v", paid, lines)
	}
	// One transaction waits for a parent: they are told, with a count and
	// no amount, and a child and the bare wall are told nothing.
	waiting := func(c *apitest.Client) []wire.Notice {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		var out []wire.Notice
		for _, n := range apitest.Decode[wire.NoticeList](t, resp).Notices {
			if n.Type == "money.waiting" {
				out = append(out, n)
			}
		}
		return out
	}
	if got := waiting(env.AsParent(t)); len(got) != 1 || got[0].Count != 1 || strings.ContainsAny(got[0].Title+got[0].Detail, "$") {
		t.Fatalf("the parent's notice: %+v", got)
	}
	if got := waiting(env.AsPerson(t, env.Person(t, "Fi").ID)); len(got) != 0 {
		t.Fatalf("a child was told: %+v", got)
	}
	if got := waiting(env.AsDevice(t)); len(got) != 0 {
		t.Fatalf("the bare wall was told: %+v", got)
	}
	// The checking account is renamed in YNAB: the next read keeps its ref.
	fake.set(func(f *fakeYNAB) {
		f.later = map[string]string{"accounts": `
			{"id":"a-check","name":"Bills","type":"checking","on_budget":true,"closed":false,"balance":2500000,
			 "cleared_balance":2400000,"uncleared_balance":100000,"deleted":false}`}
	})
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/sync", nil),
		http.StatusOK)
	if got := apitest.Decode[wire.MoneyAccounts](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
		"/api/v1/money/accounts", nil)).Accounts; len(got) != 1 || got[0].Ref != "a-check" || got[0].Name != "Bills" {
		t.Fatalf("the accounts after a rename: %+v", got)
	}
	// Since then the cafe was given another category, the shop is no longer
	// split, and a transaction was deleted in YNAB.
	fake.set(func(f *fakeYNAB) {
		f.later = map[string]string{"transactions": `
			{"id":"t-cafe","date":"2026-12-12","amount":-4500,"memo":null,"cleared":"cleared","approved":true,
			 "flag_color":null,"account_id":"a-check","payee_id":"p-cafe","payee_name":"Cafe",
			 "category_id":"c-fun","category_name":"Fun","transfer_account_id":null,"deleted":false,"subtransactions":[]},
			{"id":"t-shop","date":"2026-12-10","amount":-93210,"memo":"weekly","cleared":"reconciled","approved":true,
			 "flag_color":null,"account_id":"a-check","payee_id":"p-market","payee_name":"The market",
			 "category_id":"c-groceries","category_name":"Groceries","transfer_account_id":null,"deleted":false,
			 "subtransactions":[]},
			{"id":"t-never","date":"2026-12-01","amount":-1,"cleared":"cleared","approved":true,"account_id":"a-check",
			 "deleted":true,"subtransactions":[]}`}
	})
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/sync", nil),
		http.StatusOK)
	paid, lines = ledger(t)
	if len(paid) != 2 || paid[0].CategoryName != "Fun" || !paid[0].Approved ||
		paid[1].Cleared != "reconciled" || paid[1].CategoryName != "Groceries" || len(lines) != 0 {
		t.Fatalf("the transactions after a change: %+v\nlines: %+v", paid, lines)
	}
	// Nothing waits any more, so the notice is gone.
	if got := waiting(env.AsParent(t)); len(got) != 0 {
		t.Fatalf("the notice stayed after nothing waits: %+v", got)
	}
	// YNAB keeps both halves of a matched pair and shows one. A read of
	// changes brings the hidden half as if it were any transaction; a whole
	// read does not. So a matched transaction that is not kept makes the
	// transactions be read whole at once, and the table is made to match
	// that: the hidden half is never kept, and the money is not counted
	// twice.
	fake.set(func(f *fakeYNAB) {
		f.later = map[string]string{"transactions": `
			{"id":"t-bank","date":"2026-12-12","amount":-4500,"memo":null,"cleared":"cleared","approved":false,
			 "flag_color":null,"account_id":"a-check","payee_id":"p-cafe","payee_name":"Cafe","matched_transaction_id":"t-cafe",
			 "category_id":null,"category_name":null,"transfer_account_id":null,"deleted":false,"subtransactions":[]}`}
	})
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/sync", nil),
		http.StatusOK)
	paid, lines = ledger(t)
	var reads []string
	fake.set(func(f *fakeYNAB) { reads = f.ledgerCalls[len(f.ledgerCalls)-3:] })
	if len(paid) != 2 || paid[0].Ref != "t-cafe" || paid[0].CategoryName != "Eating out" || len(lines) != 2 ||
		!slices.Equal(reads, []string{"transactions@202025-12-01", "transactions@2025-12-01", "scheduled_transactions@"}) {
		t.Fatalf("after a hidden half of a matched pair: %+v\nlines: %+v\nreads: %v", paid, lines, reads)
	}
	fake.set(func(f *fakeYNAB) { f.later = nil })
	// The log says what really changed and what about it, never how much:
	// the read of changes named the cafe's new category, and the whole
	// read that followed wrote only the rows that differed, not the year.
	lately := apitest.Decode[wire.LogList](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
		"/api/v1/logs?source=sync&module=money&level=debug,info,warn,error&limit=2", nil)).Entries
	var hows []string
	for _, entry := range lately {
		for _, change := range entry.Changes {
			hows = append(hows, change.Did+" "+change.What+" "+change.Name+": "+change.How)
		}
	}
	slices.Sort(hows)
	if !slices.Equal(hows, []string{
		"changed transaction Cafe: category, cleared, approved",
		"changed transaction Cafe: category, cleared, approved",
		"changed transaction The market: category, cleared, split",
		"changed transaction The market: category, cleared, split",
	}) {
		t.Fatalf("what the log says changed: %q", hows)
	}
	// With two budgets and none picked it reads neither and waits for a
	// parent to choose (the next test is about that); with one it reads it.
	fake.set(func(f *fakeYNAB) {
		f.plans = `{"data":{"plans":[{"id":"family","name":"Family"},{"id":"work","name":"Work"}]}}`
	})
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/sync", nil),
		http.StatusOK)
	if got := find(t, env); got.State != "needs_choice" || got.Needs == nil || got.Needs.Field != "budget" {
		t.Fatalf("two budgets and none picked: %+v", got)
	}
	fake.set(func(f *fakeYNAB) { f.plans = "" })
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/sync", nil),
		http.StatusOK)
	// What a parent can look into names who was paid and when, never how
	// much.
	heldResp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations/ynab/holds/transactions", nil)
	apitest.WantStatus(t, heldResp, http.StatusOK)
	shown := apitest.Decode[wire.IntegrationHeldList](t, heldResp).Items
	if len(shown) != 2 || shown[0].Name != "Cafe" || shown[0].Detail != "2026-12-12, Eating out" {
		t.Fatalf("the transactions a parent is shown: %+v", shown)
	}

	// The access token runs out after two hours. The next syncs buy a new
	// one each time with the refresh token YNAB gave last, which is only
	// good once: the new one was kept.
	for range 2 {
		env.Clock.Advance(3 * time.Hour)
		if err := tick(t, env); err != nil {
			t.Fatalf("a sync after the access token ran out: %v", err)
		}
	}
	if !slices.Equal(fake.tokenCalls, []string{"authorization_code", "refresh_token", "refresh_token"}) {
		t.Fatalf("token calls: %v", fake.tokenCalls)
	}

	// A parent picks another budget and the next sync follows it: spending
	// moved, a category went away.
	fake.set(func(f *fakeYNAB) {
		f.month = `{"data":{"month":{"categories":[
		{"id":"c-groceries","category_group_id":"g-everyday","category_group_name":"Everyday","name":"Groceries","budgeted":800000,"activity":-500000}]}}}`
	})
	apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/ynab",
		wire.IntegrationInput{Settings: map[string]string{"budget": "family"}}), http.StatusOK)
	if err := tick(t, env); err != nil {
		t.Fatal(err)
	}
	if rows = kept(t, env); len(rows) != 1 || rows[0].SpentMilli != 500000 {
		t.Fatalf("kept after the month moved: %+v", rows)
	}

	// Failing: Admin says so in a sentence that names nothing, the parents
	// get one notice however often it is tried, and what was kept stays.
	notices := func() []wire.Notice {
		t.Helper()
		var out []wire.Notice
		for _, n := range apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil)).Notices {
			if n.Type != "money.waiting" { // the waiting count has its own test above
				out = append(out, n)
			}
		}
		return out
	}
	fake.set(func(f *fakeYNAB) { f.status = http.StatusBadGateway })
	for range 2 {
		env.Clock.Advance(61 * time.Minute)
		if err := tick(t, env); err == nil {
			t.Fatal("a sync against a dead YNAB did not fail")
		}
	}
	failing := find(t, env)
	if failing.State != "failing" || failing.Failure != "It did not answer." || failing.Failures != 2 || failing.OKAt == nil ||
		failing.Accounts[0].State != "failing" {
		t.Fatalf("while it is down: %+v", failing)
	}
	up := notices()
	if len(up) != 1 || up[0].Type != "admin.integration" || up[0].Subject != ynab.Key || up[0].Title != "YNAB is not answering" {
		t.Fatalf("notices while it is down: %+v", up)
	}
	if len(kept(t, env)) != 1 {
		t.Fatal("a failed sync threw away what was kept")
	}

	// The permission is taken back in YNAB: once the access token runs out
	// no new one can be bought, and Admin says what to do about it.
	fake.set(func(f *fakeYNAB) { f.status, f.revoked = http.StatusOK, true })
	env.Clock.Advance(3 * time.Hour)
	// Asking says so at once, as a 502, and the list says the same after.
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/check", nil),
		http.StatusBadGateway)
	revoked := find(t, env)
	if revoked.State != "failing" || revoked.Failure != "It needs connecting again." {
		t.Fatalf("after the permission was taken back: %+v", revoked)
	}

	// Nothing a screen is given names a secret, a token or where YNAB is,
	// and the log carries counts, never an amount.
	runs := apitest.Decode[wire.LogList](t,
		apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?level=debug,info,warn,error&subject=ynab", nil)).Entries
	said := make([]string, 0, len(runs)*2+5)
	said = append(said, failing.Failure, revoked.Failure, up[0].Title, up[0].Detail, notices()[0].Detail)
	for _, run := range runs {
		said = append(said, run.Message, run.Detail)
	}
	for _, text := range said {
		for _, secret := range []string{clientSecret, clientID, "access-", "refresh-", yn.URL, "ynab.com"} {
			if strings.Contains(text, secret) {
				t.Fatalf("what a screen is told names %q: %q", secret, text)
			}
		}
	}
	// The calls in the log say where each went, and never what it carried.
	calls := 0
	for _, run := range runs {
		for _, secret := range []string{clientSecret, "access-", "refresh-", "?"} {
			if strings.Contains(run.Error, secret) {
				t.Fatalf("an error in the log carries %q: %q", secret, run.Error)
			}
		}
		for _, step := range run.Calls {
			calls++
			for _, secret := range []string{clientSecret, clientID, "access-", "refresh-", "?"} {
				if strings.Contains(step.Request+step.Note, secret) {
					t.Fatalf("a call in the log carries %q: %+v", secret, step)
				}
			}
		}
	}
	first := runs[len(runs)-1]
	facts := first.Fields
	if runs[0].Kind != "check" || runs[0].Level != "error" || runs[0].Code != "upstream_revoked" || first.Kind != "sync" ||
		facts["fetched"] != "11" || facts["changed"] != "10" ||
		first.PersonID == nil || *first.PersonID != alex.PersonID || calls == 0 ||
		first.Calls[len(first.Calls)-1].Request != "GET api.ynab.com/v1/plans/family/scheduled_transactions" {
		t.Fatalf("the log: %+v", runs)
	}
	// What the first read changed is named, category by category, and never
	// with a number.
	if len(first.Changes) != 10 || first.Changes[3].In != "October 2026, Everyday" || first.Changes[0].Did != "added" || first.Changes[0].What != "category" ||
		first.Changes[0].Name == "" || strings.ContainsAny(first.Changes[0].Name+first.Changes[0].In, "0123456789") {
		t.Fatalf("what the first read changed: %+v", first.Changes)
	}

	// Nothing in the log is an amount of money: not in what changed, not
	// in a call's address, and not what came in.
	// An amount counts only standing on its own: 4500 inside a timestamp's
	// nanoseconds is not one.
	for _, amount := range []int64{93210, 80000, 13210, 4500, 2500000, 15990, 412340, 7400000} {
		if all := fmt.Sprintf("%+v", runs); apitest.HoldsAmount(all, amount) {
			t.Fatalf("the log carries the amount %d", amount)
		}
	}

	// Recovered: the other parent connects. The budget is the household's,
	// so hers replaces his; Admin says connected and the notice comes down.
	fake.set(func(f *fakeYNAB) { f.revoked = false })
	// (A session does not outlive the hours this test has skipped, so each
	// later request signs in afresh.)
	jo := env.AsPerson(t, env.Person(t, "Jo").ID)
	apitest.Authorize(t, jo, ynab.Key, "a-code")
	back := find(t, env)
	if back.State != "connected" || back.Failures != 0 || len(back.Accounts) != 1 || back.Accounts[0].PersonID != jo.PersonID {
		t.Fatalf("after connecting again: %+v", back)
	}
	if up := notices(); len(up) != 0 {
		t.Fatalf("notices after it came back: %+v", up)
	}

	// A parent can forget the connection, and only a parent may sync.
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodPost, "/api/v1/integrations/ynab/sync", nil), http.StatusForbidden)
	gone := apitest.Do(t, env.AsParent(t), http.MethodDelete, fmt.Sprintf("/api/v1/integrations/ynab/accounts/%d", jo.PersonID), nil)
	apitest.WantStatus(t, gone, http.StatusOK)
	if got := apitest.Decode[wire.Integration](t, gone); got.State != "needs_connecting" || len(got.Accounts) != 0 {
		t.Fatalf("after disconnecting: %+v", got)
	}
}

// Two requests that find the access token run out at the same moment must
// trade the single-use refresh token once between them, not twice.
func TestTwoRefreshesAtOnceTradeTheTokenOnce(t *testing.T) {
	t.Parallel()
	fake := &fakeYNAB{status: http.StatusOK}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	env := moduletest.New(t, apitest.WithOutside("https://api.ynab.com", server.URL), apitest.WithOutside("https://app.ynab.com", server.URL),
		apitest.WithSecrets(map[string]map[string]string{ynab.Key: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret}}))
	apitest.Authorize(t, env.AsParent(t), ynab.Key, "a-code")
	env.Clock.Advance(3 * time.Hour)

	parent := env.AsParent(t)
	const callers = 6
	statuses := make(chan int, callers)
	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/integrations/ynab/fields/budget/choices", nil)
			statuses <- resp.StatusCode
		}()
	}
	wg.Wait()
	close(statuses)
	for status := range statuses {
		if status != http.StatusOK {
			t.Errorf("a caller got %d", status)
		}
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if !slices.Equal(fake.tokenCalls, []string{"authorization_code", "refresh_token"}) {
		t.Fatalf("token calls: %v", fake.tokenCalls)
	}
}

// authorizations is how many connecting questions are out.
func authorizations(t *testing.T, env *apitest.Env) int64 {
	t.Helper()
	n, err := store.QueryOne(context.WithoutCancel(t.Context()), env.DB, "count authorizations", store.Value[int64],
		`SELECT count(*) FROM integration_authorizations`)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func connectedBudget(t *testing.T) *apitest.Env {
	t.Helper()
	fake := &fakeYNAB{status: http.StatusOK}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	return moduletest.New(t, apitest.WithOutside("https://api.ynab.com", server.URL), apitest.WithOutside("https://app.ynab.com", server.URL),
		apitest.WithSecrets(map[string]map[string]string{ynab.Key: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret}}))
}

// The budget is the household's and a parent's: a parent cannot connect it
// under a child's profile, and nothing is stored when they try.
func TestTheBudgetIsNotConnectedForAChild(t *testing.T) {
	t.Parallel()
	env := connectedBudget(t)
	kai, err := env.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Kai", Initial: "K", Color: "#12b886", Role: "kid", SortOrder: 9, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/authorize", map[string]any{"personId": kai.ID})
	apitest.WantStatus(t, resp, http.StatusConflict)
	if n := authorizations(t, env); n != 0 {
		t.Fatalf("%d authorizations were kept for a child", n)
	}
	accounts, err := env.DB.IntegrationAccounts(t.Context(), ynab.Key)
	if err != nil || len(accounts) != 0 {
		t.Fatalf("accounts after refusing: %v, %v", accounts, err)
	}
}

// A connecting link finished from a browser that did not begin it, or with
// the wrong cookie, connects nothing.
func TestAConnectingLinkNeedsTheBrowserThatBegan(t *testing.T) {
	t.Parallel()
	env := connectedBudget(t)
	begun := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/authorize", struct{}{})
	apitest.WantStatus(t, begun, http.StatusOK)
	sent, err := url.Parse(apitest.Decode[struct {
		URL string `json:"url"`
	}](t, begun).URL)
	if err != nil {
		t.Fatal(err)
	}
	state := sent.Query().Get("state")
	var cookie *http.Cookie
	for _, c := range begun.Cookies() {
		if c.Name == "hd_oauth" {
			cookie = c
		}
	}
	if cookie == nil || !cookie.HttpOnly || cookie.Path != "/api/v1/integrations/" || cookie.MaxAge != 600 ||
		cookie.SameSite != http.SameSiteLaxMode || cookie.Secure {
		t.Fatalf("the cookie: %+v", cookie)
	}
	failed := apitest.PublicURL + "/admin/integrations?connect=expired&integration=ynab"
	for name, browser := range map[string]string{"no cookie": "", "wrong cookie": "not-the-one"} {
		if to := apitest.CallbackFrom(t, env, ynab.Key, state, browser, "a-code"); to != failed {
			t.Fatalf("%s: sent on to %q", name, to)
		}
	}
	accounts, err := env.DB.IntegrationAccounts(t.Context(), ynab.Key)
	if err != nil || len(accounts) != 0 {
		t.Fatalf("accounts after a bad callback: %v, %v", accounts, err)
	}
	// The link is still good for the browser that began.
	if to := apitest.CallbackFrom(t, env, ynab.Key, state, cookie.Value, "a-code"); to != apitest.PublicURL+"/admin/integrations?connect=done&integration=ynab" {
		t.Fatalf("the right browser was sent on to %q", to)
	}
}
