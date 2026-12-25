// SPDX-License-Identifier: Apache-2.0

// Package config reads the settings of the server from the environment.
package config

import (
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Prefix is the prefix of every environment variable of the server.
const Prefix = "WISHLIST_"

const (
	// MaxDrainDelay is the longest drain delay the server accepts.
	MaxDrainDelay = 60 * time.Second
	// MaxDatabaseWait is the longest time to wait for the database the server accepts.
	MaxDatabaseWait = 10 * time.Minute
)

// Secret is a string that never shows itself in a log line, an error or an encoded document.
type Secret string

// String hides the value.
func (Secret) String() string { return "[redacted]" }

// GoString hides the value.
func (Secret) GoString() string { return "[redacted]" }

// LogValue hides the value in a structured log line.
func (Secret) LogValue() slog.Value { return slog.StringValue("[redacted]") }

// MarshalText hides the value in JSON and other text encodings.
func (Secret) MarshalText() ([]byte, error) { return []byte("[redacted]"), nil }

// Reveal returns the value.
func (s Secret) Reveal() string { return string(s) }

// Config holds every setting of the server. It is read once at start.
type Config struct {
	// ListenAddr is the address of the API.
	ListenAddr string
	// MetricsAddr is the address of health, readiness and metrics.
	MetricsAddr string
	// DatabaseURL is the connection string of PostgreSQL.
	DatabaseURL Secret
	// DatabaseWait is how long a command waits for the database at start.
	DatabaseWait time.Duration
	// AllowedOrigins are the origins of the app, for example https://app.my-wishes.de.
	AllowedOrigins []string
	// AllowedHosts are the host names the API answers to, with an optional port.
	AllowedHosts []string
	// LogLevel is the minimum level of the log.
	LogLevel slog.Level
	// ShutdownDrainDelay is how long the server waits between failing readiness and closing the listener.
	ShutdownDrainDelay time.Duration
	// InsecureCookies drops the Secure attribute and the __Host- prefix of the cookies, for plain http on localhost.
	InsecureCookies bool
	// SessionTTL is how long a session lives.
	SessionTTL time.Duration
	// ClientIPHeader names the header of a trusted proxy that holds the address of the client.
	ClientIPHeader string
	// AuthAttempts is how many signups and logins one client may try in AuthWindow.
	AuthAttempts int
	// AuthWindow is the window of AuthAttempts.
	AuthWindow time.Duration
	// GuestWrites is how many writes (comments, reservations, pledges and their removal) one client
	// address may make on one shared list in GuestWindow.
	GuestWrites int
	// GuestWindow is the window of GuestWrites.
	GuestWindow time.Duration
	// ObjectStore is the S3 compatible store of the wish pictures. It is off when its endpoint is empty.
	ObjectStore ObjectStore
	// TOTPKey is the 32 byte key that encrypts the TOTP secrets in the database. The server needs it
	// to serve, see ValidateServe.
	TOTPKey Secret
	// OIDC is the OpenID Connect provider. It is off when the issuer is empty.
	OIDC OIDC
	// SignupEnabled lets anyone create an account with an email address and a password.
	SignupEnabled bool
}

// TOTPKeyBytes is the length of the key of the TOTP secrets.
const TOTPKeyBytes = 32

// ObjectStore holds the settings of the object store. Only the endpoint is optional: once it is set,
// the bucket and both keys are required.
type ObjectStore struct {
	// Endpoint is the address of the store without a bucket, for example http://seaweedfs:8333. Empty
	// turns pictures off.
	Endpoint string
	// Region is part of the signature of every request.
	Region string
	// Bucket holds the objects. It must exist.
	Bucket    string
	AccessKey Secret
	SecretKey Secret
}

// Enabled reports whether pictures are on.
func (o ObjectStore) Enabled() bool { return o.Endpoint != "" }

// OIDC holds the settings of the one OpenID Connect provider an operator can set.
type OIDC struct {
	// Issuer is the URL of the provider, from which the discovery document is read.
	Issuer string
	// ClientID is the ID the provider gave to this server.
	ClientID string
	// ClientSecret is the secret the provider gave to this server.
	ClientSecret Secret
	// Name is the name on the sign-in button. It is the host of the issuer when not set.
	Name string
	// RedirectURL is the callback the provider returns the browser to.
	RedirectURL string
	// RequiredValue is the group, or other value, that an account must have at the provider. Empty
	// means no limit.
	RequiredValue string
	// RequiredClaim names the claim of the ID token that holds RequiredValue. It is empty without one.
	RequiredClaim string
}

// Enabled reports whether a provider is set.
func (o OIDC) Enabled() bool { return o.Issuer != "" }

// Lookup reads one environment variable. os.LookupEnv is the production value.
type Lookup func(name string) (string, bool)

// Load reads and validates the settings. It reports every problem at once.
func Load(lookup Lookup) (Config, error) {
	r := reader{lookup: lookup}

	cfg := Config{
		ListenAddr:     r.value("LISTEN_ADDR", ":8080"),
		MetricsAddr:    r.value("METRICS_ADDR", ":9090"),
		DatabaseURL:    Secret(r.secret("DATABASE_URL")),
		ClientIPHeader: r.value("CLIENT_IP_HEADER", ""),
	}
	r.checkAddr("LISTEN_ADDR", cfg.ListenAddr)
	r.checkAddr("METRICS_ADDR", cfg.MetricsAddr)
	if cfg.ListenAddr == cfg.MetricsAddr {
		r.fail("METRICS_ADDR", errors.New("must differ from LISTEN_ADDR"))
	}

	if dsn := cfg.DatabaseURL.Reveal(); dsn == "" {
		r.fail("DATABASE_URL", errors.New("is required"))
	} else if _, err := pgx.ParseConfig(dsn); err != nil {
		// The error of the parser is dropped: it can quote the string.
		r.fail("DATABASE_URL", errors.New("is not a valid PostgreSQL connection string"))
	}

	origins, err := parseOrigins(splitList(r.value("ALLOWED_ORIGINS", "")))
	if err != nil {
		r.fail("ALLOWED_ORIGINS", err)
	}
	cfg.AllowedOrigins = origins

	hosts, err := parseHosts(splitList(r.value("ALLOWED_HOSTS", "")))
	if err != nil {
		r.fail("ALLOWED_HOSTS", err)
	}
	cfg.AllowedHosts = hosts

	cfg.InsecureCookies = r.boolean("INSECURE_COOKIES")
	if cfg.InsecureCookies {
		for _, origin := range cfg.AllowedOrigins {
			if !isLocal(origin) {
				r.fail("INSECURE_COOKIES", fmt.Errorf("is only allowed for localhost origins, not %s", origin))
			}
		}
	}

	cfg.SessionTTL = r.duration("SESSION_TTL", "720h", time.Hour, 365*24*time.Hour)
	cfg.AuthWindow = r.duration("AUTH_WINDOW", "15m", time.Second, 24*time.Hour)
	cfg.AuthAttempts = r.integer("AUTH_ATTEMPTS", 10, 1, 1000)
	cfg.GuestWindow = r.duration("GUEST_WINDOW", "10m", time.Second, 24*time.Hour)
	cfg.GuestWrites = r.integer("GUEST_WRITES", 30, 1, 1000)
	cfg.TOTPKey = Secret(r.totpKey())
	cfg.ShutdownDrainDelay = r.duration("SHUTDOWN_DRAIN_DELAY", "0s", 0, MaxDrainDelay)
	cfg.DatabaseWait = r.duration("DATABASE_WAIT", "60s", 0, MaxDatabaseWait)

	cfg.ObjectStore = r.objectStore()
	cfg.OIDC = r.oidc()
	cfg.SignupEnabled = r.boolean("SIGNUP_ENABLED")

	if err := cfg.LogLevel.UnmarshalText([]byte(r.value("LOG_LEVEL", "info"))); err != nil {
		r.fail("LOG_LEVEL", errors.New("must be debug, info, warn or error"))
	}

	if err := errors.Join(r.errs...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration: %w", err)
	}
	return cfg, nil
}

// oidc reads the provider. The issuer, the client ID, the secret and the redirect URL are all set or all empty.
// The required claim and value need a provider, and a claim needs a value.
func (r *reader) oidc() OIDC {
	o := OIDC{
		Issuer:       r.value("OIDC_ISSUER", ""),
		ClientID:     r.value("OIDC_CLIENT_ID", ""),
		ClientSecret: Secret(r.secret("OIDC_CLIENT_SECRET")),
		Name:         r.value("OIDC_NAME", ""),
		RedirectURL:  r.value("OIDC_REDIRECT_URL", ""),
	}
	claim, value := r.value("OIDC_REQUIRED_CLAIM", ""), r.value("OIDC_REQUIRED_VALUE", "")
	set := 0
	for _, v := range []string{o.Issuer, o.ClientID, o.ClientSecret.Reveal(), o.RedirectURL} {
		if v != "" {
			set++
		}
	}
	// A limit that is set in part, or without a provider, would be believed in and not be there.
	if set == 0 {
		if claim != "" {
			r.fail("OIDC_REQUIRED_CLAIM", errors.New("is set without a provider: set OIDC_ISSUER, OIDC_CLIENT_ID, OIDC_CLIENT_SECRET and OIDC_REDIRECT_URL"))
		}
		if value != "" {
			r.fail("OIDC_REQUIRED_VALUE", errors.New("is set without a provider: set OIDC_ISSUER, OIDC_CLIENT_ID, OIDC_CLIENT_SECRET and OIDC_REDIRECT_URL"))
		}
	}
	if claim != "" && value == "" {
		r.fail("OIDC_REQUIRED_CLAIM", errors.New("is set without OIDC_REQUIRED_VALUE, so it limits nothing"))
	}
	switch {
	case set == 0 && o.Name == "":
		return OIDC{}
	case set == 0:
		r.fail("OIDC_NAME", errors.New("is set without a provider: set OIDC_ISSUER, OIDC_CLIENT_ID, OIDC_CLIENT_SECRET and OIDC_REDIRECT_URL"))
		return OIDC{}
	case set < 4:
		r.fail("OIDC_ISSUER", errors.New("OIDC_ISSUER, OIDC_CLIENT_ID, OIDC_CLIENT_SECRET and OIDC_REDIRECT_URL must be set together"))
		return OIDC{}
	}
	issuer, err := parseHTTPSURL(o.Issuer)
	if err != nil {
		r.fail("OIDC_ISSUER", err)
	}
	if _, err := parseHTTPSURL(o.RedirectURL); err != nil {
		r.fail("OIDC_REDIRECT_URL", err)
	}
	if o.Name == "" && issuer != nil {
		o.Name = issuer.Hostname()
	}
	if value != "" {
		o.RequiredValue, o.RequiredClaim = value, cmp.Or(claim, "groups")
	}
	return o
}

// parseHTTPSURL accepts an absolute https URL, or an http URL for localhost.
func parseHTTPSURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	switch {
	case err != nil || u.Host == "" || u.User != nil || u.Fragment != "":
		return nil, errors.New("must be an absolute URL without credentials and fragment")
	case u.Scheme == "https":
		return u, nil
	case u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"):
		return u, nil
	}
	return nil, errors.New("must use https, or http for localhost")
}

