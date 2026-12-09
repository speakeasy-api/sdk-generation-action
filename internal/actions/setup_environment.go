package actions

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/speakeasy-api/sdk-gen-config/workflow"
	"github.com/speakeasy-api/sdk-generation-action/internal/environment"
)

func setupRustForTargets(wf *workflow.Workflow, targetIDs []string) error {
	if !selectsRust(wf, targetIDs) {
		return nil
	}

	cmd := exec.Command("/usr/local/bin/speakeasy-install-rust")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to install Rust generation tools: %w", err)
	}
	return nil
}

func selectsRust(wf *workflow.Workflow, targetIDs []string) bool {
	for name, target := range wf.Targets {
		if target.Target != "rust" {
			continue
		}
		for _, id := range targetIDs {
			switch strings.TrimSpace(id) {
			case "all", name:
				return true
			}
		}
	}
	return false
}

// SetupEnvironment will install runtime environment dependencies.
//
// For example if pnpm is desired instead of npm for target compilation and
// publishing, then an input (pnpm_version in this case) should be set to a
// non-empty value and this logic will install the dependency.
func SetupEnvironment() error {
	if err := installPoetry(); err != nil {
		return err
	}

	if err := installUv(); err != nil {
		return err
	}

	if pnpmVersion := environment.GetPnpmVersion(); pnpmVersion != "" {
		pnpmPackageSpec := "pnpm@" + pnpmVersion
		cmd := exec.Command("npm", "install", "-g", pnpmPackageSpec)

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("error installing %s: %w", pnpmPackageSpec, err)
		}
	}

	return nil
}

// Installs poetry using pipx. If the INPUT_POETRY_VERSION environment variable
// is set, it will install that version.
func installPoetry() error {
	poetrySpec := "poetry"

	if poetryVersion := environment.GetPoetryVersion(); poetryVersion != "" {
		poetrySpec = "poetry==" + poetryVersion
	}

	cmd := exec.Command("pipx", "install", "--global", poetrySpec)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error installing poetry: %w", err)
	}

	return nil
}

// Installs uv using pipx. If the INPUT_UV_VERSION environment variable
// is set, it will install that version.
func installUv() error {
	uvSpec := "uv"

	if uvVersion := environment.GetUvVersion(); uvVersion != "" {
		uvSpec = "uv==" + uvVersion
	}

	cmd := exec.Command("pipx", "install", "--global", uvSpec)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error installing uv: %w", err)
	}

	return nil
}
