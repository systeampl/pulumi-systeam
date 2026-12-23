package provider

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type pinnedSpecMeta struct {
	BackendSourceSHA string            `json:"backend_source_sha"`
	CuratedSHA256    string            `json:"curated_sha256"`
	ContractSHA256   string            `json:"contract_sha256"`
	ProviderVersion  string            `json:"provider_version"`
	UpstreamDeps     map[string]string `json:"upstream_deps"`
}

type pinnedContract struct {
	SchemaVersion    int                         `json:"schema_version"`
	BackendSourceSHA string                      `json:"backend_source_sha"`
	CuratedSHA256    string                      `json:"curated_sha256"`
	Resources        map[string]contractResource `json:"resources"`
}

type contractResource struct {
	OpenAPISchemas []string `json:"openapi_schemas"`
	WriteFields    []string `json:"write_fields"`
}

type pulumiSchema struct {
	PluginDownloadURL string `json:"pluginDownloadURL"`
	Config            struct {
		Variables map[string]pulumiProp `json:"variables"`
	} `json:"config"`
	Resources map[string]struct {
		Description     string                `json:"description"`
		InputProperties map[string]pulumiProp `json:"inputProperties"`
		Properties      map[string]pulumiProp `json:"properties"`
	} `json:"resources"`
	Functions map[string]any `json:"functions"`
}

type pulumiProp struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Secret      bool   `json:"secret"`
	Default     any    `json:"default"`
}

func snakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	if len(parts) == 0 {
		return s
	}
	var b strings.Builder
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}

func loadSchema(t *testing.T) (string, pulumiSchema) {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "provider", "cmd", "pulumi-resource-systeam", "schema.json"))
	if err != nil {
		t.Fatalf("read schema.json: %v", err)
	}
	var sc pulumiSchema
	if err := json.Unmarshal(raw, &sc); err != nil {
		t.Fatalf("parse schema.json: %v", err)
	}
	return root, sc
}

func TestPulumiSchemaSurfaceSecretsAndDefaults(t *testing.T) {
	_, sc := loadSchema(t)

	if len(sc.Resources) != 15 {
		t.Fatalf("expected 15 Pulumi resources, got %d", len(sc.Resources))
	}
	if len(sc.Functions) != 7 {
		t.Fatalf("expected 7 Pulumi functions (data sources), got %d", len(sc.Functions))
	}
	wantDownloadURL := "github://api.github.com/systeampl/pulumi-systeam"
	if sc.PluginDownloadURL != wantDownloadURL {
		t.Fatalf("schema pluginDownloadURL = %q, want %q", sc.PluginDownloadURL, wantDownloadURL)
	}

	if !sc.Config.Variables["apiToken"].Secret {
		t.Errorf("provider config apiToken must be marked secret")
	}

	chk, ok := sc.Resources["systeam:index/check:Check"]
	if !ok {
		t.Fatalf("Check resource missing from schema.json")
	}
	for _, secretField := range []string{
		"authPassword",
		"authBearerToken",
		"dbPassword",
		"ftpPassword",
		"apiScenarioSecrets",
	} {
		p, exists := chk.InputProperties[secretField]
		if !exists {
			t.Errorf("Check missing secret input %q", secretField)
			continue
		}
		if !p.Secret {
			t.Errorf("Check.%s must be marked secret: true in schema.json", secretField)
		}
	}

	for _, noDefaultField := range []string{"geoMonitoringEnabled", "pagespeedInterval"} {
		p, exists := chk.InputProperties[noDefaultField]
		if !exists {
			t.Errorf("Check missing input %q", noDefaultField)
			continue
		}
		if p.Default != nil {
			t.Errorf("Check.%s must have no client-side default (got %v)", noDefaultField, p.Default)
		}
	}

	ik := sc.Resources["systeam:index/integrationKey:IntegrationKey"]
	if !ik.Properties["token"].Secret {
		t.Errorf("IntegrationKey.token output must be marked secret")
	}
	if _, ok := ik.InputProperties["alertTimeoutSeconds"]; !ok {
		t.Errorf("IntegrationKey missing alertTimeoutSeconds input")
	}

	art := sc.Resources["systeam:index/agentRegistrationToken:AgentRegistrationToken"]
	if !art.Properties["token"].Secret {
		t.Errorf("AgentRegistrationToken.token output must be marked secret")
	}

	nc, ok := sc.Resources["systeam:index/notificationChannel:NotificationChannel"]
	if !ok {
		t.Fatalf("NotificationChannel resource missing from schema.json")
	}
	if !nc.InputProperties["config"].Secret {
		t.Errorf("NotificationChannel.config input must be marked secret: true in schema.json")
	}
	if !nc.Properties["config"].Secret {
		t.Errorf("NotificationChannel.config output must be marked secret: true in schema.json")
	}
}

