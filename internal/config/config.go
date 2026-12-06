// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package config loads and validates this service's own environment once,
// in main, aggregating every problem into one error.
package config

import (
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ostendorf-cloud/govue/analytics"
	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/envconf"
	"github.com/ostendorf-cloud/govue/logging"
	"github.com/ostendorf-cloud/govue/operator"

	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
)

// Config is every setting this binary reads from the environment.
type Config struct {
	// Addr is the public HTTP listener's address.
	Addr string
	// MetricsAddr is the metrics port's address: /healthz, /readyz and
	// /metrics, reached only from inside the cluster, never through the
	// chart's own Ingress.
	MetricsAddr string
	LogLevel    slog.Level
	// Database is the PostgreSQL connection.
	Database Database
	// RegistrationOpen lets anybody create an owner account. Off by default.
	RegistrationOpen bool
	// AllowPlainHTTP drops the Secure attribute and the __Host- prefix of the
	// session cookie, for development over http. Refused unless the listener
	// is loopback, see Load.
	AllowPlainHTTP bool
	// TrustedProxies are the peers whose X-Forwarded-For is believed. Empty
	// trusts nothing: every limit then keys by the connection address.
	TrustedProxies []netip.Prefix
	// SiteURL is the public origin of the site. Its host is what the page
	// view counting reports as the hostname of every view.
	SiteURL string
	// Umami is govue's page view counting. It is off unless UMAMI_URL and
	// UMAMI_WEBSITE_ID are both set; one of the two alone is an error.
	Umami analytics.Config
	// OIDC is the optional second way to sign in. It is off unless its three
	// settings are all set; one or two of them alone is an error.
	OIDC OIDC
	// ObjectStore keeps the uploaded pictures. It is off unless
	// OBJECT_STORE_ENDPOINT is set, and then every other OBJECT_STORE_ variable
	// is required.
	ObjectStore ObjectStore
	// Operator is the person the imprint names and the controller the privacy
	// page names. The deployment supplies it through the OPERATOR_ variables,
	// and Load refuses to start without the five required ones.
	Operator operator.Operator
}

// OIDC is the identity provider of the second way in.
type OIDC struct {
	// Issuer is the provider's issuer URL.
	Issuer string
	// ClientID is the id this service is registered under.
	ClientID string
	// ClientSecret is the registered secret. It never leaves this struct in a
	// log line or in JSON.
	ClientSecret string
}

// Enabled says whether a provider is configured.
func (o OIDC) Enabled() bool { return o.Issuer != "" }

// LogValue keeps the secret out of structured logs.
func (o OIDC) LogValue() slog.Value {
	return slog.GroupValue(slog.String("issuer", o.Issuer), slog.String("client_id", o.ClientID))
}

// String prints the provider without its secret, so a "%v" in a log line or an
// error message can never leak it.
func (o OIDC) String() string {
	return fmt.Sprintf("issuer=%s client_id=%s client_secret=%s", o.Issuer, o.ClientID, redacted)
}

// GoString keeps "%#v" and "%+v" from printing the secret field either.
func (o OIDC) GoString() string { return o.String() }

// Format makes every fmt verb print String, including "%+v" and "%#v".
func (o OIDC) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprint(f, o.String())
}

// MarshalJSON keeps the secret out of JSON.
func (o OIDC) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Issuer   string `json:"issuer"`
		ClientID string `json:"client_id"`
	}{o.Issuer, o.ClientID})
}

// loadOIDC reads the provider settings. All three are set or none is, so a
// half configured provider cannot fall back to the own account unnoticed.
func loadOIDC(l *envconf.Loader) (OIDC, error) {
	o := OIDC{
		Issuer:       l.String("OIDC_ISSUER", ""),
		ClientID:     l.String("OIDC_CLIENT_ID", ""),
		ClientSecret: l.SecretOrFile("OIDC_CLIENT_SECRET"),
	}
	if o.Issuer == "" && o.ClientID == "" && o.ClientSecret == "" {
		return OIDC{}, nil
	}
	var missing []string
	if o.Issuer == "" {
		missing = append(missing, "OIDC_ISSUER")
	}
	if o.ClientID == "" {
		missing = append(missing, "OIDC_CLIENT_ID")
	}
	if o.ClientSecret == "" {
		missing = append(missing, "OIDC_CLIENT_SECRET")
	}
	if len(missing) > 0 {
		return OIDC{}, fmt.Errorf("envconf: OIDC: %s must be set together with the other OIDC settings", strings.Join(missing, ", "))
	}
	return o, nil
}

