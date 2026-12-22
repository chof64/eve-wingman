package feature_test

import (
	"testing"

	"github.com/chof64/eve-wingman/tests"
)

func TestTheAPIIndexDescribesTheAPI(t *testing.T) {
	client := tests.New(t)

	client.Get("/api").AssertOK().AssertJSON(map[string]string{"app": "eve-wingman"})
}

func TestUnknownAPIRoutesReturnJSONNotFound(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/no-such-route").AssertNotFound()
}

func TestUnknownPagesReturnJSONNotFoundForJSONClients(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/no-such-page").AssertNotFound()
}
