package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"github.com/chof64/eve-wingman/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}

func TestUnknownRoutesReturnJSONNotFound(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/no-such-route").AssertNotFound()
	client.PostJSON("/no-such-route", map[string]any{}).AssertNotFound()
}

func TestCORSAllowsAnyOriginByDefault(t *testing.T) {
	t.Setenv("FRONTEND_ORIGIN", "")
	client := tests.New(t)

	client.WithHeader("Origin", "https://app.example.com").GetJSON("/eve/sde").
		AssertOK().
		AssertHeader("Access-Control-Allow-Origin", "*")
}

func TestCORSRestrictsOriginsWhenConfigured(t *testing.T) {
	t.Setenv("FRONTEND_ORIGIN", "https://app.example.com")
	client := tests.New(t)

	client.WithHeader("Origin", "https://app.example.com").GetJSON("/eve/sde").
		AssertOK().
		AssertHeader("Access-Control-Allow-Origin", "https://app.example.com")
	client.WithHeader("Origin", "https://other.example.com").GetJSON("/eve/sde").
		AssertOK().
		AssertHeaderMissing("Access-Control-Allow-Origin")
}
