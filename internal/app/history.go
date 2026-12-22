package app

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-translator/internal/core"
)

func (a *App) historyPath() string {
	return filepath.Join(filepath.Dir(a.paths.SettingsFile()), "history.json")
}

func historyRetentionName(days int) string {
	switch days {
	case 0:
		return "무제한"
	case 30:
		return "최근 30일"
	default:
		return "최근 7일"
	}
}

// Caller holds Mu, or is initializing the application.
func (a *App) saveHistoryLocked() {
	a.history = core.PruneHistory(a.history, a.settings.History.RetentionDays, time.Now())
	if err := core.SaveHistory(a.historyPath(), a.history); err != nil {
		a.Notice = fmt.Sprintf("히스토리를 저장하지 못했습니다: %v", err)
	}
}

func (a *App) pruneHistoryLocked() {
	kept := core.PruneHistory(a.history, a.settings.History.RetentionDays, time.Now())
	if len(kept) != len(a.history) {
		a.history = kept
		a.saveHistoryLocked()
	}
}

func (a *App) openHistoryEntry(entry core.HistoryEntry) {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	a.dropImageLocked()
	a.SourceText, a.OutputText = entry.Source, entry.Translation
	a.OutputStats, a.ExplainFor = "", ""
	a.ExplainNotes = nil
	source := entry.SourceLang
	if entry.TargetLang == core.DefaultSource().Code && !core.ModelSupportsLanguage(a.activeModelKindLocked(), source) {
		source = core.DefaultTarget().Code
	}
	a.settings.SourceLang, a.settings.TargetLang = source, entry.TargetLang
	a.settings.AutoSource = false
	a.reconcileLanguagesLocked()
	if a.settings.TargetLang != entry.TargetLang {
		a.OutputText = ""
		a.Notice = "현재 모델이 기록의 대상 언어를 지원하지 않습니다."
	}
	a.Tab = tabTranslate
}

func (a *App) historyView(c *ui.Context) {
	a.Mu.Lock()
	a.pruneHistoryLocked()
	entries := append([]core.HistoryEntry(nil), a.history...)
	enabled, failed := a.settings.History.Enabled, a.historyFailed
	a.Mu.Unlock()
	ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "번역 히스토리").FontSize(18).Bold()
			ui.Box(c).Grow(1)
			// A file that failed to load can still be cleared from here.
			if ui.Button(c, "전체 삭제").Disabled(len(entries) == 0 && !failed).Clicked() {
				a.confirmHistoryWipe = true
			}
		})
		if !enabled {
			ui.Text(c, "저장 꺼짐 · 설정에서 활성화할 수 있습니다.")
		}
		ui.Text(c, "원문과 번역문은 이 컴퓨터에만 저장됩니다.").FontSize(12)
		ui.Scroll(c).Grow(1).Gap(12).Children(func() {
			if len(entries) == 0 {
				ui.Text(c, "저장된 번역이 없습니다.")
			}
			for _, entry := range entries {
				ui.Column(c).Gap(4).Children(func() {
					ui.Text(c, entry.CreatedAt.Local().Format("2006-01-02 15:04")+" · "+languageName(entry.SourceLang)+" → "+languageName(entry.TargetLang)).FontSize(12)
					ui.Text(c, entry.Source)
					ui.Text(c, entry.Translation)
					ui.Row(c).Children(func() {
						if !a.isStreaming() && ui.Button(c, "번역 화면에서 열기").Clicked() {
							a.openHistoryEntry(entry)
						}
					})
				})
			}
		})
	})
	if ui.AlertDialogWith(c, &a.confirmHistoryWipe, "히스토리를 모두 삭제할까요?", "삭제한 번역 기록은 되돌릴 수 없습니다.",
		ui.AlertButton{Label: "취소"}, ui.AlertButton{Label: "삭제", Destructive: true}) == 1 {
		a.clearHistory()
	}
}

func (a *App) clearHistory() {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	if err := core.SaveHistory(a.historyPath(), nil); err != nil {
		a.Notice = fmt.Sprintf("히스토리를 삭제하지 못했습니다: %v", err)
		return
	}
	a.history = nil
	a.historyFailed = false
}
