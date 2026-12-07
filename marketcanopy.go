// Package marketcanopy is the Go client for the Market Canopy API.
package marketcanopy

import (
	"github.com/marketcanopy/sdk-go/client"
	abs "github.com/microsoft/kiota-abstractions-go/authentication"
	khttp "github.com/microsoft/kiota-http-go"
)

// DefaultBaseURL is the production API origin.
const DefaultBaseURL = "https://api.marketcanopy.com"

// NewClient creates a client that sends the API key as "Authorization: Bearer <key>".
// Pass an empty baseURL to use DefaultBaseURL.
func NewClient(apiKey string, baseURL string) (*client.MarketCanopyClient, error) {
	auth, err := abs.NewApiKeyAuthenticationProvider("Bearer "+apiKey, "Authorization", abs.HEADER_KEYLOCATION)
	if err != nil {
		return nil, err
	}
	adapter, err := khttp.NewNetHttpRequestAdapter(auth)
	if err != nil {
		return nil, err
	}
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	adapter.SetBaseUrl(baseURL)
	return client.NewMarketCanopyClient(adapter), nil
}
