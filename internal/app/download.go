package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"mygo-translator/internal/core"
)

// StartDownload begins downloading a catalog model with resume support.
func (a *App) StartDownload(option core.ModelOption) {
	a.startDownload(option, false)
}

func (a *App) startDownload(option core.ModelOption, selectModel bool) {
	a.Mu.Lock()
	if a.DownloadID != "" {
		a.Mu.Unlock()
		return
	}
	a.DownloadID = option.ID
	a.Download = core.DownloadProgress{Total: option.SizeBytes}
	ctx, cancel := context.WithCancel(context.Background())
	a.downloadC = cancel
	base := a.settings.DownloadBase
	dest := filepath.Join(a.paths.ModelsDir(), option.FileName())
	a.Mu.Unlock()
	a.Invalidate()

	go func() {
		defer cancel()
		a.runDownload(ctx, option, option.DownloadURL(base), dest, core.PartPath(dest), selectModel)
	}()
}

// runDownload streams the file, resuming from the .part file when present.
func (a *App) runDownload(ctx context.Context, option core.ModelOption, url, dest, part string, selectModel bool) {
	progress := int64(0)
	if info, err := os.Stat(part); err == nil {
		progress = info.Size()
	}
	request := func(offset int64) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept-Encoding", "identity")
		if offset > 0 {
			req.Header.Set("Range", "bytes="+strconv.FormatInt(offset, 10)+"-")
		}
		return http.DefaultClient.Do(req)
	}
	resp, doErr := request(progress)
	if doErr == nil && progress > 0 && (resp.StatusCode == http.StatusRequestedRangeNotSatisfiable ||
		(resp.StatusCode == http.StatusPartialContent && !core.ValidModelContentRange(resp.Header.Get("Content-Range"), progress, option.SizeBytes, resp.ContentLength))) {
		resp.Body.Close()
		if err := os.Remove(part); err != nil {
			a.finishDownload(fmt.Sprintf("이어받기 파일을 지우지 못했습니다: %v", err))
			return
		}
		progress = 0
		resp, doErr = request(0)
	}
	if doErr != nil {
		if ctx.Err() != nil {
			a.finishDownload("다운로드를 취소했습니다.")
		} else {
			a.finishDownload(fmt.Sprintf("다운로드를 시작하지 못했습니다: %v", doErr))
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && !(progress > 0 && resp.StatusCode == http.StatusPartialContent) {
		a.finishDownload(fmt.Sprintf("다운로드할 수 없습니다 (HTTP %d). 다시 시도하세요.", resp.StatusCode))
		return
	}
	if progress > 0 && resp.StatusCode != http.StatusPartialContent {
		progress = 0 // restart when the host cannot resume
	}
	total := progress + resp.ContentLength
	if resp.ContentLength <= 0 {
		total = option.SizeBytes
	}
	if total < progress {
		total = progress
	}

	flag := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if progress > 0 {
		flag = os.O_WRONLY | os.O_CREATE | os.O_APPEND
	}
	out, err := os.OpenFile(part, flag, 0o644)
	if err != nil {
		a.finishDownload(fmt.Sprintf("파일을 열지 못했습니다: %v", err))
		return
	}

	buf := make([]byte, 256*1024)
	written := progress
	var lastInvalidate time.Time
	for {
		nn, readErr := resp.Body.Read(buf)
		if nn > 0 {
			if _, werr := out.Write(buf[:nn]); werr != nil {
				out.Close()
				a.finishDownload(fmt.Sprintf("파일에 쓰지 못했습니다: %v", werr))
				return
			}
			written += int64(nn)
			if time.Since(lastInvalidate) > 150*time.Millisecond {
				lastInvalidate = time.Now()
				a.Mu.Lock()
				a.Download = core.DownloadProgress{Downloaded: written, Total: total}
				a.Mu.Unlock()
				a.Invalidate()
			}
		}
		if ctx.Err() != nil {
			out.Close()
			os.Remove(part)
			a.Mu.Lock()
			a.Notice = "다운로드를 취소했습니다."
			a.Mu.Unlock()
			a.finishDownload("")
			return
		}
		if readErr != nil {
			closeErr := out.Close()
			if !errors.Is(readErr, io.EOF) {
				a.finishDownload(fmt.Sprintf("다운로드 중 오류: %v", readErr))
				return
			}
			if closeErr != nil {
				a.finishDownload(fmt.Sprintf("파일을 저장하지 못했습니다: %v", closeErr))
				return
			}
			break
		}
	}
	if option.SizeBytes > 0 && written != option.SizeBytes {
		if written > option.SizeBytes {
			os.Remove(part)
		}
		a.finishDownload(fmt.Sprintf("모델 파일 크기가 올바르지 않습니다 (%d / %d 바이트).", written, option.SizeBytes))
		return
	}
	if err := os.Rename(part, dest); err != nil {
		a.finishDownload(fmt.Sprintf("완성 파일을 옮기지 못했습니다: %v", err))
		return
	}
	if selectModel {
		mygo.RunOnMain(func() { a.useSetupModel(dest) })
	}
	a.refreshLocalModels()
	a.finishDownload("")
	if a.window() != nil {
		mygo.NewNotification(mygo.NotificationOptions{
			Title: "다운로드 완료",
			Body:  option.FileName(),
		}).Show()
	}
}

func (a *App) finishDownload(msg string) {
	a.Mu.Lock()
	a.DownloadID = ""
	a.Download = core.DownloadProgress{}
	a.downloadC = nil
	if msg != "" {
		a.Notice = msg
		a.Tab = tabModels
	}
	a.Mu.Unlock()
	a.Invalidate()
}

// CancelDownload cancels the running download; the .part file is removed.
func (a *App) CancelDownload() {
	a.Mu.Lock()
	cancel := a.downloadC
	a.Mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
