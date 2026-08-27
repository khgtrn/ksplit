package main

import (
	_ "embed"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"ksplit/pkg/i18n"
	"ksplit/pkg/merger"
	"ksplit/pkg/splitter"
)

const defaultChunkSize = "100"

// Kept at 64x64: on this X11/libX11 stack, setting a _NET_WM_ICON property
// built from a larger source image (128x128 and up) silently fails to reach
// the window manager, while the same code path works reliably at this size.
//
//go:embed img/ksplit-64.png
var iconPNG []byte

type operationUI struct {
	progress *widget.ProgressBar
	status   *localizedStatus
	button   *widget.Button
}

type localizedStatus struct {
	label       *widget.Label
	translator  *i18n.Translator
	key         i18n.Key
	percent     float64
	showPercent bool
}

func newLocalizedStatus(translator *i18n.Translator, key i18n.Key) *localizedStatus {
	status := &localizedStatus{label: widget.NewLabel(""), translator: translator, key: key}
	status.Refresh()
	return status
}

func (s *localizedStatus) Set(key i18n.Key) {
	s.key = key
	s.showPercent = false
	s.Refresh()
}

func (s *localizedStatus) SetProgress(key i18n.Key, percent float64) {
	s.key = key
	s.percent = percent
	s.showPercent = true
	s.Refresh()
}

func (s *localizedStatus) Refresh() {
	text := s.translator.T(s.key)
	if s.showPercent {
		text = fmt.Sprintf("%s %.0f%%", text, s.percent*100)
	}
	s.label.SetText(text)
}

