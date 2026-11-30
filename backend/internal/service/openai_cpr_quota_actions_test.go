//go:build unit

package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type cprQuotaActionsRepo struct {
	AccountRepository
	account *Account
	updates map[string]any
}

func (r *cprQuotaActionsRepo) GetByID(context.Context, int64) (*Account, error) {
	return snapshotOpenAIOutboundAccount(r.account), nil
}

func (r *cprQuotaActionsRepo) UpdateCPRQuotaSnapshot(_ context.Context, _ *Account, updates map[string]any) error {
	r.updates = updates
	return nil
}

func TestCPRQuotaActionsUseBoundManagementAccount(t *testing.T) {
	ctx := context.Background()
	account := newCPRTestAccount()
	repo := &cprQuotaActionsRepo{account: account}
	svc := &AccountUsageService{accountRepo: repo, cprQuotaService: NewCPRQuotaService(cprTestConfig())}
	const requestID = "390c2bc0-461d-4aa5-8e46-0c38bc7c8588"
	resetCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(cprAdminAPIKeyHeader) != cprTestAdminKey() {
			t.Error("missing management key")
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/admin/accounts/quota/refresh":
			var request map[string]string
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request["accountId"] != cprTestCPRAccount {
				t.Error("incorrect quota refresh account")
			}
			_, _ = w.Write([]byte(cprTestDetailJSON("normal", "plus", cprTestWindow("primary", 18000, 20, time.Now().Add(time.Hour).In(time.FixedZone("CPR", cprDisplayTimeOffset)).Format(cprDisplayTimeLayout)))))
		case r.Method == http.MethodGet && r.URL.Path == cprResetCreditsPath && r.URL.Query().Get("accountId") == cprTestCPRAccount:
			_, _ = w.Write([]byte(`{"code":200,"data":{"availableCount":1,"credits":[{"status":"available","expiresAt":"2026-12-01T00:00:00Z"}]}}`))
		case r.Method == http.MethodPost && r.URL.Path == cprResetCreditsPath:
			var request map[string]string
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request["accountId"] != cprTestCPRAccount || request["redeemRequestId"] != requestID {
				t.Error("incorrect reset account or idempotency ID")
			}
			resetCalls++
			_, _ = w.Write([]byte(`{"code":200,"data":{"code":"reset"}}`))
		default:
			t.Errorf("unexpected CPR route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	account.Credentials["admin_base_url"] = server.URL

	usage, err := svc.RefreshCPRQuota(ctx, account.ID)
	require.NoError(t, err)
	require.Empty(t, usage.Error)
	require.Equal(t, "3 分钟前", usage.CPRQuotaSourceAge)
	require.WithinDuration(t, *usage.UpdatedAt, *usage.CPRQueryAttemptedAt, time.Second)
	require.Equal(t, 20.0, usage.FiveHour.Utilization)
	require.Equal(t, usage.CPRQuotaSourceAge, repo.updates[CPRQuotaSourceAgeExtraKey])

	credits, err := svc.QueryCPRResetCredits(ctx, account.ID)
	require.NoError(t, err)
	require.Equal(t, 1, credits.AvailableCount)
	require.Len(t, credits.Credits, 1)
	_, err = svc.ConsumeCPRResetCredit(ctx, account.ID, "stale-binding", requestID)
	require.ErrorContains(t, err, "binding changed")
	result, err := svc.ConsumeCPRResetCredit(ctx, account.ID, credits.Binding, requestID)
	require.NoError(t, err)
	require.Equal(t, "reset", result.Code)
	require.Equal(t, 1, resetCalls)
}
