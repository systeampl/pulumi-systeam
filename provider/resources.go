package provider

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"strconv"

	pfbridge "github.com/pulumi/pulumi-terraform-bridge/pf/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/tokens"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/systeampl/pulumi-systeam/provider/pkg/version"
	"github.com/systeampl/terraform-provider-systeam/shim"
)

const (
	mainPkg = "systeam"
	mainMod = "index"
)

//go:embed cmd/pulumi-resource-systeam/bridge-metadata.json
var bridgeMetadata []byte

//go:embed docs/notification_channel.md
var notificationChannelDoc []byte

// All resources use the TF "id" (computed) as the Pulumi resource ID.
// The API returns integer ids, but a Pulumi resource ID must be a string.
// tfbridge.DelegateIDField requires the delegated field to already be a string
// and fails with "expected 'id' to be a string, found number", so stringify the
// numeric id here (agent registration tokens already carry a composite string id).
func numericIDField(field string) tfbridge.ComputeID {
	return func(_ context.Context, state resource.PropertyMap) (resource.ID, error) {
		v, ok := state[resource.PropertyKey(field)]
		if !ok || v.IsNull() {
			return "", fmt.Errorf("no %q in state to use as the resource id", field)
		}
		if v.IsNumber() {
			return resource.ID(strconv.FormatInt(int64(v.NumberValue()), 10)), nil
		}
		if v.IsString() {
			return resource.ID(v.StringValue()), nil
		}
		return "", fmt.Errorf("%q is neither a number nor a string; cannot use as id", field)
	}
}

var idField = numericIDField("id")

// checkImportInline is how the upstream check.md opens its Import section: the import command
// inline at the start of a sentence. The bridge reads that line as the import command and
// turns it, with the rest of the sentence, into a broken `pulumi import` code block.
var checkImportInline = []byte("`terraform import systeam_check.example <check_id>` cannot recover header\nvalues.")

// checkImportFenced puts the command in its own block, which the bridge translates cleanly.
var checkImportFenced = []byte("```shell\nterraform import systeam_check.example <check_id>\n```\n\nImport cannot recover header\nvalues.")

func docEditRules(defaults []tfbridge.DocsEdit) []tfbridge.DocsEdit {
	return append(defaults, tfbridge.DocsEdit{
		Path: "check.md",
		Edit: func(_ string, content []byte) ([]byte, error) {
			return bytes.Replace(content, checkImportInline, checkImportFenced, 1), nil
		},
	})
}

func Provider() tfbridge.ProviderInfo {
	prov := tfbridge.ProviderInfo{
		P:                 pfbridge.ShimProvider(shim.NewWithUserAgent("pulumi-systeam/" + version.Version)),
		MetadataInfo:      tfbridge.NewProviderMetadata(bridgeMetadata),
		Name:              "systeam",
		Version:           version.Version,
		DisplayName:       "SysChecks",
		Publisher:         "SysTeam",
		Description:       "A Pulumi package for SysChecks: uptime checks, on-call schedules, escalation policies, notification channels and status pages as code.",
		Keywords:          []string{"pulumi", "syschecks", "systeam", "monitoring", "uptime", "on-call", "incident-management", "status-page", "category/monitoring"},
		License:           "Apache-2.0",
		Homepage:          "https://syschecks.com",
		Repository:        "https://github.com/systeampl/pulumi-systeam",
		LogoURL:           "https://syschecks.com/favicon.svg",
		GitHubOrg:         "systeampl",
		PluginDownloadURL: "github://api.github.com/systeampl/pulumi-systeam",
		DocRules:          &tfbridge.DocRuleInfo{EditRules: docEditRules},
		Config:            map[string]*tfbridge.SchemaInfo{},
		Resources: map[string]*tfbridge.ResourceInfo{
			"systeam_project":   {Tok: tfbridge.MakeResource(mainPkg, mainMod, "Project"), ComputeID: idField},
			"systeam_check":     {Tok: tfbridge.MakeResource(mainPkg, mainMod, "Check"), ComputeID: idField},
			"systeam_check_slo": {Tok: tfbridge.MakeResource(mainPkg, mainMod, "CheckSlo"), ComputeID: idField},
			"systeam_notification_channel": {
				Tok:       tfbridge.MakeResource(mainPkg, mainMod, "NotificationChannel"),
				ComputeID: idField,
				Docs: &tfbridge.DocInfo{
					Markdown: notificationChannelDoc,
				},
				Fields: map[string]*tfbridge.SchemaInfo{
					"config": {Secret: tfbridge.True()},
				},
			},
			"systeam_maintenance_window":       {Tok: tfbridge.MakeResource(mainPkg, mainMod, "MaintenanceWindow"), ComputeID: idField},
			"systeam_escalation_policy":        {Tok: tfbridge.MakeResource(mainPkg, mainMod, "EscalationPolicy"), ComputeID: idField},
			"systeam_oncall_schedule":          {Tok: tfbridge.MakeResource(mainPkg, mainMod, "OncallSchedule"), ComputeID: idField},
			"systeam_status_page":              {Tok: tfbridge.MakeResource(mainPkg, mainMod, "StatusPage"), ComputeID: idField},
			"systeam_integration_key":          {Tok: tfbridge.MakeResource(mainPkg, mainMod, "IntegrationKey"), ComputeID: idField},
			"systeam_agent_registration_token": {Tok: tfbridge.MakeResource(mainPkg, mainMod, "AgentRegistrationToken"), ComputeID: idField},
			"systeam_team":                     {Tok: tfbridge.MakeResource(mainPkg, mainMod, "Team"), ComputeID: idField},
			"systeam_service":                  {Tok: tfbridge.MakeResource(mainPkg, mainMod, "Service"), ComputeID: idField},
			"systeam_lifecycle_watch":          {Tok: tfbridge.MakeResource(mainPkg, mainMod, "LifecycleWatch"), ComputeID: idField},
			"systeam_contact_method":           {Tok: tfbridge.MakeResource(mainPkg, mainMod, "ContactMethod"), ComputeID: idField},
			"systeam_playbook":                 {Tok: tfbridge.MakeResource(mainPkg, mainMod, "Playbook"), ComputeID: idField},
		},
		DataSources: map[string]*tfbridge.DataSourceInfo{
			"systeam_organization":         {Tok: tfbridge.MakeDataSource(mainPkg, mainMod, "getOrganization")},
			"systeam_team":                 {Tok: tfbridge.MakeDataSource(mainPkg, mainMod, "getTeam")},
			"systeam_service":              {Tok: tfbridge.MakeDataSource(mainPkg, mainMod, "getService")},
			"systeam_project":              {Tok: tfbridge.MakeDataSource(mainPkg, mainMod, "getProject")},
			"systeam_escalation_policy":    {Tok: tfbridge.MakeDataSource(mainPkg, mainMod, "getEscalationPolicy")},
			"systeam_oncall_schedule":      {Tok: tfbridge.MakeDataSource(mainPkg, mainMod, "getOncallSchedule")},
			"systeam_notification_channel": {Tok: tfbridge.MakeDataSource(mainPkg, mainMod, "getNotificationChannel")},
		},
		Python: &tfbridge.PythonInfo{
			PackageName: "pulumi_systeam",
			Requires: map[string]string{
				"pulumi": ">=3.0.0,<4.0.0",
			},
		},
	}

	prov.MustComputeTokens(tokens.SingleModule(mainPkg, mainMod, tokens.MakeStandard(mainPkg)))

	return prov
}
