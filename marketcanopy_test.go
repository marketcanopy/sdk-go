package marketcanopy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/marketcanopy/sdk-go/client"
	abs "github.com/microsoft/kiota-abstractions-go/authentication"
	khttp "github.com/microsoft/kiota-http-go"
)

func TestNewClientRejectsPlainHTTP(t *testing.T) {
	c, err := NewClient("k", "http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.V1().Contacts().Get(context.Background(), nil); err == nil {
		t.Fatal("expected the API key to be refused over plain HTTP")
	}
}

func TestBearerKeyAndEnvelope(t *testing.T) {
	var auth, path string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, path = r.Header.Get("Authorization"), r.URL.Path
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"firstName":"Ada"}],"meta":{"total":1}}`))
	}))
	defer srv.Close()

	provider, err := abs.NewApiKeyAuthenticationProvider("Bearer k123", "Authorization", abs.HEADER_KEYLOCATION)
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := khttp.NewNetHttpRequestAdapterWithParseNodeFactoryAndSerializationWriterFactoryAndHttpClient(provider, nil, nil, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	adapter.SetBaseUrl(srv.URL)
	out, err := client.NewMarketCanopyClient(adapter).V1().Contacts().Get(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if path != "/v1/contacts" || auth != "Bearer k123" || *out.GetData()[0].GetFirstName() != "Ada" {
		t.Fatalf("got %q %q", path, auth)
	}
}
