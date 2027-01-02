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

// runDownload installs one translation model.
func (a *App) runDownload(ctx context.Context, option core.ModelOption, url, dest, part string, selectModel bool) {
	report := func(written, total int64) {
		a.reportDownload(core.DownloadProgress{Downloaded: written, Total: total})
	}
	if err := downloadFile(ctx, url, dest, part, option.SizeBytes, report); err != nil {
		a.failDownload(err)
		return
	}
	if selectModel {
		mygo.RunOnMain(func() { a.useSetupModel(dest) })
	}
	a.refreshLocalModels()
	a.finishDownload("")
	a.notifyDownloaded(option.FileName())
}

// StartOCRDownload downloads the files of the text recognition model that
// are not there yet, as one download.
func (a *App) StartOCRDownload() {
	a.Mu.Lock()
	if a.DownloadID != "" {
		a.Mu.Unlock()
		return
	}
	model := core.LocalOCRModel
	a.DownloadID = model.ID
	a.Download = core.DownloadProgress{Total: model.SizeBytes()}
	ctx, cancel := context.WithCancel(context.Background())
	a.downloadC = cancel
	base := a.settings.DownloadBase
	a.Mu.Unlock()
	a.Invalidate()

	go func() {
		defer cancel()
		a.runOCRDownload(ctx, model, base)
	}()
}

func (a *App) runOCRDownload(ctx context.Context, model core.OCRModel, base string) {
	dir := a.paths.OCRModelsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.finishDownload(fmt.Sprintf("모델 폴더를 만들지 못했습니다: %v", err))
		return
	}
	done := int64(0)
	for _, file := range model.Files() {
		if !file.Installed(dir) {
			dest := filepath.Join(dir, file.Name)
			report := func(written, _ int64) {
				a.reportDownload(core.DownloadProgress{Downloaded: done + written, Total: model.SizeBytes()})
			}
			if err := downloadFile(ctx, model.DownloadURL(base, file), dest, core.PartPath(dest), file.SizeBytes, report); err != nil {
				a.failDownload(err)
				return
			}
		}
		done += file.SizeBytes
	}
	a.refreshLocalModels()
	// Installing the model is the cue to read with it; otherwise the saved
	// Windows default would keep winning on Windows.
	a.onMain(func() { a.useLocalOCR() })
	a.finishDownload("")
	a.notifyDownloaded(model.Name)
}

func (a *App) reportDownload(progress core.DownloadProgress) {
	a.Mu.Lock()
	a.Download = progress
	a.Mu.Unlock()
	a.Invalidate()
}

func (a *App) notifyDownloaded(name string) {
	if a.window() != nil {
		mygo.NewNotification(mygo.NotificationOptions{
			Title: "다운로드 완료",
			Body:  name,
		}).Show()
	}
}

// errDownloadStopped is a cancellation while the file was arriving; the
// partial file is gone and the user stays on the current tab.
var errDownloadStopped = errors.New("다운로드를 취소했습니다.")

func (a *App) failDownload(err error) {
	if errors.Is(err, errDownloadStopped) {
		a.Mu.Lock()
		a.Notice = err.Error()
		a.Mu.Unlock()
		a.finishDownload("")
		return
	}
	a.finishDownload(err.Error())
}

// downloadFile streams url into dest, resuming from the .part file when
// present. size is the expected size, 0 when unknown. The errors are messages
// for the user.
func downloadFile(ctx context.Context, url, dest, part string, size int64, report func(written, total int64)) error {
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
		(resp.StatusCode == http.StatusPartialContent && !core.ValidModelContentRange(resp.Header.Get("Content-Range"), progress, size, resp.ContentLength))) {
		resp.Body.Close()
		if err := os.Remove(part); err != nil {
			return fmt.Errorf("이어받기 파일을 지우지 못했습니다: %v", err)
		}
		progress = 0
		resp, doErr = request(0)
	}
	if doErr != nil {
		if ctx.Err() != nil {
			return errors.New("다운로드를 취소했습니다.")
		}
		return fmt.Errorf("다운로드를 시작하지 못했습니다: %v", doErr)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && !(progress > 0 && resp.StatusCode == http.StatusPartialContent) {
		return fmt.Errorf("다운로드할 수 없습니다 (HTTP %d). 다시 시도하세요.", resp.StatusCode)
	}
	if progress > 0 && resp.StatusCode != http.StatusPartialContent {
		progress = 0 // restart when the host cannot resume
	}
	total := progress + resp.ContentLength
	if resp.ContentLength <= 0 {
		total = size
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
		return fmt.Errorf("파일을 열지 못했습니다: %v", err)
	}

	buf := make([]byte, 256*1024)
	written := progress
	var lastReport time.Time
	for {
		nn, readErr := resp.Body.Read(buf)
		if nn > 0 {
			if _, werr := out.Write(buf[:nn]); werr != nil {
				out.Close()
				return fmt.Errorf("파일에 쓰지 못했습니다: %v", werr)
			}
			written += int64(nn)
			if time.Since(lastReport) > 150*time.Millisecond {
				lastReport = time.Now()
				report(written, total)
			}
		}
		if ctx.Err() != nil {
			out.Close()
			os.Remove(part)
			return errDownloadStopped
		}
		if readErr != nil {
			closeErr := out.Close()
			if !errors.Is(readErr, io.EOF) {
				return fmt.Errorf("다운로드 중 오류: %v", readErr)
			}
			if closeErr != nil {
				return fmt.Errorf("파일을 저장하지 못했습니다: %v", closeErr)
			}
			break
		}
	}
	if size > 0 && written != size {
		if written > size {
			os.Remove(part)
		}
		return fmt.Errorf("모델 파일 크기가 올바르지 않습니다 (%d / %d 바이트).", written, size)
	}
	if err := os.Rename(part, dest); err != nil {
		return fmt.Errorf("완성 파일을 옮기지 못했습니다: %v", err)
	}
	return nil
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
