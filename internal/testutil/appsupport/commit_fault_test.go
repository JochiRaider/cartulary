package appsupport

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func TestIncidentCreateCommitFaultRequiresValidatedTestRuntimeAdmission(t *testing.T) {
	validEnv := map[string]string{
		httpapi.TestRoutesEnabledEnv: "1",
		httpapi.TestRuntimeMarkerEnv: httpapi.TestRuntimeMarkerValue,
		httpapi.TestRouteTokenEnv:    httptestx.TestRouteToken,
	}
	if capability, err := newIncidentCreateCommitFaultCapability(
		validEnv,
		appserver.TestRouteModeDisabled,
		nil,
	); err == nil || capability != nil {
		t.Fatalf("disabled runtime installed fault: capability=%v err=%v", capability, err)
	}
	if capability, err := newIncidentCreateCommitFaultCapability(
		nil,
		appserver.TestRouteModeCustomEnv,
		nil,
	); err == nil || capability != nil {
		t.Fatalf("unvalidated custom runtime installed fault: capability=%v err=%v", capability, err)
	}
	if capability, err := newIncidentCreateCommitFaultCapability(
		nil,
		appserver.TestRouteModeHarnessOwned,
		nil,
	); err == nil || capability != nil {
		t.Fatalf("runtime without Postgres installed fault: capability=%v err=%v", capability, err)
	}
	capability, err := newIncidentCreateCommitFaultCapability(
		nil,
		appserver.TestRouteModeHarnessOwned,
		&pgxpool.Pool{},
	)
	if err != nil {
		t.Fatalf("harness-owned runtime admission failed: %v", err)
	}
	if capability == nil {
		t.Fatal("harness-owned runtime did not install typed fault")
	}
}
