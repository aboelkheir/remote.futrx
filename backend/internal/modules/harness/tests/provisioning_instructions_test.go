package tests

import (
	"strings"
	"testing"

	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/provisioning"
)

// provisioningPublicHostnamePlaceholder is the placeholder that
// provisioning.InstructionsTemplate documents replacing with the hostname.
const provisioningPublicHostnamePlaceholder = "{{PUBLIC_HOSTNAME}}"

func TestProvisioningInstructionsTemplateUsesInstalledHostname(t *testing.T) {
	content := string(provisioning.InstructionsTemplate("Remote.Example.com."))

	for _, want := range []string{
		"https://remote.example.com",
		"https://remote.example.com/agent-references/dev-servers.md",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("rendered instructions do not contain %q", want)
		}
	}
	if strings.Contains(content, provisioningPublicHostnamePlaceholder) {
		t.Fatal("rendered instructions still contain the hostname placeholder")
	}
	if strings.Contains(content, "remote.futrx.com") {
		t.Fatal("rendered instructions contain the production hostname")
	}
}

func TestProvisioningOdooReleaseRequiresExplicitAuthorization(t *testing.T) {
	instructions := strings.Join(strings.Fields(string(provisioning.InstructionsTemplate("remote.example.com"))), " ")
	for _, rule := range []string{
		"By default the administrator handles merges and deployments",
		"odoo-20 (abu-odoo/Odoo-20-Community)",
		"explicit merge request",
		"explicit deployment instruction",
		"A push or review request grants neither permission",
		"Back up the target database and filestore together",
	} {
		if !strings.Contains(instructions, rule) {
			t.Errorf("missing release rule %q", rule)
		}
	}
}
