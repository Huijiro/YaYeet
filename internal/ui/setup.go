package ui

import (
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/Huijiro/YaYeet/internal/config"
	"github.com/Huijiro/YaYeet/internal/game"
	"github.com/Huijiro/YaYeet/internal/runner"
)

func missingRunnerMessage(name string) string {
	if name == "" {
		return "No Wine/Proton runner is configured. Choose one in Configuration."
	}
	return name + " is no longer installed. Choose another Wine/Proton runner in Configuration."
}

func setupPage(logger *slog.Logger, configuration *config.Configuration, runners []runner.Runner, window fyne.Window, actionLabel string, onComplete func()) fyne.CanvasObject {
	runnerOptions := make([]string, 0, len(runners))
	runnerByOption := make(map[string]runner.Runner, len(runners))
	for _, discovered := range runners {
		option := discovered.Name + " (" + discovered.Version + ", " + string(discovered.Source) + ")"
		runnerOptions = append(runnerOptions, option)
		runnerByOption[option] = discovered
	}

	status := widget.NewLabel("")
	runnerSelect := widget.NewSelect(runnerOptions, func(option string) {
		if discovered, ok := runnerByOption[option]; ok {
			configuration.SetRunner(discovered)
			status.SetText("")
		}
	})

	selectedRunner := configuration.Runner.Executable
	if selectedRunner == "" && len(runners) > 0 {
		defaultRunner := config.DefaultRunner(runners)
		configuration.SetRunner(defaultRunner)
		selectedRunner = defaultRunner.Executable
	}
	for option, discovered := range runnerByOption {
		if discovered.Executable == selectedRunner {
			runnerSelect.SetSelected(option)
			break
		}
	}

	installationPath := widget.NewEntry()
	installationPath.SetText(configuration.InstallationPath)

	installationPicker := newOutlinedButton("Choose folder", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err == nil && uri != nil {
				installationPath.SetText(uri.Path())
			}
		}, window)
	})

	prefixPath := widget.NewEntry()
	prefixPath.SetText(configuration.WinePrefix)

	launchArguments := widget.NewEntry()
	launchArguments.SetText(configuration.LaunchArguments)

	prefixPicker := newOutlinedButton("Choose folder", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err == nil && uri != nil {
				prefixPath.SetText(uri.Path())
			}
		}, window)
	})

	pathsForm := container.New(layout.NewFormLayout(),
		widget.NewLabel("Game installation"),
		container.NewBorder(nil, nil, nil, installationPicker, installationPath),
		widget.NewLabel("Wine/Proton prefix"),
		container.NewBorder(nil, nil, nil, prefixPicker, prefixPath),
	)

	showUnstable := widget.NewCheck("Show unstable", nil)
	showUnstable.SetChecked(configuration.ShowUnstable)
	showTest := widget.NewCheck("Show test", nil)
	showTest.SetChecked(configuration.ShowTest)
	showRevisions := widget.NewCheck("Show revisions", nil)
	showRevisions.SetChecked(configuration.ShowRevisions)
	hideWhileGameRunning := widget.NewCheck("Hide launcher when game is open", nil)
	hideWhileGameRunning.SetChecked(configuration.HideWhileGameRunning)

	localArchiveButton := newOutlinedButton("Install local game archive", func() {
		configuration.InstallationPath = installationPath.Text
		configuration.WinePrefix = prefixPath.Text
		promptLocalGameArchiveInstall(logger, installationPath.Text, prefixPath.Text, window)
	})

	// Without any discovered runners there is nothing to choose, so saving stays possible.
	runnerProblem := func() string {
		if len(runners) == 0 || game.CheckRunner(configuration.Runner.Executable) == nil {
			return ""
		}
		return missingRunnerMessage(configuration.Runner.Name)
	}
	status.SetText(runnerProblem())
	var continueButton *outlinedButton
	continueButton = newOutlinedButton(actionLabel, func() {
		if problem := runnerProblem(); problem != "" {
			status.SetText(problem)
			return
		}
		configuration.InstallationPath = installationPath.Text
		configuration.WinePrefix = prefixPath.Text
		configuration.ShowUnstable = showUnstable.Checked
		configuration.ShowTest = showTest.Checked
		configuration.ShowRevisions = showRevisions.Checked
		configuration.HideWhileGameRunning = hideWhileGameRunning.Checked
		configuration.LaunchArguments = launchArguments.Text
		configurationToSave := *configuration
		continueButton.Disable()
		status.SetText("")

		go func() {
			err := configurationToSave.Save()
			fyne.Do(func() {
				if err != nil {
					continueButton.Enable()
					status.SetText("Could not save configuration: " + err.Error())
					return
				}
				onComplete()
			})
		}()
	})

	content := container.NewVBox(
		widget.NewLabel("Choose where the game and its Wine prefix should live. Leave the options as is to use defaults."),
		pathsForm,
		container.NewBorder(nil, nil, widget.NewLabel("Wine/Proton runner"), nil, outlinedInput(runnerSelect)),
		widget.NewLabel("Version filters"),
		withoutInteractionEffect(showUnstable),
		withoutInteractionEffect(showTest),
		withoutInteractionEffect(showRevisions),
		widget.NewLabel("Launcher behavior"),
		withoutInteractionEffect(hideWhileGameRunning),
		container.NewBorder(nil, nil, widget.NewLabel("Custom launch arguments"), nil, outlinedInput(launchArguments)),
		widget.NewLabel("Experimental"),
		widget.NewLabel("Install a full game .7z released outside the normal patcher. Requires 7z on PATH."),
		localArchiveButton,
		continueButton,
		status,
	)

	return container.NewCenter(content)
}
