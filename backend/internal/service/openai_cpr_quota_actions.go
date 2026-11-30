package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

const cprResetCreditsPath = "/api/admin/accounts/reset-credits"

type CPRResetCredits struct {
	OpenAIRateLimitResetCredits
	Binding string `json:"binding"`
}

type CPRResetCreditResult struct {
	Code string `json:"code"`
}

func cprResetBinding(account *Account) string {
	identity := strings.TrimRight(account.GetCPRAdminBaseURL(), "/") + "\x00" + account.GetCPRAccountID()
	return fmt.Sprintf("%x", sha256.Sum256([]byte(identity)))
}

func (s *AccountUsageService) cprQuotaActionAccount(ctx context.Context, id int64) (*Account, error) {
	if adminaccess.RestrictedFromContext(ctx) != nil {
		return nil, infraerrors.Forbidden("CPR_ADMIN_REQUIRED", "CPR quota actions require full administrator access")
	}
	if s == nil || s.cprQuotaService == nil || s.accountRepo == nil {
		return nil, infraerrors.BadRequest("CPR_NOT_CONFIGURED", "CPR management is unavailable")
	}
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !account.IsCPR() || account.GetCPRAccountID() == "" || account.GetCPRAdminBaseURL() == "" || account.GetCPRAdminAPIKey() == "" {
		return nil, infraerrors.BadRequest("CPR_NOT_CONFIGURED", "Configure the CPR management connection and bound account")
	}
	return account, nil
}

func (s *AccountUsageService) RefreshCPRQuota(ctx context.Context, id int64) (*UsageInfo, error) {
	account, err := s.cprQuotaActionAccount(ctx, id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	usage := &UsageInfo{
		Source:            "passive",
		CPRQuotaSourceAge: account.GetExtraString(CPRQuotaSourceAgeExtraKey),
	}
	if updatedAt, err := parseTime(account.GetExtraString("codex_usage_updated_at")); err == nil {
		usage.UpdatedAt = &updatedAt
	}
	applyExtraToUsage(usage, account.Extra, now)

	var data cprAccountDetailData
	err = s.cprQuotaService.adminJSON(ctx, account.GetCPRAdminBaseURL(), account.GetCPRAdminAPIKey(), http.MethodPost,
		"/api/admin/accounts/quota/refresh", nil, map[string]string{"accountId": account.GetCPRAccountID()}, &data)
	var state *CPRAccountState
	if err == nil {
		if data.Account.ID == account.GetCPRAccountID() {
			state = buildCPRAccountState(&data.Account, time.Now())
		} else {
			err = ErrCPRAccountMissing
		}
	}
	s.applyCPRQuotaAttempt(ctx, account, state, usage, now, now, err)
	if usage.ErrorCode == "" {
		usage.Source = "active"
	}
	s.addOpenAIUsageWindowStats(ctx, account, usage, now)
	return usage, nil
}

func (s *AccountUsageService) QueryCPRResetCredits(ctx context.Context, id int64) (*CPRResetCredits, error) {
	account, err := s.cprQuotaActionAccount(ctx, id)
	if err != nil {
		return nil, err
	}
	var data struct {
		AvailableCount *int `json:"availableCount"`
		Credits        []struct {
			Status    string `json:"status"`
			ExpiresAt string `json:"expiresAt"`
		} `json:"credits"`
	}
	err = s.cprQuotaService.adminJSON(ctx, account.GetCPRAdminBaseURL(), account.GetCPRAdminAPIKey(), http.MethodGet,
		cprResetCreditsPath, url.Values{"accountId": {account.GetCPRAccountID()}}, nil, &data)
	if err != nil || data.AvailableCount == nil || *data.AvailableCount < 0 {
		return nil, infraerrors.New(http.StatusBadGateway, "CPR_RESET_CREDITS_QUERY_FAILED", "Unable to query CPR reset credits")
	}
	result := &CPRResetCredits{Binding: cprResetBinding(account)}
	result.AvailableCount = *data.AvailableCount
	for _, credit := range data.Credits {
		if expires, err := time.Parse(time.RFC3339Nano, credit.ExpiresAt); err == nil && credit.Status == "available" {
			result.Credits = append(result.Credits, OpenAIRateLimitResetCreditDetail{ExpiresAt: expires.Format(time.RFC3339Nano)})
		}
	}
	return result, nil
}

func (s *AccountUsageService) ConsumeCPRResetCredit(ctx context.Context, id int64, binding, requestID string) (*CPRResetCreditResult, error) {
	requestUUID, err := uuid.Parse(requestID)
	if err != nil || requestUUID.Version() != 4 || requestUUID.Variant() != uuid.RFC4122 || requestUUID.String() != requestID {
		return nil, infraerrors.BadRequest("CPR_INVALID_RESET_REQUEST", "Reset request ID must be a canonical UUID v4")
	}
	account, err := s.cprQuotaActionAccount(ctx, id)
	if err != nil {
		return nil, err
	}
	if binding != cprResetBinding(account) {
		return nil, infraerrors.Conflict("CPR_BINDING_CHANGED", "CPR account binding changed. Query the reset credits again.")
	}

	var result CPRResetCreditResult
	err = s.cprQuotaService.adminJSON(ctx, account.GetCPRAdminBaseURL(), account.GetCPRAdminAPIKey(), http.MethodPost,
		cprResetCreditsPath, nil, map[string]string{"accountId": account.GetCPRAccountID(), "redeemRequestId": requestID}, &result)
	if err != nil || result.Code == "" {
		return nil, infraerrors.New(http.StatusBadGateway, "CPR_RESET_UNCONFIRMED", "Unable to confirm the CPR reset. Retry using the same request ID.")
	}
	return &result, nil
}