// ObjectStore is the S3 compatible store of the wish pictures. The two keys
// are secrets: every way to print or encode it leaves them out.
type ObjectStore struct {
	// Endpoint is the gateway with a scheme and no bucket. Empty turns the
	// picture upload off.
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
}

// Enabled says whether pictures can be uploaded.
func (o ObjectStore) Enabled() bool { return o.Endpoint != "" }

// Client returns the settings in the shape the client takes.
func (o ObjectStore) Client() objectstore.Config {
	return objectstore.Config{
		Endpoint:  o.Endpoint,
		Region:    o.Region,
		Bucket:    o.Bucket,
		AccessKey: o.AccessKey,
		SecretKey: o.SecretKey,
	}
}

// String prints the store without its keys, so a "%v" in a log line or an
// error message can never leak them.
func (o ObjectStore) String() string {
	return fmt.Sprintf("endpoint=%s region=%s bucket=%s access_key=%s secret_key=%s",
		o.Endpoint, o.Region, o.Bucket, redacted, redacted)
}

// GoString keeps "%#v" from printing the keys.
func (o ObjectStore) GoString() string { return o.String() }

// Format makes every fmt verb print String, including "%+v" and "%#v".
func (o ObjectStore) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprint(f, o.String())
}

// MarshalJSON keeps the keys out of JSON, also when a whole Config is logged.
func (o ObjectStore) MarshalJSON() ([]byte, error) {
	// plain has ObjectStore's fields and none of its methods.
	type plain ObjectStore
	p := plain(o)
	if p.AccessKey != "" {
		p.AccessKey = redacted
	}
	if p.SecretKey != "" {
		p.SecretKey = redacted
	}
	return json.Marshal(p)
}

// MarshalText keeps the keys out of every other text encoding.
func (o ObjectStore) MarshalText() ([]byte, error) {
	return []byte(o.String()), nil
}

// LogValue keeps the keys out of structured logs.
func (o ObjectStore) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("endpoint", o.Endpoint),
		slog.String("region", o.Region),
		slog.String("bucket", o.Bucket),
	)
}

// loadObjectStore reads the store. Nothing set is off. Anything set needs the
// whole set: a half configured store would start the service with an upload
// that fails on every request. Client settings are checked by objectstore.New,
// whose errors never repeat a key.
func loadObjectStore(l *envconf.Loader) (ObjectStore, []error) {
	o := ObjectStore{
		Endpoint:  l.String("OBJECT_STORE_ENDPOINT", ""),
		Region:    l.String("OBJECT_STORE_REGION", ""),
		Bucket:    l.String("OBJECT_STORE_BUCKET", ""),
		AccessKey: l.SecretOrFile("OBJECT_STORE_ACCESS_KEY"),
		SecretKey: l.SecretOrFile("OBJECT_STORE_SECRET_KEY"),
	}
	if o == (ObjectStore{}) {
		return o, nil
	}
	var problems []error
	for _, v := range []struct{ name, value string }{
		{"OBJECT_STORE_ENDPOINT", o.Endpoint},
		{"OBJECT_STORE_REGION", o.Region},
		{"OBJECT_STORE_BUCKET", o.Bucket},
		{"OBJECT_STORE_ACCESS_KEY", o.AccessKey},
		{"OBJECT_STORE_SECRET_KEY", o.SecretKey},
	} {
		if v.value == "" {
			problems = append(problems, fmt.Errorf("envconf: %s: required when any OBJECT_STORE_ variable is set", v.name))
		}
	}
	if len(problems) > 0 {
		return o, problems
	}
	if _, err := objectstore.New(o.Client()); err != nil {
		problems = append(problems, fmt.Errorf("envconf: OBJECT_STORE_*: %w", err))
	}
	return o, problems
}

// defaultSiteURL is the public origin when SITE_URL is not set.
const defaultSiteURL = "https://my-wishes.de"

// SiteHostname is the bare host of SiteURL, without scheme, port or path. It
// is empty when SiteURL is not a valid origin, which Load refuses.
func (c Config) SiteHostname() string {
	u, err := url.Parse(c.SiteURL)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// checkSiteURL refuses anything but an origin: an http or https URL with a
// host, no credentials, no query, no fragment and no path. The error never
// repeats the value.
func checkSiteURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("envconf: SITE_URL: must be a URL such as https://my-wishes.de")
	}
	if (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		(u.Path != "" && u.Path != "/") {
		return errors.New("envconf: SITE_URL: must be an http or https origin without credentials, path, query or fragment")
	}
	return nil
}

