package identity

import (
	"bytes"
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

const (
	configEnv    = "RADISHFORGE_OIDC_CONFIG_FILE"
	callbackPath = "/api/v1/auth/oidc/callback"
)

var errProviderUnavailable = errors.New("OIDC issuer unavailable")
var errIdentityRejected = errors.New("OIDC identity rejected")

type config struct {
	Issuer       string `json:"issuer"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RedirectURI  string `json:"redirect_uri"`
	IssuerCAFile string `json:"issuer_ca_file,omitempty"`
}

type Service struct {
	db           *pgxpool.Pool
	client       *http.Client
	verifier     *oidc.IDTokenVerifier
	oauth        oauth2.Config
	issuer       string
	publicOrigin string
	publicScheme string
	binding      *giteaOAuth
	resources    *resourceAuthorization
	issueWrites  *resourceAuthorization
}

// Open enables OIDC only when an administrator configures an issuer explicitly.
func Open(ctx context.Context, db *pgxpool.Pool) (*Service, error) {
	path, configured := os.LookupEnv(configEnv)
	resourcePath, resourcesConfigured := os.LookupEnv(resourceConfigEnv)
	issueWritePath, issueWritesConfigured := os.LookupEnv(issueWriteConfigEnv)
	if !configured {
		if resourcesConfigured {
			return nil, fmt.Errorf("%s requires a configured workbench OIDC session", resourceConfigEnv)
		}
		if issueWritesConfigured {
			return nil, fmt.Errorf("%s requires a configured workbench OIDC session", issueWriteConfigEnv)
		}
		if _, defined := os.LookupEnv(bindingConfigEnv); defined {
			return nil, fmt.Errorf("%s requires a configured workbench OIDC session", bindingConfigEnv)
		}
		return nil, nil
	}
	if db == nil {
		return nil, fmt.Errorf("%s requires a configured RadishForge database", configEnv)
	}
	cfg, err := readConfig(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", configEnv, err)
	}
	transport, err := secureTransport(cfg.IssuerCAFile)
	if err != nil {
		return nil, err
	}
	service, err := connect(ctx, db, cfg, transport)
	if err != nil {
		return nil, err
	}
	service.binding, err = openGiteaBinding(ctx, service.publicOrigin)
	if err != nil {
		return nil, err
	}
	if service.binding != nil && service.oauth.ClientID == service.binding.oauth.ClientID {
		issuer, _ := url.Parse(service.issuer) // connect has already validated the issuer.
		if origin(issuer) == service.binding.base {
			return nil, errors.New("workbench login and Gitea binding require separate OAuth clients")
		}
	}
	if resourcesConfigured {
		service.resources, err = service.openResourceAuthorization(ctx, resourcePath, readGrantPurpose)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", resourceConfigEnv, err)
		}
	}
	if issueWritesConfigured {
		if !resourcesConfigured {
			return nil, fmt.Errorf("%s requires %s", issueWriteConfigEnv, resourceConfigEnv)
		}
		service.issueWrites, err = service.openResourceAuthorization(ctx, issueWritePath, issueGrantPurpose)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", issueWriteConfigEnv, err)
		}
	}
	return service, nil
}

func secureTransport(caFile string) (*http.Transport, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSHandshakeTimeout = 4 * time.Second
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	if caFile != "" {
		pem, err := readBoundedFile(caFile, 64<<10)
		if err != nil {
			return nil, fmt.Errorf("OIDC issuer CA: %w", err)
		}
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(pem) {
			return nil, errors.New("OIDC issuer CA file has no usable PEM certificate")
		}
		transport.TLSClientConfig.RootCAs = roots
	}
	return transport, nil
}

func readConfig(path string) (config, error) {
	var cfg config
	err := readJSONConfig(path, &cfg)
	return cfg, err
}

func readJSONConfig(path string, target any) error {
	data, err := readBoundedFile(path, 16<<10)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil || decoder.Decode(new(any)) != io.EOF {
		return errors.New("expected one configuration JSON object with known fields")
	}
	return nil
}

func readBoundedFile(path string, limit int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("expected a readable regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("could not open file")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, fmt.Errorf("could not read file within %d bytes", limit)
	}
	return data, nil
}

func connect(ctx context.Context, db *pgxpool.Pool, cfg config, transport http.RoundTripper) (*Service, error) {
	issuer, err := parseHTTPS(cfg.Issuer)
	if err != nil || issuer.RawQuery != "" || issuer.ForceQuery {
		return nil, errors.New("OIDC issuer must be an HTTPS URL without a query")
	}
	redirect, err := url.Parse(cfg.RedirectURI)
	if err != nil || redirect.Hostname() == "" || redirect.User != nil || redirect.Fragment != "" ||
		redirect.EscapedPath() != callbackPath || redirect.ForceQuery || redirect.RawQuery != "" ||
		(redirect.Scheme != "https" && !(redirect.Scheme == "http" && isLoopback(redirect.Hostname()))) {
		return nil, fmt.Errorf("OIDC redirect_uri must be an HTTPS URL ending in %s, or an HTTP loopback URL with that path", callbackPath)
	}
	if strings.TrimSpace(cfg.ClientID) == "" || strings.TrimSpace(cfg.ClientSecret) == "" {
		return nil, errors.New("OIDC client_id and client_secret are required")
	}
	client := issuerClient(issuer, transport)
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, client), cfg.Issuer)
	if err != nil {
		return nil, errors.New("could not discover the configured OIDC issuer")
	}
	var metadata struct {
		JWKS string `json:"jwks_uri"`
	}
	if err := provider.Claims(&metadata); err != nil {
		return nil, errors.New("could not read OIDC issuer metadata")
	}
	endpoint := provider.Endpoint()
	for _, raw := range []string{endpoint.AuthURL, endpoint.TokenURL, metadata.JWKS} {
		u, err := parseHTTPS(raw)
		if err != nil || origin(u) != origin(issuer) {
			return nil, errors.New("OIDC authorization, token and JWKS URLs must stay within the configured HTTPS origin")
		}
	}
	// A fixed token endpoint authentication style avoids speculative exchanges.
	endpoint.AuthStyle = oauth2.AuthStyleInHeader
	return &Service{
		db: db, client: client, issuer: cfg.Issuer, publicOrigin: origin(redirect), publicScheme: redirect.Scheme,
		verifier: provider.Verifier(&oidc.Config{ClientID: cfg.ClientID, SupportedSigningAlgs: []string{oidc.RS256}}),
		oauth: oauth2.Config{
			ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, Endpoint: endpoint,
			RedirectURL: cfg.RedirectURI, Scopes: []string{oidc.ScopeOpenID},
		},
	}, nil
}

func parseHTTPS(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return nil, errors.New("invalid HTTPS URL")
	}
	return u, nil
}

func origin(u *url.URL) string {
	host := strings.ToLower(u.Host)
	if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
		host = strings.TrimSuffix(host, ":"+u.Port())
	}
	return u.Scheme + "://" + host
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.IsLoopback()
}

type issuerTransport struct {
	origin string
	next   http.RoundTripper
}

type upstreamServerStatus int

func (s upstreamServerStatus) Error() string { return fmt.Sprintf("upstream HTTP %d", s) }
func (s upstreamServerStatus) Unwrap() error { return errProviderUnavailable }

func issuerClient(issuer *url.URL, transport http.RoundTripper) *http.Client {
	return &http.Client{
		Transport:     issuerTransport{origin: origin(issuer), next: transport},
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (transport issuerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if origin(request.URL) != transport.origin || request.URL.User != nil {
		return nil, errProviderUnavailable
	}
	response, err := transport.next.RoundTrip(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errProviderUnavailable, err)
	}
	if response.StatusCode >= 500 {
		_ = response.Body.Close()
		return nil, upstreamServerStatus(response.StatusCode)
	}
	response.Body = http.MaxBytesReader(nil, response.Body, 512<<10)
	return response, nil
}

func (s *Service) exchange(ctx context.Context, code, verifier, nonce string) (string, error) {
	ctx = oidc.ClientContext(ctx, s.client)
	oauthToken, err := exchangeCode(ctx, &s.oauth, code, verifier)
	if err != nil {
		return "", err
	}
	return verifyIdentity(ctx, s.verifier, oauthToken, s.issuer, s.oauth.ClientID, nonce)
}

func exchangeCode(ctx context.Context, config *oauth2.Config, code, verifier string) (*oauth2.Token, error) {
	oauthToken, err := config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		if errors.Is(err, errProviderUnavailable) || errors.Is(err, context.DeadlineExceeded) {
			return nil, errProviderUnavailable
		}
		return nil, errIdentityRejected
	}
	return oauthToken, nil
}

func verifyIdentity(ctx context.Context, verifier *oidc.IDTokenVerifier, oauthToken *oauth2.Token, issuer, clientID, nonce string) (string, error) {
	raw, ok := oauthToken.Extra("id_token").(string)
	if !ok || raw == "" {
		return "", errIdentityRejected
	}
	token, err := verifier.Verify(ctx, raw)
	if err != nil {
		if errors.Is(err, errProviderUnavailable) || errors.Is(err, context.DeadlineExceeded) {
			return "", errProviderUnavailable
		}
		return "", errIdentityRejected
	}
	var claims struct {
		AuthorizedParty string `json:"azp"`
	}
	if token.Issuer != issuer || token.Subject == "" || len(token.Subject) > 255 ||
		subtle.ConstantTimeCompare([]byte(token.Nonce), []byte(nonce)) != 1 || token.Claims(&claims) != nil ||
		((len(token.Audience) > 1 || claims.AuthorizedParty != "") && claims.AuthorizedParty != clientID) {
		return "", errIdentityRejected
	}
	if token.AccessTokenHash != "" && token.VerifyAccessToken(oauthToken.AccessToken) != nil {
		return "", errIdentityRejected
	}
	return token.Subject, nil
}