func TestPulumiSchemaParityAgainstPinnedContract(t *testing.T) {
	root, sc := loadSchema(t)

	specRaw, err := os.ReadFile(filepath.Join(root, ".syschecks-spec.json"))
	if err != nil {
		t.Fatalf("read .syschecks-spec.json: %v", err)
	}
	var specMeta pinnedSpecMeta
	if err := json.Unmarshal(specRaw, &specMeta); err != nil {
		t.Fatalf("parse .syschecks-spec.json: %v", err)
	}

	contractRaw, err := os.ReadFile(filepath.Join(root, ".syschecks-contract.json"))
	if err != nil {
		t.Fatalf("read .syschecks-contract.json: %v", err)
	}
	sum := sha256.Sum256(contractRaw)
	if got := hex.EncodeToString(sum[:]); got != specMeta.ContractSHA256 {
		t.Fatalf(".syschecks-contract.json sha256 = %s, want %s", got, specMeta.ContractSHA256)
	}

	var contract pinnedContract
	if err := json.Unmarshal(contractRaw, &contract); err != nil {
		t.Fatalf("parse .syschecks-contract.json: %v", err)
	}
	if contract.BackendSourceSHA != specMeta.BackendSourceSHA || contract.CuratedSHA256 != specMeta.CuratedSHA256 {
		t.Fatalf("provenance mismatch between .syschecks-contract.json and .syschecks-spec.json")
	}

	tfToPulumi := map[string]string{
		"systeam_project":                  "systeam:index/project:Project",
		"systeam_check":                    "systeam:index/check:Check",
		"systeam_check_slo":                "systeam:index/checkSlo:CheckSlo",
		"systeam_notification_channel":     "systeam:index/notificationChannel:NotificationChannel",
		"systeam_maintenance_window":       "systeam:index/maintenanceWindow:MaintenanceWindow",
		"systeam_escalation_policy":        "systeam:index/escalationPolicy:EscalationPolicy",
		"systeam_oncall_schedule":          "systeam:index/oncallSchedule:OncallSchedule",
		"systeam_status_page":              "systeam:index/statusPage:StatusPage",
		"systeam_integration_key":          "systeam:index/integrationKey:IntegrationKey",
		"systeam_agent_registration_token": "systeam:index/agentRegistrationToken:AgentRegistrationToken",
		"systeam_team":                     "systeam:index/team:Team",
		"systeam_service":                  "systeam:index/service:Service",
		"systeam_lifecycle_watch":          "systeam:index/lifecycleWatch:LifecycleWatch",
		"systeam_contact_method":           "systeam:index/contactMethod:ContactMethod",
		"systeam_playbook":                 "systeam:index/playbook:Playbook",
	}

	// Fields exposed as Computed-only outputs in upstream terraform-provider-systeam v0.5.0
	// (still verified present under res.Properties).
	computedOnlyUpstream := map[string]map[string]string{
		"systeam_service": {
			"is_active": "Computed-only output attribute in terraform-provider-systeam v0.5.0",
		},
	}

	for tfType, specRes := range contract.Resources {
		tok, ok := tfToPulumi[tfType]
		if !ok {
			t.Errorf("contract resource %s has no Pulumi token mapping", tfType)
			continue
		}
		res, ok := sc.Resources[tok]
		if !ok {
			t.Errorf("Pulumi schema missing resource %s", tok)
			continue
		}
		for _, apiField := range specRes.WriteFields {
			camel := snakeToCamel(apiField)
			if _, exists := res.InputProperties[camel]; exists {
				continue
			}
			if reason := computedOnlyUpstream[tfType][apiField]; reason != "" {
				if _, outExists := res.Properties[camel]; outExists {
					continue
				}
			}
			// Pluralized TF singular blocks map back to plural camelCase in Pulumi.
			t.Errorf("PULUMI SCHEMA PARITY GAP: %s (%s) missing input %q (from %q)", tok, tfType, camel, apiField)
		}
	}
}