// loopbackListener says whether addr binds the loopback interface only. An
// empty host, 0.0.0.0 and :: bind every interface and are not loopback.
func loopbackListener(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}

// Database is the PostgreSQL connection. It is built from separate fields,
// never from one connection string, so the password stays a secret of its own
// with a _FILE twin and never travels inside a URL that gets logged.
type Database struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	// SSLMode is one of the values libpq knows.
	SSLMode string
	// SSLRootCert is the path of a PEM file with the root certificates that
	// sign the server's certificate. Required for verify-ca and verify-full,
	// optional for require (which then verifies the chain like verify-ca) and
	// refused for the modes that never verify.
	SSLRootCert string
	// MaxConns caps the pool. Several pods share one server, so the cap is
	// per pod.
	MaxConns int32
	// ConnectTimeout bounds one attempt to open a connection.
	ConnectTimeout time.Duration
}

// redacted is what stands in for the password wherever a Database is printed.
const redacted = "[redacted]"

// String prints the connection without its password, so a "%v" in a log line
// or an error message can never leak it.
func (d Database) String() string {
	return fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s sslmode=%s",
		d.Host, d.Port, d.Name, d.User, redacted, d.SSLMode)
}

// GoString keeps "%#v" and "%+v" from printing the password field either.
func (d Database) GoString() string { return d.String() }

// Format makes every fmt verb print String, including "%+v" and "%#v".
func (d Database) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprint(f, d.String())
}

// MarshalJSON keeps the password out of JSON. It matters when a whole Config
// is logged through a JSON handler: slog's LogValuer applies only when a
// Database is the attribute value itself, while a Database nested inside
// another value reaches encoding/json, which would print every field.
func (d Database) MarshalJSON() ([]byte, error) {
	// plain has Database's fields and none of its methods, so this does not
	// call MarshalJSON again.
	type plain Database
	p := plain(d)
	if p.Password != "" {
		p.Password = redacted
	}
	return json.Marshal(p)
}

// MarshalText keeps the password out of every other text encoding.
func (d Database) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

// LogValue keeps the password out of structured logs.
func (d Database) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", d.Host),
		slog.Int("port", d.Port),
		slog.String("name", d.Name),
		slog.String("user", d.User),
		slog.String("sslmode", d.SSLMode),
	)
}

// sslModes are the values PostgreSQL's sslmode parameter accepts.
var sslModes = []string{"disable", "allow", "prefer", "require", "verify-ca", "verify-full"}

// checkSSLRootCert ties DB_SSLROOTCERT to DB_SSLMODE. The modes that verify
// the certificate chain need a root to verify against, and the modes that never
// verify would ignore it silently, which reads as a protection that is not
// there. The mode require takes a root without needing one, and checks it when
// given. A mode that is not valid is reported by its own check, so it adds
// nothing here. The error names the variable and the path, never file content.
func checkSSLRootCert(mode, path string) error {
	switch mode {
	case "verify-ca", "verify-full":
		if path == "" {
			return fmt.Errorf("envconf: DB_SSLROOTCERT: required when DB_SSLMODE is %s", mode)
		}
	case "disable", "allow", "prefer":
		if path != "" {
			return fmt.Errorf("envconf: DB_SSLROOTCERT: refused when DB_SSLMODE is %s, the mode never verifies the server", mode)
		}
		return nil
	case "require":
		// The root is optional, but pgx reads a given one and checks the chain
		// with it, so a bad file is reported here and not at the first connect.
		if path == "" {
			return nil
		}
	default:
		return nil
	}
	pem, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("envconf: DB_SSLROOTCERT: cannot read %q", path)
	}
	if !x509.NewCertPool().AppendCertsFromPEM(pem) {
		return fmt.Errorf("envconf: DB_SSLROOTCERT: %q holds no PEM certificate", path)
	}
	return nil
}

