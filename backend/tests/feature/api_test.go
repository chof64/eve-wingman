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
