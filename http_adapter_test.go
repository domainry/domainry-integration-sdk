package integrationsdk

import (
	"strings"
	"testing"

	actioncontract "github.com/domainry/domainry-foundation/action"
)

func TestIntegrationHTTPAdapterContractIsCompleteAndSourceOwned(t *testing.T) {
	contract := IntegrationHTTPAdapterContract()
	if contract.ContractVersion != IntegrationHTTPAdapterContractVersion || contract.Owner != "integration" || contract.Name == "" {
		t.Fatalf("incomplete Integration HTTP contract: %#v", contract)
	}
	seen := map[string]bool{}
	browserRoutes := 0
	for _, route := range contract.Routes {
		pattern := route.Pattern()
		if _, err := actioncontract.NormalizeDefinition(route.Action); err != nil {
			t.Fatalf("route %q has an invalid action: %v", pattern, err)
		}
		if seen[pattern] {
			t.Fatalf("duplicate route %q", pattern)
		}
		seen[pattern] = true
		if route.Action.EffectClass == "" || route.Action.IdempotencyDecision == "" || route.Action.AuditClass == "" {
			t.Fatalf("route %q has incomplete governance: %#v", pattern, route)
		}
		if strings.Contains(pattern, "/operations/integration") || strings.Contains(pattern, "/integration/outbox") {
			t.Fatalf("retired Runtime-owned Integration route returned: %q", pattern)
		}
		if route.Action.Authorization.Strategy == "signed" {
			if route.BrowserClientPackage != "" || route.BrowserClientMethod != "" {
				t.Fatalf("anonymous ingress must not claim a browser client: %#v", route)
			}
		} else {
			browserRoutes++
			if route.Action.Permission == nil || route.Action.Permission.Key != route.Action.Key {
				t.Fatalf("browser route %q has no exact permission: %#v", pattern, route)
			}
			if route.BrowserClientPackage != "@domainry/integration-client" || strings.TrimSpace(route.BrowserClientMethod) == "" {
				t.Fatalf("browser route %q has no Integration owner client: %#v", pattern, route)
			}
		}
	}
	if browserRoutes != 51 {
		t.Fatalf("expected 51 browser-owned routes, got %d", browserRoutes)
	}
}

func TestIntegrationAuthorizationActionsIncludeReceiptOnlyAccountWrite(t *testing.T) {
	actions, err := IntegrationAuthorizationActions()
	if err != nil || len(actions) != len(IntegrationHTTPAdapterContract().Routes)+1 {
		t.Fatalf("actions=%d err=%v", len(actions), err)
	}
	for _, action := range actions {
		if action.Key != ActionIntegrationConnectionAccountsWrite {
			continue
		}
		if action.HTTP != nil || len(action.NonHTTP) != 1 || action.NonHTTP[0].Kind != "sdk" || action.Permission == nil || action.Permission.Key != action.Key || action.IdempotencyDecision != "owner_receipt_reconcile" {
			t.Fatalf("invalid account write action: %#v", action)
		}
		return
	}
	t.Fatal("Integration account write action missing")
}
