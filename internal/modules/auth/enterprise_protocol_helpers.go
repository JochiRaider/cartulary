package auth

import (
	"net/url"
	"strings"
)

func normalizeEnterpriseReturnTo(value string) (string, bool) {
	if strings.TrimSpace(value) == "" || strings.HasPrefix(value, "//") {
		return "", false
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || parsed.Fragment != "" {
		return "", false
	}
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	if !strings.HasPrefix(parsed.Path, "/") {
		return "", false
	}
	return parsed.RequestURI(), true
}

func enterpriseSAMLCompletionURL(providerKey string, completionToken string) string {
	query := url.Values{}
	query.Set("completion", completionToken)
	return "/api/v1/auth/saml/" + url.PathEscape(providerKey) + "/acs/complete?" + query.Encode()
}
