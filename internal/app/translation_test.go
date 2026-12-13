package app

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mygo-translator/internal/core"
)

func TestAutoSourceResolvesEachTranslationFromSelectedLanguages(t *testing.T) {
	requests := make(chan string, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		requests <- string(body)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Translated\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.settings.AutoSource = true
	a.settings.TargetLang = "ja"
	a.settings.History.Enabled = true
	a.SourceSelName, a.TargetSelName = autoSourceLabel, languageName("ja")
	a.settings.Server.Port = server.Listener.Addr().(*net.TCPAddr).Port
	defer a.CancelTranslate()

	redrawn := make(chan struct{}, 1)
	a.invalidate = func() {
		select {
		case redrawn <- struct{}{}:
		default:
		}
	}

	for _, tc := range []struct {
		text, promptTarget, source, target string
	}{
		{"こんにちは", "Korean", "ja", "ko"},
		{"今天天气真好", "Japanese", "zh", "ja"},
		{"Hello there", "Japanese", "ko", "ja"},
	} {
		a.Mu.Lock()
		a.SourceText = tc.text
		a.Mu.Unlock()
		a.StartTranslate()

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		select {
		case body := <-requests:
			if !strings.Contains(body, tc.text) || !strings.Contains(body, "into "+tc.promptTarget+".") {
				t.Fatalf("request for %q should translate into %s, got %s", tc.text, tc.promptTarget, body)
			}
		case <-ctx.Done():
			t.Fatalf("no request for %q", tc.text)
		}
		for {
			a.Mu.Lock()
			active, notice := a.Streaming, a.Notice
			a.Mu.Unlock()
			if !active {
				break
			}
			select {
			case <-redrawn:
			case <-ctx.Done():
				t.Fatalf("translation did not finish: %s", notice)
			}
		}
		a.Mu.Lock()
		if len(a.history) == 0 {
			a.Mu.Unlock()
			t.Fatalf("no history entry for %q", tc.text)
		}
		entry := a.history[0]
		a.Mu.Unlock()
		if entry.Source != tc.text || entry.SourceLang != tc.source || entry.TargetLang != tc.target {
			t.Fatalf("history for %q should record %s → %s, got %+v", tc.text, tc.source, tc.target, entry)
		}
		cancel()
	}

	if a.SourceSelName != autoSourceLabel || a.TargetSelName != languageName("ja") ||
		a.settings.SourceLang != "ko" || a.settings.TargetLang != "ja" {
		t.Fatalf("automatic directions changed the selected pair: %s/%s (%s → %s)",
			a.SourceSelName, a.TargetSelName, a.settings.SourceLang, a.settings.TargetLang)
	}
}

func TestAutoSourceAllowsTargetMatchingFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hello\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.settings.Server.Port = server.Listener.Addr().(*net.TCPAddr).Port
	a.SourceText = "今天天气真好"
	a.SourceSelName = autoSourceLabel
	a.syncLanguageSelects()
	waitForSavedLanguageSelection(t, a, true, "en")
	completed := make(chan struct{}, 1)
	a.invalidate = func() {
		a.Mu.Lock()
		defer a.Mu.Unlock()
		if !a.Streaming && a.OutputText == "Hello" {
			select {
			case completed <- struct{}{}:
			default:
			}
		}
	}
	defer a.CancelTranslate()
	a.StartTranslate()
	select {
	case <-completed:
	case <-time.After(5 * time.Second):
		t.Fatal("translation did not complete")
	}

	a.TargetSelName = languageName("ko")
	a.syncLanguageSelects()
	a.Mu.Lock()
	settings, targetName := a.settings, a.TargetSelName
	a.Mu.Unlock()
	waitForSavedLanguageSelection(t, a, settings.AutoSource, settings.TargetLang)
	if !settings.AutoSource || settings.TargetLang != "ko" || targetName != languageName("ko") {
		t.Fatalf("target should remain ko in Auto mode, got %s (auto=%t)", settings.TargetLang, settings.AutoSource)
	}
	if settings.SourceLang == settings.TargetLang {
		t.Fatal("fallback must differ from the target")
	}
}

