package core

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	updateExe      = "mygo-translator.exe"
	updateRepoPath = "/ara-hwang/mygo-translator"
	updateGitHub   = "https://github.com" + updateRepoPath
	updateAPI      = "https://api.github.com/repos" + updateRepoPath + "/releases/latest"
	maxUpdateSize  = 256 << 20
)

type UpdateAsset struct {
	name   string
	size   int64
	digest string
}

type AppRelease struct {
	Tag    string
	assets map[string]UpdateAsset
}

func (r AppRelease) Asset(installed bool) (UpdateAsset, error) {
	name := updateAssetName(r.Tag, installed)
	if asset, ok := r.assets[name]; ok {
		return asset, nil
	}
	return UpdateAsset{}, fmt.Errorf("missing release asset: %s", name)
}

func updateAssetName(tag string, installed bool) string {
	if installed {
		return "mygo-translator-" + strings.TrimPrefix(tag, "v") + "-windows-x64-setup.exe"
	}
	return "mygo-translator-" + tag + "-windows-x64.zip"
}

var updateVersionPattern = regexp.MustCompile(`^v?([0-9]+)\.([0-9]+)\.([0-9]+)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

func updateVersionParts(version string) []string {
	parts := updateVersionPattern.FindStringSubmatch(version)
	if parts != nil {
		for id := range strings.SplitSeq(parts[4], ".") {
			if len(id) > 1 && id[0] == '0' && numericUpdateID(id) {
				return nil
			}
		}
	}
	return parts
}

func numericUpdateID(id string) bool {
	return strings.Trim(id, "0123456789") == ""
}

func compareUpdateNumber(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

func IsNewerVersion(latest, current string) (bool, error) {
	a, b := updateVersionParts(latest), updateVersionParts(current)
	if a == nil || b == nil {
		return false, fmt.Errorf("invalid update version: %q or %q", latest, current)
	}
	for i := 1; i <= 3; i++ {
		if cmp := compareUpdateNumber(a[i], b[i]); cmp != 0 {
			return cmp > 0, nil
		}
	}
	if a[4] == "" || b[4] == "" {
		return a[4] == "" && b[4] != "", nil
	}
	as, bs := strings.Split(a[4], "."), strings.Split(b[4], ".")
	for i := 0; i < min(len(as), len(bs)); i++ {
		x, y := as[i], bs[i]
		if x == y {
			continue
		}
		xn, yn := numericUpdateID(x), numericUpdateID(y)
		switch {
		case xn && yn:
			return compareUpdateNumber(x, y) > 0, nil
		case xn != yn:
			return yn, nil
		default:
			return x > y, nil
		}
	}
	return len(as) > len(bs), nil
}

func CheckAppRelease(ctx context.Context) (AppRelease, error) {
	return checkAppRelease(ctx, &http.Client{Timeout: 12 * time.Second}, updateAPI, updateGitHub)
}

func checkAppRelease(ctx context.Context, client *http.Client, api, repo string) (AppRelease, error) {
	release, apiErr := fetchAPIRelease(ctx, client, api)
	if apiErr == nil {
		return release, nil
	}
	release, err := fetchWebRelease(ctx, client, repo)
	if err != nil {
		return AppRelease{}, errors.Join(apiErr, err)
	}
	return release, nil
}

func updateGET(ctx context.Context, client *http.Client, link string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mygo-translator/"+Version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("update request: %s", resp.Status)
	}
	return resp, nil
}

func newAppRelease(tag string) (AppRelease, error) {
	if !strings.HasPrefix(tag, "v") || updateVersionParts(tag) == nil {
		return AppRelease{}, fmt.Errorf("invalid release tag: %q", tag)
	}
	return AppRelease{Tag: tag, assets: make(map[string]UpdateAsset)}, nil
}

func fetchAPIRelease(ctx context.Context, client *http.Client, api string) (AppRelease, error) {
	resp, err := updateGET(ctx, client, api)
	if err != nil {
		return AppRelease{}, err
	}
	defer resp.Body.Close()
	var data struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&data); err != nil {
		return AppRelease{}, err
	}
	release, err := newAppRelease(data.Tag)
	if err != nil {
		return AppRelease{}, err
	}
	for _, asset := range data.Assets {
		if asset.Name == updateAssetName(data.Tag, true) || asset.Name == updateAssetName(data.Tag, false) {
			release.assets[asset.Name] = UpdateAsset{asset.Name, asset.Size, asset.Digest}
		}
	}
	return release, nil
}

func fetchWebRelease(ctx context.Context, client *http.Client, repo string) (AppRelease, error) {
	resp, err := updateGET(ctx, client, repo+"/releases/latest")
	if err != nil {
		return AppRelease{}, err
	}
	resp.Body.Close()
	prefix := repo + "/releases/tag/"
	tag, ok := strings.CutPrefix(resp.Request.URL.Scheme+"://"+resp.Request.URL.Host+resp.Request.URL.Path, prefix)
	if !ok {
		return AppRelease{}, errors.New("latest release did not redirect to a tag")
	}
	release, err := newAppRelease(tag)
	if err != nil {
		return AppRelease{}, err
	}
	resp, err = updateGET(ctx, client, repo+"/releases/expanded_assets/"+url.PathEscape(tag))
	if err != nil {
		return AppRelease{}, err
	}
	defer resp.Body.Close()
	page, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return AppRelease{}, err
	}
	for _, installed := range []bool{false, true} {
		name := updateAssetName(tag, installed)
		href := resp.Request.URL.ResolveReference(&url.URL{Path: "../download/" + tag + "/" + name}).EscapedPath()
		if strings.Contains(string(page), `href="`+href+`"`) {
			release.assets[name] = UpdateAsset{name: name}
		}
	}
	return release, nil
}

type PreparedAppUpdate struct {
	Path   string
	SHA256 [sha256.Size]byte
}

func PrepareAppUpdate(ctx context.Context, release AppRelease, exe string, installed bool, progress func(int64, int64)) (PreparedAppUpdate, func(), error) {
	asset, err := release.Asset(installed)
	if err != nil {
		return PreparedAppUpdate{}, nil, err
	}
	dir, err := os.MkdirTemp("", "mygo-update-")
	if err != nil {
		return PreparedAppUpdate{}, nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	keep := false
	defer func() {
		if !keep {
			cleanup()
		}
	}()
	file := filepath.Join(dir, asset.name)
	out, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return PreparedAppUpdate{}, nil, err
	}
	client := &http.Client{
		Timeout: 10 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			host := req.URL.Host
			if len(via) >= 10 || req.URL.Scheme != "https" ||
				(host != "github.com" && host != "release-assets.githubusercontent.com" && host != "objects.githubusercontent.com") {
				return errors.New("unexpected update download redirect")
			}
			return nil
		},
	}
	link := updateGitHub + "/releases/download/" + url.PathEscape(release.Tag) + "/" + url.PathEscape(asset.name)
	checksum, err := downloadUpdate(ctx, client, link, asset, out, progress)
	if err := errors.Join(err, out.Close()); err != nil {
		return PreparedAppUpdate{}, nil, err
	}
	if installed {
		keep = true
		return PreparedAppUpdate{Path: file, SHA256: checksum}, cleanup, nil
	}
	staged, err := stagePortableUpdate(file, exe)
	if err != nil {
		return PreparedAppUpdate{}, nil, err
	}
	return PreparedAppUpdate{Path: staged}, func() { os.Remove(staged) }, nil
}

func downloadUpdate(ctx context.Context, client *http.Client, link string, asset UpdateAsset, dest io.Writer, progress func(int64, int64)) (checksum [sha256.Size]byte, err error) {
	resp, err := updateGET(ctx, client, link)
	if err != nil {
		return checksum, err
	}
	defer resp.Body.Close()
	total := asset.size
	if total == 0 {
		total = resp.ContentLength
	}
	if total > maxUpdateSize {
		return checksum, errors.New("update download is too large")
	}
	hash := sha256.New()
	out := io.MultiWriter(dest, hash)
	var done int64
	body := io.LimitReader(resp.Body, maxUpdateSize+1)
	buf := make([]byte, 128<<10)
	progress(0, total)
	for {
		n, readErr := body.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				return checksum, err
			}
			done += int64(n)
			progress(done, total)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return checksum, readErr
		}
	}
	if done == 0 || done > maxUpdateSize || (total > 0 && total != done) {
		return checksum, errors.New("invalid update download size")
	}
	hash.Sum(checksum[:0])
	if asset.digest != "" && asset.digest != "sha256:"+hex.EncodeToString(checksum[:]) {
		return checksum, errors.New("update checksum mismatch")
	}
	return checksum, nil
}

func stagePortableUpdate(archive, target string) (string, error) {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return "", err
	}
	defer z.Close()
	var binary *zip.File
	for _, f := range z.File {
		if path.Base(f.Name) != updateExe {
			continue
		}
		if f.Name != updateExe || !f.Mode().IsRegular() || f.UncompressedSize64 > maxUpdateSize || binary != nil {
			return "", errors.New("invalid executable entry in portable update")
		}
		binary = f
	}
	if binary == nil {
		return "", errors.New("executable missing from portable update")
	}
	in, err := binary.Open()
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(target), ".mygo-update-*.exe")
	if err != nil {
		return "", err
	}
	n, copyErr := io.Copy(out, io.LimitReader(in, maxUpdateSize+1))
	if err := errors.Join(copyErr, out.Close()); err != nil {
		os.Remove(out.Name())
		return "", err
	}
	if n == 0 || uint64(n) != binary.UncompressedSize64 {
		os.Remove(out.Name())
		return "", errors.New("invalid portable executable size")
	}
	return out.Name(), nil
}
