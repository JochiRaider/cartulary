package auth

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/contracttest"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func TestAuthOpenAPIResponsesAndSecurityMatchRuntime_Unit(t *testing.T) {
	document := contracttest.OpenAPIDocument(t)
	paths := authOpenAPIObjectAt(t, document, "paths")

	expectedStatuses := map[string][]string{
		"beginEnterpriseAuth":             {"200", "400", "404", "413", "415", "500", "503"},
		"beginTOTPEnrollment":             {"200", "400", "401", "403", "409", "413", "415", "500", "503"},
		"changeCurrentPassword":           {"200", "400", "401", "403", "409", "413", "415", "500", "503"},
		"completeEnterpriseOIDC":          {"303", "404", "409", "500", "503"},
		"completeEnterpriseSAML":          {"303", "404", "409", "500", "503"},
		"completeTOTPEnrollment":          {"200", "400", "401", "403", "409", "413", "415", "500", "503"},
		"createDeploymentUser":            {"200", "201", "400", "401", "403", "409", "413", "415", "500", "503"},
		"createEnterpriseAuthBinding":     {"200", "201", "400", "401", "403", "404", "409", "413", "415", "500", "503"},
		"finishEnterpriseSAML":            {"303", "404", "409", "500", "503"},
		"getCredentialState":              {"200", "400", "401", "409", "500", "503"},
		"getCurrentAccountPreferences":    {"200", "400", "401", "409", "500", "503"},
		"getCurrentAccountProfile":        {"200", "400", "401", "409", "500", "503"},
		"getCurrentSession":               {"200", "400", "401", "409", "500", "503"},
		"getDeploymentUser":               {"200", "400", "401", "403", "404", "409", "500", "503"},
		"listAdministrativeAuditEvents":   {"200", "400", "401", "403", "409", "500", "503"},
		"listDeploymentUsers":             {"200", "400", "401", "403", "409", "500", "503"},
		"listEnterpriseAuthProviders":     {"200", "400", "404", "500", "503"},
		"loginLocalUser":                  {"200", "400", "401", "413", "415", "500", "503"},
		"logoutCurrentSession":            {"200", "401", "403", "409", "500", "503"},
		"patchCurrentAccountProfile":      {"200", "400", "401", "403", "409", "413", "415", "500", "503"},
		"patchDeploymentUser":             {"200", "400", "401", "403", "404", "409", "413", "415", "500", "503"},
		"putCurrentAccountPreferences":    {"200", "400", "401", "403", "409", "413", "415", "500", "503"},
		"resetDeploymentUserPassword":     {"200", "400", "401", "403", "404", "409", "413", "415", "500", "503"},
		"resetDeploymentUserTOTP":         {"200", "400", "401", "403", "404", "409", "413", "415", "500", "503"},
		"retireEnterpriseAuthBinding":     {"200", "400", "401", "403", "404", "409", "413", "415", "500", "503"},
		"revokeAllDeploymentUserSessions": {"200", "400", "401", "403", "404", "409", "413", "415", "500", "503"},
		"rotateEnterpriseAuthBinding":     {"200", "400", "401", "403", "404", "409", "413", "415", "500", "503"},
	}

	descriptors := httpapi.ContractOperationsForOwner("module.auth")
	seen := make(map[string]struct{}, len(descriptors))
	for _, descriptor := range descriptors {
		operation := authOpenAPIObjectAt(
			t,
			authOpenAPIObjectAt(t, paths, descriptor.PathTemplate),
			strings.ToLower(descriptor.Method),
		)
		if operation["operationId"] != descriptor.OperationID {
			t.Fatalf("%s operationId mismatch: %#v", descriptor.OperationID, operation["operationId"])
		}

		responses := authOpenAPIObjectAt(t, operation, "responses")
		statuses := authOpenAPISortedKeys(responses)
		if want := expectedStatuses[descriptor.OperationID]; !slices.Equal(statuses, want) {
			t.Fatalf("%s response statuses changed: got %v want %v", descriptor.OperationID, statuses, want)
		}
		if descriptor.OperationID == "createDeploymentUser" || descriptor.OperationID == "createEnterpriseAuthBinding" {
			for status, reference := range map[string]string{
				"200": "#/components/responses/AuthSafeUserSuccessResponse",
				"201": "#/components/responses/AuthSafeUserCreatedResponse",
			} {
				if response := authOpenAPIObjectAt(t, responses, status); response["$ref"] != reference {
					t.Fatalf("%s %s must return the safe user envelope: %#v", descriptor.OperationID, status, response)
				}
			}
		}
		for status, rawResponse := range responses {
			response := authOpenAPIObject(t, rawResponse)
			if ref, ok := response["$ref"].(string); ok {
				if ref == "" {
					t.Fatalf("%s %s has an empty response reference", descriptor.OperationID, status)
				}
				continue
			}
			if response["description"] == nil {
				t.Fatalf("%s %s has neither a response reference nor description", descriptor.OperationID, status)
			}
		}

		if got := authOpenAPISecurity(operation["security"]); !reflect.DeepEqual(got, descriptor.Security) {
			t.Fatalf("%s security mismatch: got %#v want %#v", descriptor.OperationID, got, descriptor.Security)
		}
		seen[descriptor.OperationID] = struct{}{}
	}
	for operationID := range expectedStatuses {
		if _, ok := seen[operationID]; !ok {
			t.Fatalf("expected auth operation %s has no runtime descriptor", operationID)
		}
	}

	assertAuthResponseSchemaChain(t, document, "AuthSessionSuccessResponse", "SessionEnvelope", "SessionResource")
	assertAuthResponseSchemaChain(t, document, "AuthCredentialStateSuccessResponse", "CredentialStateEnvelope", "CredentialStateResource")
	assertAuthResponseSchemaChain(t, document, "AuthSafeUserSuccessResponse", "SafeUserEnvelope", "SafeUserResource")
	assertAuthResponseSchemaChain(t, document, "AuthSafeUserListSuccessResponse", "SafeUserListEnvelope", "SafeUserListData")
	listMeta := authOpenAPIObjectAt(t, document, "components", "schemas", "SafeUserListEnvelope", "properties", "meta")
	if listMeta["$ref"] != "#/components/schemas/PagedEnvelopeMeta" {
		t.Fatalf("user collection must require paging metadata: %#v", listMeta)
	}
	assertAuthResponseSchemaChain(t, document, "AuthTOTPBeginSuccessResponse", "TOTPBeginEnvelope", "TOTPBeginResponse")
}