func main() {
	application := app.NewWithID("io.ksplit.desktop")
	application.SetIcon(fyne.NewStaticResource("ksplit.png", iconPNG))
	application.Settings().SetTheme(theme.LightTheme())
	translator := i18n.New(i18n.Vietnamese)
	// On X11, GLFW derives the WM_CLASS property (what many docks/taskbars use
	// to label a running app, separately from the window title) from whatever
	// title the window currently holds at the moment the native window is
	// actually created — which happens lazily, on the first Show(), not on
	// NewWindow(). WM_CLASS is always stored as a plain Latin-1 STRING with no
	// UTF-8 support, so it must stay ASCII: keep the window titled "KSplit"
	// until after Show() creates the native window, then switch to the
	// localized title. SetTitle only updates WM_NAME/_NET_WM_NAME (the
	// titlebar) on an already-created window; it never touches WM_CLASS.
	window := application.NewWindow("KSplit")
	window.Resize(fyne.NewSize(680, 430))

	splitPath := widget.NewEntry()
	splitPath.SetPlaceHolder(translator.T(i18n.SplitPlaceholder))
	splitSize := widget.NewEntry()
	splitSize.SetText(defaultChunkSize)
	splitSize.Validator = func(value string) error {
		n, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil || n <= 0 {
			return fmt.Errorf("%s", translator.T(i18n.InvalidPositiveSize))
		}
		return nil
	}
	splitUnit := widget.NewSelect([]string{"MB", "GB"}, nil)
	splitUnit.SetSelected("MB")
	splitProgress := widget.NewProgressBar()
	splitProgress.Hide()
	splitStatus := newLocalizedStatus(translator, i18n.SplitReady)

	mergePath := widget.NewEntry()
	mergePath.SetPlaceHolder(translator.T(i18n.MergePlaceholder))
	mergeProgress := widget.NewProgressBar()
	mergeProgress.Hide()
	mergeStatus := newLocalizedStatus(translator, i18n.MergeReady)

	chooseSplit := widget.NewButtonWithIcon(translator.T(i18n.ChooseFile), theme.FolderOpenIcon(), func() {
		chooseFile(window, translator, func(path string) { splitPath.SetText(path) })
	})
	chooseMerge := widget.NewButtonWithIcon(translator.T(i18n.ChooseFile), theme.FolderOpenIcon(), func() {
		chooseFile(window, translator, func(path string) { mergePath.SetText(path) })
	})

	var splitButton *widget.Button
	splitButton = widget.NewButtonWithIcon(translator.T(i18n.StartSplit), theme.MediaPlayIcon(), func() {
		path := strings.TrimSpace(splitPath.Text)
		if path == "" {
			dialog.ShowError(fmt.Errorf("%s", translator.T(i18n.SelectSource)), window)
			return
		}
		chunkSize, err := bytesFromInput(splitSize.Text, splitUnit.Selected, translator)
		if err != nil {
			dialog.ShowError(err, window)
			return
		}
		ui := operationUI{progress: splitProgress, status: splitStatus, button: splitButton}
		startOperation(window, ui, i18n.Splitting, func(update func(int64, int64)) error {
			return splitter.Split(path, chunkSize, update)
		}, func() {
			dialog.ShowInformation(translator.T(i18n.SplitCompleteTitle), translator.T(i18n.SplitCompleteMessage), window)
		})
	})
	splitButton.Importance = widget.HighImportance

	var mergeButton *widget.Button
	mergeButton = widget.NewButtonWithIcon(translator.T(i18n.StartMerge), theme.MediaPlayIcon(), func() {
		path := strings.TrimSpace(mergePath.Text)
		if path == "" {
			dialog.ShowError(fmt.Errorf("%s", translator.T(i18n.SelectFirstPart)), window)
			return
		}
		ui := operationUI{progress: mergeProgress, status: mergeStatus, button: mergeButton}
		startOperation(window, ui, i18n.Merging, func(update func(int64, int64)) error {
			return merger.Merge(path, update)
		}, func() {
			dialog.ShowInformation(translator.T(i18n.MergeCompleteTitle), translator.T(i18n.MergeCompleteMessage), window)
		})
	})
	mergeButton.Importance = widget.HighImportance

	splitTitle := widget.NewLabelWithStyle(translator.T(i18n.SplitTitle), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	sourceFileLabel := widget.NewLabel(translator.T(i18n.SourceFile))
	chunkSizeLabel := widget.NewLabel(translator.T(i18n.ChunkSize))
	splitTab := container.NewTabItemWithIcon(translator.T(i18n.TabSplit), theme.ContentCutIcon(), padded(
		sectionTitle(splitTitle),
		sourceFileLabel,
		container.NewBorder(nil, nil, nil, chooseSplit, splitPath),
		chunkSizeLabel,
		container.NewGridWithColumns(2, splitSize, splitUnit),
		layout.NewSpacer(),
		splitProgress,
		splitStatus.label,
		container.NewHBox(layout.NewSpacer(), splitButton),
	))

	mergeTitle := widget.NewLabelWithStyle(translator.T(i18n.MergeTitle), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	firstPartLabel := widget.NewLabel(translator.T(i18n.FirstPart))
	partsAutoLabel := widget.NewLabel(translator.T(i18n.PartsAutoDiscovery))
	mergeTab := container.NewTabItemWithIcon(translator.T(i18n.TabMerge), theme.ContentAddIcon(), padded(
		sectionTitle(mergeTitle),
		firstPartLabel,
		container.NewBorder(nil, nil, nil, chooseMerge, mergePath),
		partsAutoLabel,
		layout.NewSpacer(),
		mergeProgress,
		mergeStatus.label,
		container.NewHBox(layout.NewSpacer(), mergeButton),
	))

	tabs := container.NewAppTabs(splitTab, mergeTab)
	tabs.SetTabLocation(container.TabLocationTop)

	darkMode := false
	themeButton := widget.NewButtonWithIcon("", theme.ColorPaletteIcon(), nil)
	themeButton.Importance = widget.LowImportance
	refreshThemeButton := func() {
		if darkMode {
			themeButton.SetText("Light")
		} else {
			themeButton.SetText("Dark")
		}
	}
	refreshThemeButton()
	themeButton.OnTapped = func() {
		darkMode = !darkMode
		if darkMode {
			application.Settings().SetTheme(theme.DarkTheme())
		} else {
			application.Settings().SetTheme(theme.LightTheme())
		}
		refreshThemeButton()
	}

	languageButton := widget.NewButtonWithIcon("EN", theme.ViewRefreshIcon(), nil)
	languageButton.Importance = widget.LowImportance
	refreshLanguage := func() {
		window.SetTitle(translator.T(i18n.WindowTitle))
		splitTab.Text = translator.T(i18n.TabSplit)
		mergeTab.Text = translator.T(i18n.TabMerge)
		splitTitle.SetText(translator.T(i18n.SplitTitle))
		sourceFileLabel.SetText(translator.T(i18n.SourceFile))
		chunkSizeLabel.SetText(translator.T(i18n.ChunkSize))
		mergeTitle.SetText(translator.T(i18n.MergeTitle))
		firstPartLabel.SetText(translator.T(i18n.FirstPart))
		partsAutoLabel.SetText(translator.T(i18n.PartsAutoDiscovery))
		splitPath.SetPlaceHolder(translator.T(i18n.SplitPlaceholder))
		mergePath.SetPlaceHolder(translator.T(i18n.MergePlaceholder))
		chooseSplit.SetText(translator.T(i18n.ChooseFile))
		chooseMerge.SetText(translator.T(i18n.ChooseFile))
		splitButton.SetText(translator.T(i18n.StartSplit))
		mergeButton.SetText(translator.T(i18n.StartMerge))
		splitStatus.Refresh()
		mergeStatus.Refresh()
		if translator.Language() == i18n.Vietnamese {
			languageButton.SetText("EN")
		} else {
			languageButton.SetText("VI")
		}
		tabs.Refresh()
	}
	languageButton.OnTapped = func() {
		translator.Toggle()
		refreshLanguage()
	}
	languageOverlay := container.NewVBox(
		container.NewHBox(layout.NewSpacer(), themeButton, languageButton),
		layout.NewSpacer(),
	)
	window.SetContent(container.NewStack(tabs, languageOverlay))

	window.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		if len(uris) == 0 {
			return
		}
		path := filepath.Clean(uris[0].Path())
		if strings.HasSuffix(strings.ToLower(path), ".ksplit_001") {
			mergePath.SetText(path)
			tabs.Select(mergeTab)
			return
		}
		splitPath.SetText(path)
		tabs.Select(splitTab)
	})

	// Equivalent to window.ShowAndRun(), but with the localized title applied
	// only after Show() has created the native window and locked in the
	// ASCII WM_CLASS above.
	window.Show()
	window.SetTitle(translator.T(i18n.WindowTitle))
	application.Run()
}

