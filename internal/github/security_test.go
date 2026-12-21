package github

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/rpothin/gh-template/internal/config"
)

// helper to build a securityAnalysisEntry with the given status string.
func saEntry(status string) *securityAnalysisEntry {
	return &securityAnalysisEntry{Status: status}
}

func TestRepoInfoToSecurity_NilSecurityAndAnalysis(t *testing.T) {
	info := &RepoInfo{SecurityAndAnalysis: nil}
	s := RepoInfoToSecurity(info, true, boolPtr(false))

	if s == nil {
		t.Fatal("RepoInfoToSecurity() = nil, want non-nil")
	}
	if s.DependabotAlerts == nil || *s.DependabotAlerts != true {
		t.Errorf("DependabotAlerts = %v, want true", s.DependabotAlerts)
	}
	if s.PrivateVulnerabilityReporting == nil || *s.PrivateVulnerabilityReporting != false {
		t.Errorf("PrivateVulnerabilityReporting = %v, want false", s.PrivateVulnerabilityReporting)
	}
	// GHAS fields should be nil when SecurityAndAnalysis is nil.
	if s.DependabotSecurityUpdates != nil {
		t.Errorf("DependabotSecurityUpdates = %v, want nil", s.DependabotSecurityUpdates)
	}
	if s.SecretScanning != nil {
		t.Errorf("SecretScanning = %v, want nil", s.SecretScanning)
	}
	if s.SecretScanningPushProtection != nil {
		t.Errorf("SecretScanningPushProtection = %v, want nil", s.SecretScanningPushProtection)
	}
	if s.DependencyGraph != nil {
		t.Errorf("DependencyGraph = %v, want nil", s.DependencyGraph)
	}
}

func TestRepoInfoToSecurity_FullSecurityAndAnalysis(t *testing.T) {
	info := &RepoInfo{
		SecurityAndAnalysis: &SecurityAnalysis{
			DependabotSecurityUpdates:    saEntry("enabled"),
			SecretScanning:               saEntry("enabled"),
			SecretScanningPushProtection: saEntry("disabled"),
			DependencyGraph:              saEntry("enabled"),
		},
	}
	s := RepoInfoToSecurity(info, true, boolPtr(true))

	if s == nil {
		t.Fatal("RepoInfoToSecurity() = nil, want non-nil")
	}
	checks := []struct {
		name string
		got  *bool
		want bool
	}{
		{"DependabotAlerts", s.DependabotAlerts, true},
		{"PrivateVulnerabilityReporting", s.PrivateVulnerabilityReporting, true},
		{"DependabotSecurityUpdates", s.DependabotSecurityUpdates, true},
		{"SecretScanning", s.SecretScanning, true},
		{"SecretScanningPushProtection", s.SecretScanningPushProtection, false},
		{"DependencyGraph", s.DependencyGraph, true},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got == nil {
				t.Fatalf("%s = nil, want %v", tc.name, tc.want)
			}
			if *tc.got != tc.want {
				t.Errorf("%s = %v, want %v", tc.name, *tc.got, tc.want)
			}
		})
	}
}

func TestRepoInfoToSecurity_UnknownStatus(t *testing.T) {
	info := &RepoInfo{
		SecurityAndAnalysis: &SecurityAnalysis{
			DependabotSecurityUpdates:    saEntry("not_available"),
			SecretScanning:               saEntry("not_available"),
			SecretScanningPushProtection: saEntry(""),
			DependencyGraph:              saEntry(""),
		},
	}
	s := RepoInfoToSecurity(info, false, nil)

	for name, got := range map[string]*bool{
		"dependabot_security_updates":     s.DependabotSecurityUpdates,
		"secret_scanning":                 s.SecretScanning,
		"secret_scanning_push_protection": s.SecretScanningPushProtection,
		"dependency_graph":                s.DependencyGraph,
		"private_vulnerability_reporting": s.PrivateVulnerabilityReporting,
	} {
		if got != nil {
			t.Errorf("%s = %v, want unknown", name, *got)
		}
	}
}

func TestRepoInfoToSecurity_NilIndividualSAEntries(t *testing.T) {
	// SecurityAndAnalysis present but individual entries nil → fields remain nil.
	info := &RepoInfo{
		SecurityAndAnalysis: &SecurityAnalysis{
			// all fields left nil
		},
	}
	s := RepoInfoToSecurity(info, false, boolPtr(false))

	if s.DependabotSecurityUpdates != nil {
		t.Errorf("DependabotSecurityUpdates = %v, want nil for absent entry", s.DependabotSecurityUpdates)
	}
	if s.SecretScanning != nil {
		t.Errorf("SecretScanning = %v, want nil for absent entry", s.SecretScanning)
	}
	if s.SecretScanningPushProtection != nil {
		t.Errorf("SecretScanningPushProtection = %v, want nil for absent entry", s.SecretScanningPushProtection)
	}
	if s.DependencyGraph != nil {
		t.Errorf("DependencyGraph = %v, want nil for absent entry", s.DependencyGraph)
	}
}

