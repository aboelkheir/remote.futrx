// Package cline runs Cline CLI with an isolated home for each conversation.
package cline

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/integration/nativeauth"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/adapter"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/compaction"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/provisioning"
)

// Adapter connects Cline's OpenAI-compatible provider to Remote.
type Adapter struct {
	nativeauth.Accounts
	BaseURL string
}

// Manifest pins the CLI used to interpret the JSON event stream.
func (Adapter) Manifest() adapter.Manifest {
	method := nativeauth.Method("cline", "https://cline.bot/", "Add NVIDIA in My connections or Team providers and choose the model in chat.")
	method.Credentials.StripEnv = append(method.Credentials.StripEnv, "CLINE_API_KEY", "CLINE_DATA_DIR", "CLINE_CONFIG_DIR", "CLINE_TRUST_WORKSPACE")
	return adapter.Manifest{
		ID: service.ProviderCline, Label: "Cline", Scopes: []adapter.Scope{adapter.ScopeHost, adapter.ScopeProject},
		Install:         provisioning.CLISpec{Name: "Cline", ImageLabel: "cline", Binary: "cline", VersionArgs: []string{"--version"}, PackageName: "cline", Version: provisioning.MustCLIVersion("CLINE_VERSION"), ReportVersion: true, CheckVersion: true, VerifyAfterInstall: true, InstallMode: provisioning.InstallWithNPM, InstallTimeout: 5 * time.Minute, WaitTimeout: 2 * time.Minute},
		Features:        adapter.Features{Turns: adapter.TurnFeatures{PlanMode: true}, Platform: adapter.PlatformFeatures{Streaming: adapter.StreamBlocks}},
		Auth:            adapter.Auth{Methods: []adapter.SignInMethod{method}},
		Home:            adapter.Home{Dir: ".cline", ViaHOME: true},
		PersistentState: []provisioning.PersistentDirectory{{Device: "cline-home", HostDirectory: "cline", ContainerPath: "/root/.cline"}},
		Compaction:      adapter.Compaction{Rules: compaction.DefaultRules()},
	}
}

var routePattern = regexp.MustCompile(`^nvidia-team/(kimi-k3\.1-pro|ai-[0-9a-f]{24})$`)

// Launch uses the real CLI's JSON mode. ACP in this release requires a
// subscription. Only a model-bound turn grant enters the temporary file.
func (a Adapter) Launch(run adapter.Run, at adapter.LaunchContext) (adapter.LaunchSpec, error) {
	if at.NvidiaGrant == "" || !strings.HasPrefix(a.BaseURL, "https://") {
		return adapter.LaunchSpec{}, adapter.ErrNotSignedIn
	}
	req := run.Request
	if run.ModelProvider != "nvidia-team" || !routePattern.MatchString(req.Model) || req.ResumeID != "" {
		return adapter.LaunchSpec{}, adapter.ErrInvalidInput
	}
	model := strings.TrimPrefix(req.Model, "nvidia-team/")
	const provider = "openai-compatible"
	settings := map[string]string{"provider": provider, "model": model, "apiKey": at.NvidiaGrant, "baseUrl": strings.TrimRight(a.BaseURL, "/") + "/inference/nvidia/v1"}
	config, err := json.Marshal(map[string]any{"version": 1, "lastUsedProvider": provider, "modes": map[string]string{}, "providers": map[string]any{provider: map[string]any{"settings": settings, "updatedAt": time.Now().UTC(), "tokenSource": "manual"}}})
	if err != nil {
		return adapter.LaunchSpec{}, err
	}
	const start = `set -eu
umask 077
export HOME="$1"
mkdir -p "$HOME/.cline/data/settings"
ln -s "$HOME/providers.json" "$HOME/.cline/data/settings/providers.json"
shift
CLINE_TRUST_WORKSPACE=1 exec cline "$@" -- "Process the following request from stdin."`
	args := []string{"-c", start, "cline", at.TempDir, "--json", "--auto-approve", "false", "-P", provider, "-m", model}
	if req.Mode == service.RunModePlan {
		args = append(args, "--plan")
	}
	return adapter.LaunchSpec{Program: "sh", Args: args, TempFiles: []adapter.TempFile{{Name: "providers.json", Content: config}}}, nil
}

// SessionFiles is empty because JSON runs receive history from Remote.
// Native --id would force interactive mode in Cline 3.0.77.
func (Adapter) SessionFiles(string) []string { return nil }

// Capabilities leaves discovery to the actor-scoped API catalog.
func (Adapter) Capabilities(context.Context, adapter.Login) (service.Capabilities, error) {
	return service.Capabilities{Provider: service.ProviderCline, Label: "Cline", Source: service.CapabilitySourceLive, Modes: service.ProviderModes(true), DefaultMode: service.RunModeDefault}, nil
}

// ClassifyFailure leaves nonzero exits to the shared runner.
func (Adapter) ClassifyFailure(adapter.Failure) error { return nil }

// NewProtocol creates a fresh JSON event decoder for each message.
func (Adapter) NewProtocol(run adapter.Run) adapter.Protocol { return &protocol{req: run.Request} }
