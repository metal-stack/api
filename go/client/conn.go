package client

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectgzip"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenRenewChecksDuringLifetime = 4
	tokenFileRereadDuration        = 5 * time.Minute
	TokenEnvName                   = "METAL_APIV2_TOKEN"
	TokenFileEnvName               = "METAL_APIV2_TOKEN_FILE"
	BaseURLEnvName                 = "METAL_APIV2_URL"
)

type (
	// DialConfig is the configuration to create a api-server connection
	DialConfig struct {
		// BaseUrl points to the apiv2 url where the apiserver is reachable
		BaseURL string
		// Token to be used to talk to the apiserver, the string representation of the token.
		// If Token is specified, TokenFile cannot be specified.
		// It is possible to renew this token automatically, see TokenRenewal.
		Token string
		// Tokenfile path to a file containing the string representation of the token.
		// If Tokenfile is specified, Token cannot be specified.
		// Token renewal must be done from outside
		TokenFile string
		// Duration between token file re-reads, optional, defaults to 5min if not specified.
		TokenFileRereadDuration time.Duration

		// Optional client Interceptors
		Interceptors []connect.ClientInterceptor

		UserAgent string
		// TokenRenewal defines if and how the token should be renewed
		TokenRenewal *TokenRenewal

		// Transport optional, can be used to configure how the http transport works.
		Transport http.RoundTripper

		Log *slog.Logger

		expiresAt         time.Time
		issuedAt          time.Time
		tokenFileLastRead time.Time
	}

	TokenRenewal struct {
		// PersistTokenFn is called to persist the newly fetched token
		// token will not be persisted if not specified
		PersistTokenFn PersistTokenFn
	}

	PersistTokenFn func(token string) error
	client         struct {
		config *DialConfig

		interceptors []connect.ClientInterceptor

		httpClient *connect.Client
	}
)

func New(config *DialConfig) (Client, error) {
	err := config.parse()
	if err != nil {
		return nil, err
	}

	c := &client{
		config:       config,
		interceptors: []connect.ClientInterceptor{},
	}

	if config.Token != "" {
		authInterceptor := &authInterceptor{config: config}
		c.interceptors = append(c.interceptors, authInterceptor.intercept)

		if config.TokenRenewal != nil {
			tokenRenewingInterceptor := &tokenRenewingInterceptor{config: config, client: c}
			c.interceptors = append(c.interceptors, tokenRenewingInterceptor.intercept)
		}
	}

	if config.TokenFile != "" {
		authInterceptor := &authInterceptor{config: config}
		c.interceptors = append(c.interceptors, authInterceptor.intercept)

		tokenRenewingInterceptor := &tokenRenewingInterceptor{config: config, client: c}
		c.interceptors = append(c.interceptors, tokenRenewingInterceptor.intercept)
	}

	if config.Log != nil {
		loggingInterceptor := &loggingInterceptor{config: config}
		c.interceptors = append(c.interceptors, loggingInterceptor.intercept)
	}
	c.interceptors = append(c.interceptors, config.Interceptors...)

	gzipCompressor := connectgzip.New()
	options := []connecthttp.Option{
		connecthttp.WithCompressors(gzipCompressor),
		connecthttp.WithSendCompression(gzipCompressor.Name()),
	}
	c.httpClient = connect.NewClient(
		connecthttp.NewTransport(c.config.HttpClient(), c.config.BaseURL, options...),
		c.interceptors...,
	)

	return c, nil
}

func (d *DialConfig) HttpClient() *http.Client {
	transport := http.DefaultTransport
	if d.Transport != nil {
		transport = d.Transport
	}

	return &http.Client{
		Transport: transport,
	}
}

func (dc *DialConfig) parse() error {
	if dc.BaseURL == "" {
		dc.BaseURL = os.Getenv(BaseURLEnvName)
		if dc.BaseURL == "" {
			return fmt.Errorf("neither BaseURL nor %s were given", BaseURLEnvName)
		}
		if _, err := url.Parse(dc.BaseURL); err != nil {
			return err
		}
	}

	if dc.Token == "" {
		dc.Token = os.Getenv(TokenEnvName)
	}

	if dc.TokenFile == "" {
		dc.TokenFile = os.Getenv(TokenFileEnvName)
	}

	if dc.Token != "" && dc.TokenFile != "" {
		return fmt.Errorf("either token or tokenfile must be specified, not both")
	}

	if dc.Token == "" && dc.TokenFile != "" {
		if dc.TokenFileRereadDuration == 0 {
			dc.TokenFileRereadDuration = tokenFileRereadDuration
		}
		if dc.TokenFileRereadDuration < time.Minute {
			return fmt.Errorf("token file re-read duration must be greater than 1min")
		}
		content, err := os.ReadFile(dc.TokenFile)
		if err != nil {
			return err
		}
		dc.Token = string(content)
		dc.tokenFileLastRead = time.Now()
	}

	if dc.Token == "" && dc.TokenFile == "" {
		return nil
	}

	return dc.parseTokenClaims(dc.Token)
}

// parseTokenClaims extracts expiresAt and issuedAt from the current Token.
// It is called both when initially parsing the config and when a tokenfile
// token is re-read, in which case only the claims need to be refreshed.
func (dc *DialConfig) parseTokenClaims(token string) error {
	parsed, err := jwt.Parse(token, nil)
	if err != nil && !errors.Is(err, jwt.ErrTokenUnverifiable) {
		return fmt.Errorf("unable to parse token:%w", err)
	}
	expiresAt, err := parsed.Claims.GetExpirationTime()
	if err != nil {
		return fmt.Errorf("unable to extract expiresAt from token:%w", err)
	}
	if expiresAt != nil {
		dc.expiresAt = expiresAt.Time
	}

	issuedAt, err := parsed.Claims.GetIssuedAt()
	if err != nil {
		return fmt.Errorf("unable to extract issuedAt from token:%w", err)
	}
	if issuedAt != nil {
		dc.issuedAt = issuedAt.Time
	}
	if dc.issuedAt.IsZero() {
		dc.issuedAt = time.Now()
	}

	return nil
}
