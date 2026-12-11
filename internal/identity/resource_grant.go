package identity

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	resourceConfigEnv   = "RADISHFORGE_GITEA_RESOURCE_CONFIG_FILE"
	issueWriteConfigEnv = "RADISHFORGE_GITEA_ISSUE_WRITE_CONFIG_FILE"
	resourcePath        = "/api/v1/auth/gitea/resource"
	resourceCallback    = resourcePath + "/callback"
)

var resourceScopes = [...]string{"openid", "read:user", "read:repository", "read:issue"}
var issueWriteScopes = [...]string{"openid", "read:user", "read:repository", "write:issue"}

type grantPurpose struct {
	name, path, anchor string
	scopes             []string
}

var readGrantPurpose = grantPurpose{"resource_read", resourcePath, "/#gitea-resource", resourceScopes[:]}
var issueGrantPurpose = grantPurpose{"issue_write", "/api/v1/auth/gitea/issue-write", "/#gitea-issue-write", issueWriteScopes[:]}

type resourceConfig struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	KeyFile      string `json:"key_file"`
}

type resourceKeyFile struct {
	ActiveKeyID string            `json:"active_key_id"`
	Keys        map[string]string `json:"keys"`
}

type resourceAuthorization struct {
	purpose   grantPurpose
	upstream  giteaOAuth
	activeKey string
	keys      map[string]cipher.AEAD
}

func (s *Service) openResourceAuthorization(ctx context.Context, path string, purpose grantPurpose) (*resourceAuthorization, error) {
	if s.binding == nil {
		return nil, errors.New("requires configured Gitea account binding")
	}
	var cfg resourceConfig
	if err := readJSONConfig(path, &cfg); err != nil {
		return nil, err
	}
	issuer, _ := url.Parse(s.issuer) // The workbench issuer was validated at connection time.
	if strings.TrimSpace(cfg.ClientID) == "" || strings.TrimSpace(cfg.ClientSecret) == "" ||
		cfg.ClientID == s.binding.oauth.ClientID ||
		(s.resources != nil && cfg.ClientID == s.resources.upstream.oauth.ClientID) ||
		(origin(issuer) == s.binding.base && cfg.ClientID == s.oauth.ClientID) {
		return nil, errors.New("requires separate resource OAuth client credentials")
	}
	info, err := os.Stat(cfg.KeyFile)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("resource key file must be a readable regular file accessible only to its owner")
	}
	var keyFile resourceKeyFile
	if err := readJSONConfig(cfg.KeyFile, &keyFile); err != nil {
		return nil, fmt.Errorf("resource key file: %w", err)
	}
	keys, err := resourceKeys(keyFile)
	if err != nil {
		return nil, err
	}

	// Resource consent uses the same proven instance and transport, with separate client credentials.
	upstream := *s.binding
	upstream.oauth.ClientID = cfg.ClientID
	upstream.oauth.ClientSecret = cfg.ClientSecret
	upstream.oauth.Scopes = purpose.scopes
	upstream.oauth.RedirectURL = s.publicOrigin + purpose.path + "/callback"
	keySet := oidc.NewRemoteKeySet(oidc.ClientContext(ctx, upstream.client), upstream.base+"/login/oauth/keys")
	upstream.verifier = oidc.NewVerifier(upstream.issuer, keySet, &oidc.Config{
		ClientID: cfg.ClientID, SupportedSigningAlgs: []string{oidc.RS256},
	})
	return &resourceAuthorization{purpose: purpose, upstream: upstream, activeKey: keyFile.ActiveKeyID, keys: keys}, nil
}

func resourceKeys(file resourceKeyFile) (map[string]cipher.AEAD, error) {
	keys := make(map[string]cipher.AEAD, len(file.Keys))
	for id, encoded := range file.Keys {
		key, err := base64.StdEncoding.Strict().DecodeString(encoded)
		if !instanceIDPattern.MatchString(id) || err != nil || len(key) != 32 {
			return nil, errors.New("each resource key requires a valid ID and 32 Base64-encoded bytes")
		}
		block, err := aes.NewCipher(key)
		clear(key)
		if err != nil {
			return nil, err
		}
		box, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return nil, err
		}
		keys[id] = box
	}
	if keys[file.ActiveKeyID] == nil {
		return nil, errors.New("active resource key is missing")
	}
	return keys, nil
}

type resourceTokens struct {
	Access  string
	Refresh string
}

func (g *resourceAuthorization) seal(principal resourcePrincipal, revision []byte, token *oauth2.Token) ([]byte, error) {
	if len(token.AccessToken) == 0 || len(token.AccessToken) > 16384 ||
		len(token.RefreshToken) == 0 || len(token.RefreshToken) > 16384 ||
		!token.Expiry.After(time.Now()) {
		return nil, errIdentityRejected
	}
	plaintext, err := json.Marshal(resourceTokens{Access: token.AccessToken, Refresh: token.RefreshToken})
	if err != nil {
		return nil, err
	}
	defer clear(plaintext)
	return g.keys[g.activeKey].Seal(nil, nil, plaintext, g.associatedData(principal, revision, g.activeKey)), nil
}

func (g *resourceAuthorization) unseal(principal resourcePrincipal, grant storedResourceGrant) (resourceTokens, error) {
	key := g.keys[grant.keyID]
	if key == nil {
		return resourceTokens{}, errors.New("resource key unavailable")
	}
	plaintext, err := key.Open(nil, nil, grant.credentials, g.associatedData(principal, grant.revision, grant.keyID))
	if err != nil {
		return resourceTokens{}, err
	}
	defer clear(plaintext)
	var tokens resourceTokens
	err = json.Unmarshal(plaintext, &tokens)
	return tokens, err
}

func (g *resourceAuthorization) associatedData(principal resourcePrincipal, revision []byte, keyID string) []byte {
	data, _ := json.Marshal([]string{
		"radishforge:gitea:" + g.purpose.name + ":v1", principal.issuer, principal.subject,
		g.upstream.instanceID, g.upstream.issuer, principal.userID, g.upstream.oauth.ClientID,
		base64.RawURLEncoding.EncodeToString(revision), keyID,
	})
	return data
}

func (g *resourceAuthorization) refresh(ctx context.Context, oldRefresh, userID string) (*oauth2.Token, error) {
	ctx = oidc.ClientContext(ctx, g.upstream.client)
	token, err := g.upstream.oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: oldRefresh}).Token()
	if err != nil {
		var response *oauth2.RetrieveError
		if errors.As(err, &response) && response.Response != nil &&
			response.Response.StatusCode == 400 && response.ErrorCode == "invalid_grant" {
			return nil, errIdentityRejected
		}
		return nil, errProviderUnavailable
	}
	// An omitted refresh token is filled in by oauth2. Both omission and reuse violate rotation.
	if token.RefreshToken == oldRefresh {
		return nil, errProviderUnavailable
	}
	if _, err := g.upstream.verifyGrant(ctx, token, userID); err != nil {
		return nil, err
	}
	return token, nil
}
