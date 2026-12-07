package events

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const ConfigEnv = "RADISHFORGE_GITEA_EVENTS_CONFIG_FILE"

var (
	instancePattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	branchPattern     = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,99}$`)
	repositorySegment = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)
	commitPattern     = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
)

type config struct {
	InstanceID        string `json:"instance_id"`
	Origin            string `json:"origin"`
	RepositoryID      int64  `json:"repository_id"`
	Branch            string `json:"branch"`
	WebhookSecretFile string `json:"webhook_secret_file"`
	ReadTokenFile     string `json:"read_token_file"`
	CAFile            string `json:"ca_file"`
	ReconcileInterval string `json:"reconcile_interval"`
}

type source struct {
	instance string
	origin   string
	repoID   int64
	branch   string
	interval time.Duration
}

func Open(db *pgxpool.Pool) (*Service, error) {
	path, configured := os.LookupEnv(ConfigEnv)
	if !configured {
		return nil, nil
	}
	if db == nil {
		return nil, fmt.Errorf("%s requires the RadishForge database", ConfigEnv)
	}
	data, err := readFile(path, 16<<10, false)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ConfigEnv, err)
	}
	var cfg config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&cfg) != nil || decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("Gitea event configuration must be one JSON object with known fields")
	}
	origin, err := url.Parse(cfg.Origin)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil ||
		origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" ||
		(origin.EscapedPath() != "" && origin.EscapedPath() != "/") {
		return nil, errors.New("Gitea events require a configured HTTPS site origin")
	}
	if !instancePattern.MatchString(cfg.InstanceID) || cfg.RepositoryID < 1 || !branchPattern.MatchString(cfg.Branch) ||
		strings.Contains(cfg.Branch, "..") || strings.HasSuffix(cfg.Branch, ".") || strings.HasSuffix(cfg.Branch, ".lock") {
		return nil, errors.New("Gitea events require an instance ID, a positive repository ID and a single-segment branch")
	}
	interval := time.Minute
	if cfg.ReconcileInterval != "" {
		interval, err = time.ParseDuration(cfg.ReconcileInterval)
		if err != nil || interval < 5*time.Second || interval > 24*time.Hour {
			return nil, errors.New("Gitea reconcile_interval must be between 5s and 24h")
		}
	}
	secret, err := readCredential(cfg.WebhookSecretFile, 32)
	if err != nil {
		return nil, fmt.Errorf("load Gitea webhook secret: %w", err)
	}
	token, err := readCredential(cfg.ReadTokenFile, 1)
	if err != nil {
		return nil, fmt.Errorf("load Gitea read token: %w", err)
	}
	if secret == token {
		return nil, errors.New("Gitea webhook secret and read token must be distinct")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	if cfg.CAFile != "" {
		pem, err := readFile(cfg.CAFile, 128<<10, false)
		if err != nil {
			return nil, fmt.Errorf("read Gitea CA file: %w", err)
		}
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(pem) {
			return nil, errors.New("Gitea CA file contains no usable certificate")
		}
		transport.TLSClientConfig.RootCAs = roots
	}
	host := strings.ToLower(origin.Host)
	if origin.Port() == "443" {
		host = strings.TrimSuffix(host, ":443")
	}
	target := source{cfg.InstanceID, "https://" + host, cfg.RepositoryID, cfg.Branch, interval}
	client := &http.Client{
		Transport: transport, Timeout: 4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &Service{store: store{db, target}, signingKey: []byte(secret), reader: upstream{target, client, token}}, nil
}

func readCredential(path string, minimum int) (string, error) {
	data, err := readFile(path, 8192, true)
	if err != nil {
		return "", err
	}
	value := strings.TrimSuffix(strings.TrimSuffix(string(data), "\n"), "\r")
	if len(value) < minimum || strings.IndexFunc(value, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
		return "", errors.New("expected one credential with printable ASCII characters and no spaces")
	}
	return value, nil
}

func readFile(path string, limit int64, secret bool) ([]byte, error) {
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("expected a readable regular configuration file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.New("could not open configuration file")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || (secret && info.Mode().Perm()&0077 != 0) {
		return nil, errors.New("expected a regular file with restricted permissions for credentials")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, errors.New("configuration file could not be read within size limit")
	}
	return data, nil
}

func (s *Service) Initialize(ctx context.Context) error {
	if s == nil {
		return nil
	}
	return s.store.register(ctx)
}