func TestRepoInfoToSecurity_UnknownsOmittedFromSnapshot(t *testing.T) {
	info := &RepoInfo{SecurityAndAnalysis: &SecurityAnalysis{
		SecretScanning:  saEntry("not_available"),
		DependencyGraph: saEntry("disabled"),
	}}
	security := RepoInfoToSecurity(info, true, nil)
	output, err := config.ManifestToYAML(&config.Manifest{Security: security})
	if err != nil {
		t.Fatal(err)
	}
	yaml := string(output)
	if strings.Contains(yaml, "secret_scanning:") || strings.Contains(yaml, "private_vulnerability_reporting:") || !strings.Contains(yaml, "dependency_graph: false") {
		t.Fatalf("unexpected snapshot: %s", yaml)
	}
}

type securityRoundTripper func(*http.Request) (*http.Response, error)

func (f securityRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestGetVulnerabilityAlertsEnabled(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		want    bool
		wantErr bool
	}{
		{"enabled", 204, true, false},
		{"disabled", 404, false, false},
		{"forbidden", 403, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := api.NewRESTClient(api.ClientOptions{
				Host: "github.com", AuthToken: "test",
				Transport: securityRoundTripper(func(req *http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: tt.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{}`)), Request: req}, nil
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			got, err := GetVulnerabilityAlertsEnabled(client, "owner", "repo")
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("got %v, error %v; want %v, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestGetPrivateVulnerabilityReportingEnabled(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		want    *bool
		wantErr bool
	}{
		{"enabled", 200, `{"enabled":true}`, boolPtr(true), false},
		{"disabled", 200, `{"enabled":false}`, boolPtr(false), false},
		{"missing", 200, `{}`, nil, false},
		{"null", 200, `{"enabled":null}`, nil, false},
		{"not found", 404, `{}`, nil, false},
		{"unsupported", 422, `{}`, nil, false},
		{"forbidden", 403, `{}`, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := api.NewRESTClient(api.ClientOptions{
				Host: "github.com", AuthToken: "test",
				Transport: securityRoundTripper(func(req *http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: tt.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(tt.body)), Request: req}, nil
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			got, err := GetPrivateVulnerabilityReportingEnabled(client, "owner", "repo")
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want error %v", err, tt.wantErr)
			}
			if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRepoInfoToSecurity_RepoInfoToSettings_Roundtrip(t *testing.T) {
	info := &RepoInfo{
		HasWiki:             true,
		HasIssues:           true,
		HasProjects:         false,
		AllowSquashMerge:    true,
		DeleteBranchOnMerge: true,
		Visibility:          "public",
		Description:         "my desc",
	}
	s := RepoInfoToSettings(info)

	check := func(name string, got *bool, want bool) {
		t.Helper()
		if got == nil {
			t.Errorf("%s = nil, want %v", name, want)
			return
		}
		if *got != want {
			t.Errorf("%s = %v, want %v", name, *got, want)
		}
	}
	check("HasWiki", s.HasWiki, true)
	check("HasIssues", s.HasIssues, true)
	check("HasProjects", s.HasProjects, false)
	check("AllowSquashMerge", s.AllowSquashMerge, true)
	check("DeleteBranchOnMerge", s.DeleteBranchOnMerge, true)
	if s.Visibility != "public" {
		t.Errorf("Visibility = %q, want %q", s.Visibility, "public")
	}
	if s.Description != "my desc" {
		t.Errorf("Description = %q, want %q", s.Description, "my desc")
	}
}

func TestRepoUpdatePayload_IncludesOnlyNonNilFields(t *testing.T) {
	cfg := config.RepoSettings{
		HasWiki:    boolPtr(true),
		Visibility: "private",
	}
	p := repoUpdatePayload(cfg)

	if p["has_wiki"] != true {
		t.Errorf("has_wiki = %v, want true", p["has_wiki"])
	}
	if p["visibility"] != "private" {
		t.Errorf("visibility = %v, want private", p["visibility"])
	}
	if p["private"] != true {
		t.Errorf("private = %v, want true (mirrors visibility=private)", p["private"])
	}
	// Fields that were not set should be absent.
	for _, absent := range []string{"has_issues", "description", "allow_squash_merge"} {
		if _, ok := p[absent]; ok {
			t.Errorf("payload unexpectedly contains key %q", absent)
		}
	}
}

func TestRepoUpdatePayload_PublicSetsPrivateFalse(t *testing.T) {
	cfg := config.RepoSettings{Visibility: "public"}
	p := repoUpdatePayload(cfg)

	if p["visibility"] != "public" {
		t.Errorf("visibility = %v, want public", p["visibility"])
	}
	if p["private"] != false {
		t.Errorf("private = %v, want false for visibility=public", p["private"])
	}
}

func TestRepoUpdatePayload_Empty(t *testing.T) {
	p := repoUpdatePayload(config.RepoSettings{})
	if len(p) != 0 {
		t.Errorf("payload len = %d, want 0 for empty settings", len(p))
	}
}
