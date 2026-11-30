package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	bindingConfigEnv    = "RADISHFORGE_GITEA_BINDING_CONFIG_FILE"
	bindingCallbackPath = "/api/v1/auth/gitea/callback"
	giteaBindingVersion = "28.2.0"
)

var instanceIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// This profile is intentionally fixed and is checked against the measured M0 contract.
var giteaBindingScopes = [...]string{"openid", "public-only", "email", "profile", "read:user"}

type giteaConfig struct {
	InstanceID   string `json:"instance_id"`
	Issuer       string `json:"issuer"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	IssuerCAFile string `json:"issuer_ca_file,omitempty"`
}

type giteaBinding struct {
	instanceID string
	issuer     string
	base       string
	client     *http.Client
	verifier   *oidc.IDTokenVerifier
	oauth      oauth2.Config
}

type giteaAccount struct {
	ID    string `json:"user_id"`
	Login string `json:"login"`
}

func openGiteaBinding(ctx context.Context, publicOrigin string) (*giteaBinding, error) {
	path, defined := os.LookupEnv(bindingConfigEnv)
	if !defined {
		return nil, nil
	}
	var cfg giteaConfig
	if err := readJSONConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", bindingConfigEnv, err)
	}
	transport, err := secureTransport(cfg.IssuerCAFile)
	if err != nil {
		return nil, err
	}
	return configureGitea(ctx, cfg, publicOrigin, transport)
}

func configureGitea(ctx context.Context, cfg giteaConfig, publicOrigin string, transport http.RoundTripper) (*giteaBinding, error) {
	issuer, err := parseHTTPS(cfg.Issuer)
	if err != nil || issuer.RawQuery != "" || issuer.ForceQuery ||
		(issuer.Path != "" && issuer.Path != "/") || !instanceIDPattern.MatchString(cfg.InstanceID) ||
		strings.TrimSpace(cfg.ClientID) == "" || strings.TrimSpace(cfg.ClientSecret) == "" {
		return nil, errors.New("Gitea binding requires an instance_id, an HTTPS issuer origin and confidential client credentials")
	}
	client := issuerClient(issuer, transport)
	base := origin(issuer)
	keySet := oidc.NewRemoteKeySet(oidc.ClientContext(ctx, client), base+"/login/oauth/keys")
	return &giteaBinding{
		instanceID: cfg.InstanceID, issuer: cfg.Issuer, base: base, client: client,
		verifier: oidc.NewVerifier(cfg.Issuer, keySet, &oidc.Config{ClientID: cfg.ClientID, SupportedSigningAlgs: []string{oidc.RS256}}),
		oauth: oauth2.Config{
			ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, RedirectURL: publicOrigin + bindingCallbackPath,
			Scopes: giteaBindingScopes[:],
			Endpoint: oauth2.Endpoint{
				AuthURL: base + "/login/oauth/authorize", TokenURL: base + "/login/oauth/access_token",
				AuthStyle: oauth2.AuthStyleInParams,
			},
		},
	}, nil
}

func (g *giteaBinding) checkVersion(ctx context.Context, accessToken string) error {
	var result struct {
		Version string `json:"version"`
	}
	if err := g.readJSON(ctx, http.MethodGet, "/api/v1/version", nil, accessToken, &result); err != nil {
		return err
	}
	if result.Version != giteaBindingVersion {
		return errIdentityRejected
	}
	return nil
}

func (g *giteaBinding) account(ctx context.Context, code, verifier, nonce string) (giteaAccount, error) {
	ctx = oidc.ClientContext(ctx, g.client)
	token, err := exchangeCode(ctx, &g.oauth, code, verifier)
	if err != nil {
		return giteaAccount{}, err
	}
	if !strings.EqualFold(token.TokenType, "Bearer") {
		return giteaAccount{}, errIdentityRejected
	}
	subject, err := verifyIdentity(ctx, g.verifier, token, g.issuer, g.oauth.ClientID, nonce)
	if err != nil {
		return giteaAccount{}, err
	}
	var grant struct {
		Active   bool   `json:"active"`
		Subject  string `json:"sub"`
		Scope    string `json:"scope"`
		ClientID string `json:"client_id"`
	}
	form := url.Values{"token": {token.AccessToken}}
	if err := g.readJSON(ctx, http.MethodPost, "/login/oauth/introspect", form, "", &grant); err != nil {
		return giteaAccount{}, err
	}
	if !grant.Active || grant.Subject != subject || (grant.ClientID != "" && grant.ClientID != g.oauth.ClientID) || !matchesGiteaScopes(grant.Scope) {
		return giteaAccount{}, errIdentityRejected
	}
	if err := g.checkVersion(ctx, token.AccessToken); err != nil {
		return giteaAccount{}, err
	}
	var account struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}
	if err := g.readJSON(ctx, http.MethodGet, "/api/v1/user", nil, token.AccessToken, &account); err != nil {
		return giteaAccount{}, err
	}
	if account.ID < 1 || strconv.FormatInt(account.ID, 10) != subject || strings.TrimSpace(account.Login) == "" || len(account.Login) > 255 {
		return giteaAccount{}, errIdentityRejected
	}
	return giteaAccount{ID: subject, Login: account.Login}, nil
}

func matchesGiteaScopes(scope string) bool {
	granted := strings.Split(scope, " ")
	if len(granted) != len(giteaBindingScopes) {
		return false
	}
	for _, required := range giteaBindingScopes {
		if !slices.Contains(granted, required) {
			return false
		}
	}
	return true
}

func (g *giteaBinding) readJSON(ctx context.Context, method, path string, form url.Values, bearer string, target any) error {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request, err := http.NewRequestWithContext(ctx, method, g.base+path, body)
	if err != nil {
		return errProviderUnavailable
	}
	request.Header.Set("Accept", "application/json")
	if form != nil {
		request.SetBasicAuth(g.oauth.ClientID, g.oauth.ClientSecret)
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}
	response, err := g.client.Do(request)
	if err != nil {
		return errProviderUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errIdentityRejected
	}
	decoder := json.NewDecoder(response.Body)
	if decoder.Decode(target) != nil || decoder.Decode(new(any)) != io.EOF {
		return errIdentityRejected
	}
	return nil
}