func TestExamplesUseApplyIntForResourceIDs(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	files := []string{
		"README.md",
		"README-pypi.md",
		filepath.Join("examples", "python", "__main__.py"),
	}
	badPatterns := []string{
		"project_id=project.id,",
		"project_id=project.id)",
		"check_id=check.id,",
		"check_id=check.id)",
		"org = systeam.get_organization()",
	}
	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		text := string(raw)
		for _, bad := range badPatterns {
			if strings.Contains(text, bad) {
				t.Errorf("%s passes bare string resource .id into integer field (%q); use .apply(int)", rel, bad)
			}
		}
		if !strings.Contains(text, ".apply(int)") {
			t.Errorf("%s should demonstrate .apply(int) for numeric resource IDs", rel)
		}
	}
}

func TestNotificationChannelDocsUseSecretConfigAndCleanIdentifiers(t *testing.T) {
	root, sc := loadSchema(t)
	nc, ok := sc.Resources["systeam:index/notificationChannel:NotificationChannel"]
	if !ok {
		t.Fatalf("schema missing NotificationChannel resource")
	}
	pyRaw, err := os.ReadFile(filepath.Join(root, "sdk", "python", "pulumi_systeam", "notification_channel.py"))
	if err != nil {
		t.Fatalf("read notification_channel.py: %v", err)
	}
	docsByName := map[string]string{
		"schema NotificationChannel.description":            nc.Description,
		"schema NotificationChannel.config.description":     nc.InputProperties["config"].Description,
		"sdk/python/pulumi_systeam/notification_channel.py": string(pyRaw),
	}
	forbidden := []string{
		`config.require("slackWebhookUrl")`,
		`config.require("webhookUrl")`,
		`config.Require("slackWebhookUrl")`,
		`config.Require("webhookUrl")`,
		`cfg.Require("slackWebhookUrl")`,
		`cfg.Require("webhookUrl")`,
		`config.get("slackWebhookUrl")`,
		`config.get("webhookUrl")`,
		"channel*type",
		"webhook*url",
	}
	for name, text := range docsByName {
		for _, bad := range forbidden {
			if strings.Contains(text, bad) {
				t.Errorf("%s contains forbidden plaintext/mangled doc snippet %q", name, bad)
			}
		}
	}
	for _, want := range []string{
		"pulumi config set --secret",
		`require_secret("slackWebhookUrl")`,
		`require_secret("webhookUrl")`,
	} {
		if !strings.Contains(nc.Description, want) {
			t.Errorf("schema NotificationChannel.description missing %q", want)
		}
		if !strings.Contains(string(pyRaw), want) {
			t.Errorf("notification_channel.py missing %q", want)
		}
	}
	for _, want := range []string{
		`requireSecret("slackWebhookUrl")`,
		`RequireSecret("slackWebhookUrl")`,
		"secret: true",
	} {
		if !strings.Contains(nc.Description, want) {
			t.Errorf("schema NotificationChannel.description missing multi-language secret snippet %q", want)
		}
	}
}

// The upstream Import section starts with an inline `terraform import` command. Without the doc
// edit rule the bridge turned it and the rest of the sentence into one broken code block.
func TestCheckImportDocIsCopyable(t *testing.T) {
	_, sc := loadSchema(t)
	desc := sc.Resources["systeam:index/check:Check"].Description
	want := "$ pulumi import systeam:index/check:Check example <check_id>\n```"
	if !strings.Contains(desc, want) {
		t.Fatalf("Check description lacks a clean import command block %q", want)
	}
	if !strings.Contains(desc, "Import cannot recover header") {
		t.Fatalf("Check description lost the import caveat")
	}
}
