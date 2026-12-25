package oauth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
)

func init() {
	Register("google", &GoogleProvider{})
}

type GoogleProvider struct{}

type googleOAuthResponse struct {
	AccessToken  string `json:"access_token"`
	IDToken      string `json:"id_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
}

type googleUserInfo struct {
	Sub           string `json:"sub"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

func (p *GoogleProvider) GetName() string {
	return "Google"
}

func (p *GoogleProvider) IsEnabled() bool {
	return system_setting.GetGoogleSettings().Enabled
}

func (p *GoogleProvider) ExchangeToken(ctx context.Context, code string, _ *gin.Context) (*OAuthToken, error) {
	if code == "" {
		return nil, NewOAuthError(common.NewMessage(msgInvalidCode))
	}

	settings := system_setting.GetGoogleSettings()
	redirectURI := fmt.Sprintf("%s/oauth/google", strings.TrimRight(system_setting.ServerAddress, "/"))
	values := url.Values{}
	values.Set("client_id", settings.ClientId)
	values.Set("client_secret", settings.ClientSecret)
	values.Set("code", code)
	values.Set("grant_type", "authorization_code")
	values.Set("redirect_uri", redirectURI)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(values.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		logger.LogError(ctx, common.LogText("[OAuth-Google] ExchangeToken error: %s", err.Error()))
		return nil, NewOAuthErrorWithRaw(common.NewMessage(msgConnectFailed, map[string]any{"provider": "Google"}), err.Error())
	}
	defer res.Body.Close()

	var googleResp googleOAuthResponse
	if err := common.DecodeJson(res.Body, &googleResp); err != nil {
		logger.LogError(ctx, common.LogText("[OAuth-Google] ExchangeToken decode error: %s", err.Error()))
		return nil, err
	}
	if googleResp.AccessToken == "" {
		logger.LogError(ctx, common.LogText("[OAuth-Google] ExchangeToken failed: empty access token"))
		return nil, NewOAuthError(common.NewMessage(msgTokenFailed, map[string]any{"provider": "Google"}))
	}

	return &OAuthToken{
		AccessToken:  googleResp.AccessToken,
		TokenType:    googleResp.TokenType,
		RefreshToken: googleResp.RefreshToken,
		ExpiresIn:    googleResp.ExpiresIn,
		Scope:        googleResp.Scope,
		IDToken:      googleResp.IDToken,
	}, nil
}

func (p *GoogleProvider) fetchUserInfo(ctx context.Context, token *OAuthToken) (*googleUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	client := http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		logger.LogError(ctx, common.LogText("[OAuth-Google] GetUserInfo error: %s", err.Error()))
		return nil, NewOAuthErrorWithRaw(common.NewMessage(msgConnectFailed, map[string]any{"provider": "Google"}), err.Error())
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		logger.LogError(ctx, common.LogText("[OAuth-Google] GetUserInfo failed: status=%d", res.StatusCode))
		return nil, NewOAuthError(common.NewMessage(msgGetUserFailed))
	}

	var info googleUserInfo
	if err := common.DecodeJson(res.Body, &info); err != nil {
		return nil, err
	}
	if info.Sub == "" {
		return nil, NewOAuthError(common.NewMessage(msgUserInfoEmpty, map[string]any{"provider": "Google"}))
	}
	return &info, nil
}

func (p *GoogleProvider) GetUserInfo(ctx context.Context, token *OAuthToken) (*OAuthUser, error) {
	info, err := p.fetchUserInfo(ctx, token)
	if err != nil {
		return nil, err
	}
	username := info.Email
	if localPart, _, ok := strings.Cut(info.Email, "@"); ok && localPart != "" {
		username = localPart
	}
	if username == "" {
		username = info.Sub
	}
	email := ""
	if info.EmailVerified {
		email = info.Email
	}
	return &OAuthUser{
		ProviderUserID: info.Sub,
		Username:       username,
		DisplayName:    info.Name,
		Email:          email,
	}, nil
}

func (p *GoogleProvider) GetVerifiedEmails(ctx context.Context, token *OAuthToken) ([]string, error) {
	info, err := p.fetchUserInfo(ctx, token)
	if err != nil {
		return nil, err
	}
	if info.EmailVerified && info.Email != "" {
		return []string{info.Email}, nil
	}
	return nil, nil
}

func (p *GoogleProvider) IsUserIDTaken(providerUserID string) bool {
	return model.IsGoogleIdAlreadyTaken(providerUserID)
}

func (p *GoogleProvider) FillUserByProviderID(user *model.User, providerUserID string) error {
	user.GoogleId = providerUserID
	return user.FillUserByGoogleId()
}

func (p *GoogleProvider) SetProviderUserID(user *model.User, providerUserID string) {
	user.GoogleId = providerUserID
}

func (p *GoogleProvider) GetProviderPrefix() string {
	return "google_"
}

func (p *GoogleProvider) ProviderUserIDColumn() string {
	return "google_id"
}
