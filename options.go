package googlecontactsfeed

import "net/http"

// ClientConfig is the configuration for the Client.
type ClientConfig struct {
	Domain      string
	HTTPClient  *http.Client
	AccessToken string
}

// ClientOption is a function that configures the Client.
type ClientOption func(*ClientConfig)

// WithAccessToken sets the access token for the Client.
func WithAccessToken(accessToken string) ClientOption {
	return func(c *ClientConfig) {
		c.AccessToken = accessToken
	}
}

// WithDomain sets the domain for the Client.
func WithDomain(domain string) ClientOption {
	return func(c *ClientConfig) {
		c.Domain = domain
	}
}

// WithHTTPClient sets the HTTP client for the Client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *ClientConfig) {
		c.HTTPClient = httpClient
	}
}