// LoadMetricsAddr reads the one setting the health check needs: the address of the metrics port.
func LoadMetricsAddr(lookup Lookup) (string, error) {
	r := reader{lookup: lookup}
	addr := r.value("METRICS_ADDR", ":9090")
	r.checkAddr("METRICS_ADDR", addr)
	if err := errors.Join(r.errs...); err != nil {
		return "", fmt.Errorf("invalid configuration: %w", err)
	}
	return addr, nil
}

// ValidateServe checks the settings only the API needs.
func (c Config) ValidateServe() error {
	var errs []error
	if len(c.AllowedOrigins) == 0 {
		errs = append(errs, fmt.Errorf("%sALLOWED_ORIGINS: at least one origin is required", Prefix))
	}
	if len(c.AllowedHosts) == 0 {
		errs = append(errs, fmt.Errorf("%sALLOWED_HOSTS: at least one host is required", Prefix))
	}
	if c.TOTPKey == "" {
		errs = append(errs, fmt.Errorf("%sTOTP_KEY: is required", Prefix))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	return nil
}

// TOTPKeyValue returns the decoded key of the TOTP secrets. Load has checked it, so it is nil only
// when the key is not set.
func (c Config) TOTPKeyValue() []byte {
	key, err := base64.StdEncoding.DecodeString(c.TOTPKey.Reveal())
	if err != nil || len(key) != TOTPKeyBytes {
		return nil
	}
	return key
}

type reader struct {
	lookup Lookup
	errs   []error
}

func (r *reader) fail(name string, err error) {
	r.errs = append(r.errs, fmt.Errorf("%s%s: %w", Prefix, name, err))
}

func (r *reader) checkAddr(name, addr string) {
	if _, port, err := net.SplitHostPort(addr); err != nil || port == "" {
		r.fail(name, errors.New("must be host:port or :port"))
	}
}

// value returns the trimmed variable, or the fallback when it is empty.
func (r *reader) value(name, fallback string) string {
	if v, ok := r.lookup(Prefix + name); ok {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return fallback
}

func (r *reader) boolean(name string) bool {
	v := r.value(name, "false")
	b, err := strconv.ParseBool(v)
	if err != nil {
		r.fail(name, errors.New("must be true or false"))
	}
	return b
}

func (r *reader) duration(name, fallback string, minimum, maximum time.Duration) time.Duration {
	d, err := time.ParseDuration(r.value(name, fallback))
	if err != nil || d < minimum || d > maximum {
		r.fail(name, fmt.Errorf("must be a duration like %s between %s and %s", fallback, minimum, maximum))
	}
	return d
}

func (r *reader) integer(name string, fallback, minimum, maximum int) int {
	n, err := strconv.Atoi(r.value(name, strconv.Itoa(fallback)))
	if err != nil || n < minimum || n > maximum {
		r.fail(name, fmt.Errorf("must be a number between %d and %d", minimum, maximum))
	}
	return n
}

// totpKey reads the key of the TOTP secrets and checks it. The value is never part of an error.
func (r *reader) totpKey() string {
	v := r.secret("TOTP_KEY")
	if v == "" {
		return ""
	}
	key, err := base64.StdEncoding.DecodeString(v)
	if err != nil || len(key) != TOTPKeyBytes {
		r.fail("TOTP_KEY", errors.New("must be the standard base64 encoding of exactly 32 bytes, for example from openssl rand -base64 32"))
		return ""
	}
	return v
}

// objectStore reads the settings of the object store. Without an endpoint the other settings are not
// read, and pictures are off.
func (r *reader) objectStore() ObjectStore {
	o := ObjectStore{Endpoint: r.value("OBJECT_STORE_ENDPOINT", "")}
	if o.Endpoint == "" {
		return o
	}
	if u, err := url.Parse(o.Endpoint); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		r.fail("OBJECT_STORE_ENDPOINT", errors.New("must be a URL like http://seaweedfs:8333, without credentials, query or fragment"))
	}
	o.Region = r.value("OBJECT_STORE_REGION", "us-east-1")
	o.Bucket = r.value("OBJECT_STORE_BUCKET", "")
	o.AccessKey = Secret(r.secret("OBJECT_STORE_ACCESS_KEY"))
	o.SecretKey = Secret(r.secret("OBJECT_STORE_SECRET_KEY"))
	if o.Bucket == "" {
		r.fail("OBJECT_STORE_BUCKET", errors.New("is required when OBJECT_STORE_ENDPOINT is set"))
	}
	if o.AccessKey == "" {
		r.fail("OBJECT_STORE_ACCESS_KEY", errors.New("is required when OBJECT_STORE_ENDPOINT is set"))
	}
	if o.SecretKey == "" {
		r.fail("OBJECT_STORE_SECRET_KEY", errors.New("is required when OBJECT_STORE_ENDPOINT is set"))
	}
	return o
}

// secret reads NAME or, when it is not set, the file named in NAME_FILE. Setting both is an error.
func (r *reader) secret(name string) string {
	direct := r.value(name, "")
	path := r.value(name+"_FILE", "")
	switch {
	case direct != "" && path != "":
		r.fail(name, fmt.Errorf("set either %s%s or %s%s_FILE, not both", Prefix, name, Prefix, name))
		return ""
	case path != "":
		data, err := os.ReadFile(path) //nolint:gosec // The path is operator configuration.
		if err != nil {
			r.fail(name+"_FILE", errors.New("cannot read the file"))
			return ""
		}
		return strings.TrimSpace(string(data))
	case direct != "":
		return direct
	}
	return ""
}

func splitList(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func isLocal(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")
}

func parseOrigins(list []string) ([]string, error) {
	out := make([]string, 0, len(list))
	for _, item := range list {
		u, err := url.Parse(item)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
			(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			return nil, fmt.Errorf("%q is not an origin like https://app.my-wishes.de", item)
		}
		if strings.HasSuffix(u.Hostname(), ".") {
			return nil, fmt.Errorf("%q has a trailing dot: browsers send the origin without it", item)
		}
		if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
			return nil, fmt.Errorf("%q names the default port: browsers send the origin without it", item)
		}
		out = append(out, strings.ToLower(u.Scheme+"://"+u.Host))
	}
	return out, nil
}

func parseHosts(list []string) ([]string, error) {
	out := make([]string, 0, len(list))
	for _, item := range list {
		item = strings.ToLower(item)
		if !validHost(item) {
			return nil, fmt.Errorf("%q is not a host name or IP address with an optional port, without a trailing dot", item)
		}
		out = append(out, item)
	}
	return out, nil
}

var dnsLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// validHost accepts name, name:port, ipv4, ipv4:port, [ipv6] and [ipv6]:port.
func validHost(s string) bool {
	host, port := s, ""
	switch {
	case strings.HasPrefix(s, "["):
		end := strings.Index(s, "]")
		if end < 0 {
			return false
		}
		addr := s[1:end]
		if ip := net.ParseIP(addr); ip == nil || !strings.Contains(addr, ":") {
			return false
		}
		rest := s[end+1:]
		if rest != "" {
			if !strings.HasPrefix(rest, ":") {
				return false
			}
			return validPort(rest[1:])
		}
		return true
	case strings.Contains(s, ":"):
		var err error
		if host, port, err = net.SplitHostPort(s); err != nil || !validPort(port) {
			return false
		}
	}
	if net.ParseIP(host) != nil {
		return true
	}
	if host == "" || len(host) > 253 {
		return false
	}
	for label := range strings.SplitSeq(host, ".") {
		if !dnsLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func validPort(p string) bool {
	n, err := strconv.Atoi(p)
	return err == nil && n >= 1 && n <= 65535 && p == strconv.Itoa(n)
}
