package rdap

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DomainValidator checks .com availability with the Verisign RDAP registry.
// It is free and needs no API key. A 404 means the name is not registered;
// a 200 means it is already taken.
type DomainValidator struct {
	baseURL string
	client  *http.Client
	delay   time.Duration
}

func New(baseURL string) *DomainValidator {
	return &DomainValidator{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
		delay:   600 * time.Millisecond, // stay under the registry's rate limit
	}
}

// ValidateDomain returns domain -> available. Only .com names are checked;
// other TLDs are reported as unavailable so they are never suggested.
func (v DomainValidator) ValidateDomain(domains []string) (map[string]bool, error) {
	result := make(map[string]bool, len(domains))
	checked := 0
	for _, domain := range domains {
		name := strings.ToLower(strings.TrimSpace(domain))
		if !strings.HasSuffix(name, ".com") {
			result[domain] = false
			continue
		}
		if checked > 0 {
			time.Sleep(v.delay)
		}
		checked++

		available, err := v.check(name)
		if err != nil {
			return nil, err
		}
		result[domain] = available
	}
	return result, nil
}

func (v DomainValidator) check(name string) (bool, error) {
	endpoint := fmt.Sprintf("%s/domain/%s", v.baseURL, url.PathEscape(name))

	for attempt := 0; attempt < 2; attempt++ {
		resp, err := v.client.Get(endpoint)
		if err != nil {
			return false, fmt.Errorf("rdap request failed for %s: %w", name, err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		switch resp.StatusCode {
		case http.StatusOK:
			return false, nil
		case http.StatusNotFound:
			return true, nil
		case http.StatusTooManyRequests:
			time.Sleep(2 * time.Second)
		default:
			return false, fmt.Errorf("rdap lookup for %s returned %s", name, resp.Status)
		}
	}
	return false, fmt.Errorf("rdap rate limited while checking %s", name)
}
