package modelcredentials

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type Outcome string

const (
	Accepted    Outcome = "accepted"
	Rejected    Outcome = "rejected"
	Retryable   Outcome = "retryable"
	Uncheckable Outcome = "uncheckable"
)

type Result struct {
	Outcome Outcome
	Detail  string
}

const (
	anthropicVersion = "2023-06-01"
	dialTimeout      = 5 * time.Second
	requestTimeout   = 15 * time.Second
	maxDrainedBody   = 64 << 10
)

var errAddressNotAllowed = errors.New("the base URL points to a network address that is not checked")

type CheckerSpec struct {
	AllowPrivateNetwork bool
}

type Checker struct {
	httpClient *http.Client
}

func NewChecker(spec CheckerSpec) *Checker {
	dialer := &net.Dialer{Timeout: dialTimeout, Control: allowedAddressesOnly(spec.AllowPrivateNetwork)}
	return &Checker{httpClient: &http.Client{
		Timeout:       requestTimeout,
		Transport:     &http.Transport{DialContext: dialer.DialContext, TLSHandshakeTimeout: dialTimeout, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Providers check the key before the body, so an empty request generates nothing and costs nothing:
// 401 or 403 means a bad key, 400 or 422 a good one.
func (c *Checker) CheckAPIKey(ctx context.Context, format models.ModelAPIFormat, baseURL string, apiKey string) Result {
	request, err := probeRequest(ctx, format, baseURL, apiKey)
	if err != nil {
		return Result{Outcome: Uncheckable, Detail: err.Error()}
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return transportFailure(err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxDrainedBody))
		_ = response.Body.Close()
	}()

	return Result{
		Outcome: classifyStatus(response.StatusCode),
		Detail:  fmt.Sprintf("the provider answered %d %s", response.StatusCode, http.StatusText(response.StatusCode)),
	}
}

func probeRequest(ctx context.Context, format models.ModelAPIFormat, baseURL string, apiKey string) (*http.Request, error) {
	var path string
	switch format {
	case models.ModelAPIFormatOpenAIChatCompletions:
		path = "/v1/chat/completions"
	case models.ModelAPIFormatAnthropicMessages:
		path = "/v1/messages"
	default:
		return nil, fmt.Errorf("API format %q has no credential check", format)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, strings.NewReader("{}"))
	if err != nil {
		return nil, errors.New("the base URL cannot be requested")
	}
	request.Header.Set("Content-Type", "application/json")
	switch format {
	case models.ModelAPIFormatOpenAIChatCompletions:
		request.Header.Set("Authorization", "Bearer "+apiKey)
	case models.ModelAPIFormatAnthropicMessages:
		request.Header.Set("x-api-key", apiKey)
		request.Header.Set("anthropic-version", anthropicVersion)
	}
	return request, nil
}

func classifyStatus(status int) Outcome {
	switch {
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		return Rejected
	case status == http.StatusBadRequest, status == http.StatusUnprocessableEntity:
		return Accepted
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= http.StatusInternalServerError:
		return Retryable
	default:
		return Uncheckable
	}
}

func transportFailure(err error) Result {
	var urlError *url.Error
	if errors.As(err, &urlError) {
		err = urlError.Err
	}
	var dnsError *net.DNSError
	var certificateError *tls.CertificateVerificationError
	switch {
	case errors.Is(err, errAddressNotAllowed):
		return Result{Outcome: Uncheckable, Detail: errAddressNotAllowed.Error()}
	case errors.As(err, &dnsError) && dnsError.IsNotFound:
		return Result{Outcome: Uncheckable, Detail: "the base URL's host was not found"}
	case errors.As(err, &certificateError):
		return Result{Outcome: Uncheckable, Detail: "the provider's TLS certificate is not trusted"}
	default:
		return Result{Outcome: Retryable, Detail: "the provider was unreachable (" + err.Error() + ")"}
	}
}

// Link-local (the usual cloud metadata address), unspecified and multicast addresses are never contacted;
// private and loopback ones only when the operator allows private networks, matching Bifrost's base URL rules.
func allowedAddressesOnly(allowPrivateNetwork bool) func(network, address string, conn syscall.RawConn) error {
	return func(_ string, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		ip := net.ParseIP(host)
		switch {
		case ip == nil, ip.IsUnspecified(), ip.IsLinkLocalUnicast(), ip.IsLinkLocalMulticast(), ip.IsMulticast():
			return errAddressNotAllowed
		case ip.IsLoopback(), ip.IsPrivate():
			if !allowPrivateNetwork {
				return errAddressNotAllowed
			}
		}
		return nil
	}
}
