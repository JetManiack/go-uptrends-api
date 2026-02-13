package uptrends

import (
	openapiclient "github.com/JetManiack/go-uptrends-api"
	"net/http"
	"net/http/httptest"
	"regexp"
)

func setupMockServer() (*openapiclient.APIClient, *httptest.Server) {
	// Methods and Paths that return a raw JSON array []
	slicePatterns := []struct {
		method  string
		pattern string
	}{
		{"GET", "^/AlertDefinition/?$"},
		{"GET", "^/AlertDefinition/[^/]+/Authorizations/?$"},
		{"GET", "^/AlertDefinition/[^/]+/EscalationLevel/?$"},
		{"GET", "^/AlertDefinition/[^/]+/EscalationLevel/[^/]+/Integration/?$"},
		{"GET", "^/AlertDefinition/[^/]+/EscalationLevel/[^/]+/Member/?$"},
		{"GET", "^/AlertDefinition/[^/]+/Member/?$"},
		{"GET", "^/CheckpointRegion/?$"},
		{"GET", "^/CheckpointRegion/[^/]+/Checkpoint/?$"},
		{"GET", "^/Dashboard/?$"},
		{"GET", "^/Integration/?$"},
		{"GET", "^/Integration/[^/]+/Authorizations/?$"},
		{"GET", "^/Monitor/?$"},
		{"GET", "^/Monitor/MonitorGroup/[^/]+/?$"},
		{"GET", "^/Monitor/[^/]+/Authorizations/?$"},
		{"GET", "^/Monitor/[^/]+/MaintenancePeriod/?$"},
		{"GET", "^/Monitor/[^/]+/MonitorGroup/?$"},
		{"GET", "^/MonitorGroup/?$"},
		{"GET", "^/MonitorGroup/[^/]+/Authorizations/?$"},
		{"GET", "^/MonitorResultExportSettings/?$"},
		{"GET", "^/MonitorResultExportSettings/ConnectionSettings/?$"},
		{"GET", "^/MonitorResultExportSettings/RuleSets/?$"},
		{"GET", "^/Operator/?$"},
		{"GET", "^/Operator/[^/]+/Authorization/?$"},
		{"GET", "^/Operator/[^/]+/DutySchedule/?$"},
		{"GET", "^/Operator/[^/]+/OperatorGroup/?$"},
		{"GET", "^/OperatorGroup/?$"},
		{"GET", "^/OperatorGroup/[^/]+/Authorization/?$"},
		{"GET", "^/OutgoingPhoneNumber/?$"},
		{"GET", "^/PrivateLocation/?$"},
		{"GET", "^/PrivateLocation/[^/]+/Authorizations/?$"},
		{"GET", "^/PrivateLocation/[^/]+/Checkpoint/?$"},
		{"GET", "^/PublicStatusPage/?$"},
		{"GET", "^/PublicStatusPage/[^/]+/Authorization/?$"},
		{"GET", "^/Rum/Website/?$"},
		{"GET", "^/Rum/Website/Metrics/?$"},
		{"GET", "^/Rum/Website/[^/]+/Metrics/?$"},
		{"GET", "^/ScheduledReport/?$"},
		{"GET", "^/Sla/?$"},
		{"GET", "^/Sla/[^/]+/ExclusionPeriod/?$"},
		{"GET", "^/Timezone/?$"},
		{"GET", "^/VaultItem/?$"},
		{"GET", "^/VaultSection/?$"},
		{"POST", "^/AlertDefinition/[^/]+/Authorizations/?$"},
		{"POST", "^/Integration/[^/]+/Authorizations/?$"},
		{"POST", "^/Monitor/[^/]+/Authorizations/?$"},
		{"POST", "^/MonitorGroup/[^/]+/Authorizations/?$"},
		{"POST", "^/PrivateLocation/[^/]+/Authorizations/?$"},
	}

	type regexWithMethod struct {
		method string
		re     *regexp.Regexp
	}

	compiledPatterns := make([]regexWithMethod, len(slicePatterns))
	for i, sp := range slicePatterns {
		compiledPatterns[i] = regexWithMethod{
			method: sp.method,
			re:     regexp.MustCompile(sp.pattern),
		}
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		isList := false
		for _, cp := range compiledPatterns {
			if r.Method == cp.method && cp.re.MatchString(r.URL.Path) {
				isList = true
				break
			}
		}

		if isList {
			_, _ = w.Write([]byte("[]"))
		} else {
			_, _ = w.Write([]byte("{}"))
		}
	}))

	configuration := openapiclient.NewConfiguration()
	configuration.Servers = openapiclient.ServerConfigurations{
		{
			URL: server.URL,
		},
	}
	apiClient := openapiclient.NewAPIClient(configuration)
	return apiClient, server
}
