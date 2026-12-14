package feature_test

import (
	"testing"

	"app/tests"
)

func TestGuestsChooseARoleBeforeEnteringTheQueue(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Login")
}