func TestSwapLanguagesReversesAutoTranslation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"안녕하세요\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	a := workspaceApp()
	a.paths = core.AppPathsFromRoot(t.TempDir())
	a.settings.AutoSource = true
	a.settings.TargetLang = "ja"
	a.SourceSelName, a.TargetSelName = autoSourceLabel, languageName("ja")
	a.settings.Server.Port = server.Listener.Addr().(*net.TCPAddr).Port
	a.SourceText = "こんにちは"
	completed := make(chan struct{}, 1)
	a.invalidate = func() {
		a.Mu.Lock()
		defer a.Mu.Unlock()
		if !a.Streaming && a.OutputText == "안녕하세요" {
			select {
			case completed <- struct{}{}:
			default:
			}
		}
	}
	defer a.CancelTranslate()
	a.StartTranslate()
	select {
	case <-completed:
	case <-time.After(5 * time.Second):
		t.Fatal("translation did not complete")
	}

	a.SwapLanguages()
	a.Mu.Lock()
	settings, sourceName, targetName := a.settings, a.SourceSelName, a.TargetSelName
	a.Mu.Unlock()
	waitForSavedLanguageSelection(t, a, settings.AutoSource, settings.TargetLang)
	if settings.AutoSource || settings.SourceLang != "ko" || settings.TargetLang != "ja" ||
		sourceName != languageName("ko") || targetName != languageName("ja") {
		t.Fatalf("swap should select manual ko → ja, got %s → %s (auto=%t)",
			settings.SourceLang, settings.TargetLang, settings.AutoSource)
	}
}

func waitForSavedLanguageSelection(t *testing.T, a *App, auto bool, target string) {
	t.Helper()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		settings, notice := core.LoadOrDefault(a.paths.SettingsFile())
		if notice == "" && settings.AutoSource == auto && settings.TargetLang == target {
			return
		}
		select {
		case <-tick.C:
		case <-timer.C:
			t.Fatalf("settings did not save target %s (auto=%t)", target, auto)
		}
	}
}

func TestCapturedTextReplacesStreamingTranslation(t *testing.T) {
	const oldSource = "The first selection."
	const newSource = "The second selection."
	oldCanceled := make(chan struct{})
	releaseOld := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeDelta := func(output string) {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", output)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		switch {
		case strings.Contains(string(body), oldSource):
			writeDelta("Old partial")
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
				close(oldCanceled)
			case <-releaseOld:
				writeDelta(" result")
				fmt.Fprint(w, "data: [DONE]\n\n")
			}
		case strings.Contains(string(body), newSource):
			writeDelta("New translation")
			fmt.Fprint(w, "data: [DONE]\n\n")
		default:
			http.Error(w, "unexpected translation input", http.StatusBadRequest)
		}
	}))
	defer server.Close()
	defer close(releaseOld)

	a := workspaceApp()
	a.settings.Server.Port = server.Listener.Addr().(*net.TCPAddr).Port
	a.SourceText = oldSource
	defer a.CancelTranslate()
	redrawn := make(chan struct{}, 1)
	a.invalidate = func() {
		select {
		case redrawn <- struct{}{}:
		default:
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	waitOutput := func(want string, streaming bool) {
		t.Helper()
		for {
			a.Mu.Lock()
			output, active, notice := a.OutputText, a.Streaming, a.Notice
			a.Mu.Unlock()
			if output == want && active == streaming {
				return
			}
			select {
			case <-redrawn:
			case <-ctx.Done():
				t.Fatalf("want output %q (streaming=%t), got %q (streaming=%t, notice=%q)", want, streaming, output, active, notice)
			}
		}
	}

	a.StartTranslate()
	waitOutput("Old partial", true)
	a.translateCapturedText(newSource)
	a.Mu.Lock()
	source, seq := a.SourceText, a.translateSeq
	a.Mu.Unlock()
	if source != newSource || seq != 2 {
		t.Fatalf("capture source=%q, translation sequence=%d; expected a new request for the new source", source, seq)
	}
	select {
	case <-oldCanceled:
	case <-ctx.Done():
		t.Fatal("superseded request was not canceled")
	}
	waitOutput("New translation", false)
}