func padded(objects ...fyne.CanvasObject) fyne.CanvasObject {
	return container.NewPadded(container.NewVBox(objects...))
}

func sectionTitle(label *widget.Label) fyne.CanvasObject {
	return container.NewVBox(label, widget.NewSeparator())
}

func chooseFile(window fyne.Window, translator *i18n.Translator, selected func(string)) {
	dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, window)
			return
		}
		if reader == nil {
			return
		}
		path := filepath.Clean(reader.URI().Path())
		if err := reader.Close(); err != nil {
			dialog.ShowError(fmt.Errorf("%s", translator.T(i18n.CloseSelectedFileFailed, err)), window)
			return
		}
		selected(path)
	}, window)
}

func bytesFromInput(value, unit string, translator *i18n.Translator) (int64, error) {
	n, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s", translator.T(i18n.InvalidPositiveSize))
	}
	multiplier := float64(1024 * 1024)
	if unit == "GB" {
		multiplier *= 1024
	}
	if n > float64(math.MaxInt64)/multiplier {
		return 0, fmt.Errorf("%s", translator.T(i18n.ChunkSizeTooLarge))
	}
	bytes := int64(n * multiplier)
	if bytes <= 0 {
		return 0, fmt.Errorf("%s", translator.T(i18n.ChunkSizeTooSmall))
	}
	return bytes, nil
}

func startOperation(window fyne.Window, ui operationUI, runningKey i18n.Key, operation func(func(int64, int64)) error, success func()) {
	ui.button.Disable()
	ui.progress.SetValue(0)
	ui.progress.Show()
	ui.status.Set(runningKey)

	go func() {
		err := operation(func(completed, total int64) {
			value := float64(completed) / float64(total)
			fyne.Do(func() {
				ui.progress.SetValue(value)
				ui.status.SetProgress(runningKey, value)
			})
		})
		fyne.Do(func() {
			ui.button.Enable()
			if err != nil {
				ui.status.Set(i18n.OperationFailed)
				dialog.ShowError(fmt.Errorf("%s", ui.status.translator.ErrorMessage(err)), window)
				return
			}
			ui.progress.SetValue(1)
			ui.status.Set(i18n.OperationComplete)
			success()
		})
	}()
}
