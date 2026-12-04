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
)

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