func authOpenAPISecurity(raw any) [][]string {
	alternatives, _ := raw.([]any)
	result := make([][]string, 0, len(alternatives))
	for _, alternative := range alternatives {
		requirement, _ := alternative.(map[string]any)
		schemes := make([]string, 0, len(requirement))
		for scheme := range requirement {
			schemes = append(schemes, scheme)
		}
		slices.Sort(schemes)
		result = append(result, schemes)
	}
	slices.SortFunc(result, func(left, right []string) int {
		return strings.Compare(strings.Join(left, ","), strings.Join(right, ","))
	})
	return result
}

func assertAuthResponseSchemaChain(t testing.TB, document map[string]any, responseName, envelopeName, resourceName string) {
	t.Helper()
	components := authOpenAPIObjectAt(t, document, "components")
	response := authOpenAPIObjectAt(t, authOpenAPIObjectAt(t, components, "responses"), responseName)
	schema := authOpenAPIObjectAt(
		t,
		authOpenAPIObjectAt(t, authOpenAPIObjectAt(t, response, "content"), "application/json"),
		"schema",
	)
	if want := "#/components/schemas/" + envelopeName; schema["$ref"] != want {
		t.Fatalf("%s schema reference mismatch: got %#v want %q", responseName, schema["$ref"], want)
	}
	envelope := authOpenAPIObjectAt(t, authOpenAPIObjectAt(t, components, "schemas"), envelopeName)
	data := authOpenAPIObjectAt(t, authOpenAPIObjectAt(t, envelope, "properties"), "data")
	if want := "#/components/schemas/" + resourceName; data["$ref"] != want {
		t.Fatalf("%s data reference mismatch: got %#v want %q", envelopeName, data["$ref"], want)
	}
}

func authOpenAPIObjectAt(t testing.TB, root map[string]any, path ...string) map[string]any {
	t.Helper()
	current := root
	for _, part := range path {
		current = authOpenAPIObject(t, current[part])
	}
	return current
}

func authOpenAPIObject(t testing.TB, value any) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("expected OpenAPI object, got %T", value)
	}
	return object
}

func authOpenAPISortedKeys(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
