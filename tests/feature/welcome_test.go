package feature_test

import (
	"testing"

	"app/tests"
)

func TestRootOpensStudioDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Reference/dashboard/default")
}