// Load reads every setting through envconf, so a misconfigured deployment
// reports every mistake on the first start instead of one per restart.
//
// Every secret-shaped variable is read through envconf's SecretOrFile
// family, which gives it a _FILE twin: DB_PASSWORD or DB_PASSWORD_FILE.
func Load(getenv func(string) string) (Config, error) {
	l := envconf.New(getenv)

	cfg := Config{
		Addr:        l.String("ADDR", ":8080"),
		MetricsAddr: l.String("METRICS_ADDR", ":8081"),
	}

	var problems []error
	level, err := logging.Level(l.String("LOG_LEVEL", "info"))
	if err != nil {
		problems = append(problems, err)
	}
	cfg.LogLevel = level

	cfg.Database = Database{
		Host:           l.Required("DB_HOST"),
		Port:           l.Int("DB_PORT", 5432, 1, 65535),
		Name:           l.Required("DB_NAME"),
		User:           l.Required("DB_USER"),
		Password:       l.RequiredSecretOrFile("DB_PASSWORD"),
		SSLMode:        l.String("DB_SSLMODE", "require"),
		SSLRootCert:    l.String("DB_SSLROOTCERT", ""),
		MaxConns:       int32(l.Int("DB_MAX_CONNS", 10, 1, 100)),
		ConnectTimeout: l.Duration("DB_CONNECT_TIMEOUT", 5*time.Second, time.Second, time.Minute),
	}
	if !slices.Contains(sslModes, cfg.Database.SSLMode) {
		problems = append(problems, fmt.Errorf("envconf: DB_SSLMODE: must be one of %v, got %q", sslModes, cfg.Database.SSLMode))
	}

	if err := checkSSLRootCert(cfg.Database.SSLMode, cfg.Database.SSLRootCert); err != nil {
		problems = append(problems, err)
	}

	cfg.RegistrationOpen = l.Bool("REGISTRATION_OPEN", false)

	proxies, err := clientip.ParseCIDRs(l.String("TRUSTED_PROXIES", ""))
	if err != nil {
		problems = append(problems, fmt.Errorf("envconf: TRUSTED_PROXIES: %w", err))
	}
	cfg.TrustedProxies = proxies

	cfg.SiteURL = strings.TrimRight(l.String("SITE_URL", defaultSiteURL), "/")
	if err := checkSiteURL(cfg.SiteURL); err != nil {
		problems = append(problems, err)
	}

	// Page view counting is off unless both UMAMI_URL and UMAMI_WEBSITE_ID
	// are set. LoadConfig returns every problem of the pair at once and never
	// repeats the URL.
	umami, err := analytics.LoadConfig(getenv)
	if err != nil {
		problems = append(problems, err)
	}
	cfg.Umami = umami

	oidcCfg, err := loadOIDC(l)
	if err != nil {
		problems = append(problems, err)
	}
	cfg.OIDC = oidcCfg

	var storeProblems []error
	cfg.ObjectStore, storeProblems = loadObjectStore(l)
	problems = append(problems, storeProblems...)

	// The operator's facts are the imprint and the privacy page. They come from
	// the deployment, so no operator is ever written into this repository. The
	// error names each variable and the rule it broke and never a value.
	op, err := operator.Load(getenv)
	if err != nil {
		problems = append(problems, err)
	}
	cfg.Operator = op

	// A session cookie over plain http travels in the clear, so it is opt in
	// twice. The first variable turns it on. It is then honoured only when the
	// public listener is loopback, or when the operator states that the
	// listener is reachable from the loopback interface only by other means:
	// docker compose binds the container to every interface and publishes the
	// port on 127.0.0.1. The Helm chart passes neither variable.
	cfg.AllowPlainHTTP = l.Bool("WISHLIST_ALLOW_PLAIN_HTTP", false)
	anyListener := l.Bool("WISHLIST_ALLOW_PLAIN_HTTP_ANY_LISTENER", false)
	if cfg.AllowPlainHTTP {
		if !anyListener && !loopbackListener(cfg.Addr) {
			problems = append(problems, fmt.Errorf("envconf: WISHLIST_ALLOW_PLAIN_HTTP: refused, ADDR %q is not a loopback address; "+
				"set WISHLIST_ALLOW_PLAIN_HTTP_ANY_LISTENER=true only where the port is published on 127.0.0.1", cfg.Addr))
		}
	} else if anyListener {
		problems = append(problems, errors.New("envconf: WISHLIST_ALLOW_PLAIN_HTTP_ANY_LISTENER: has no effect without WISHLIST_ALLOW_PLAIN_HTTP"))
	}

	if err := errors.Join(append(problems, l.Err())...); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}
