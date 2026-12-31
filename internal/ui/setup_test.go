package ui

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/Huijiro/YaYeet/internal/config"
	"github.com/Huijiro/YaYeet/internal/runner"
)

func TestSettingsRequireReplacingMissingRunner(t *testing.T) {
	test.NewTempApp(t)
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	available := filepath.Join(root, "new-runner")
	if err := os.WriteFile(available, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	configuration := &config.Configuration{
		Version:          1,
		InstallationPath: root,
		DownloadPath:     root,
		WinePrefix:       root,
		Runner:           config.Runner{Name: "Old Proton", Executable: filepath.Join(root, "old-runner")},
	}
	runners := []runner.Runner{{Name: "New Proton", Executable: available, Version: "1", Source: runner.SourceSteam}}
	completed := make(chan struct{}, 1)
	window := test.NewTempWindow(t, widget.NewLabel(""))
	page := settingsPage(slog.Default(), configuration, runners, window, func() { completed <- struct{}{} })
	window.SetContent(page)

	var confirm *outlinedButton
	var runnerSelect *widget.Select
	var status *widget.Label
	var walk func(fyne.CanvasObject)
	walk = func(object fyne.CanvasObject) {
		switch typed := object.(type) {
		case *outlinedButton:
			if typed.Text == "Confirm" {
				confirm = typed
			}
		case *widget.Select:
			runnerSelect = typed
		case *widget.Label:
			if typed.Text == missingRunnerMessage("Old Proton") {
				status = typed
			}
		case *container.ThemeOverride:
			walk(typed.Content)
		case *fyne.Container:
			for _, child := range typed.Objects {
				walk(child)
			}
		}
	}
	walk(page)
	if confirm == nil || runnerSelect == nil || status == nil {
		t.Fatalf("missing widgets: confirm=%v select=%v status=%v", confirm != nil, runnerSelect != nil, status != nil)
	}

	confirm.OnTapped()
	if exists, err := config.Exists(); err != nil || exists {
		t.Fatalf("missing runner was saved: exists=%v err=%v", exists, err)
	}

	runnerSelect.SetSelectedIndex(0)
	if status.Text != "" {
		t.Fatalf("status = %q after choosing an available runner", status.Text)
	}
	confirm.OnTapped()
	select {
	case <-completed:
	case <-time.After(5 * time.Second):
		t.Fatal("saving with an available runner did not complete")
	}
	if configuration.Runner.Executable != available {
		t.Fatalf("runner = %q, want %q", configuration.Runner.Executable, available)
	}
}
