package version

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Nwflower/reims-go/internal/fetch"
)

func TestDesktopReleaseSourceIsHostSpecific(t *testing.T) {
	t.Setenv("REIMS_GO_RELEASES_REPO", "")
	t.Setenv("REIMS_GO_RUNTIME_RELEASES_REPO", "other/runtime")
	src := DefaultSource()
	want := "Nwflower/Reims-Go"
	if src.platformTarget() == "windows-amd64" {
		want = "tamseno/Reims-Go"
	}
	if src.Repo != want {
		t.Fatalf("desktop publisher = %q, want %q", src.Repo, want)
	}
}

func TestWindowsPreviewOffersOnlyItsOwnVerifiedExecutable(t *testing.T) {
	const repo = fetch.WindowsReleasesRepo
	const tag = "v1.2.3-alpha.1"
	const name = "reims-go-" + tag + "-windows-amd64.exe"
	const zip = "reims-go-" + tag + "-windows-amd64.zip"
	const root = DefaultWebBase + "/" + repo + "/releases"
	const download = root + "/download/" + tag + "/" + name
	hash := strings.Repeat("a", 64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/"+repo+"/releases" {
			t.Errorf("unexpected release request %s", r.URL.Path)
		}
		badName := "reims-go-v1.2.3-alpha.2-windows-amd64.exe"
		releases := []ghRelease{
			{TagName: "runtime-abc1234", Prerelease: true},
			{TagName: "v1.2.3-alpha.2", Prerelease: true, Assets: []ghAsset{
				{Name: badName, URL: "https://github.com/Nwflower/Reims-Go/releases/download/v1.2.3-alpha.2/" + badName, Digest: "sha256:" + hash},
				{Name: badName, URL: root + "/download/v1.2.3-alpha.2/" + badName},
			}},
			{TagName: tag, Prerelease: true, HTMLURL: "https://example.invalid/", Assets: []ghAsset{
				{Name: zip, URL: root + "/download/" + tag + "/" + zip, Digest: "sha256:" + hash},
				{Name: name, URL: download, Digest: "sha256:" + hash},
			}},
		}
		if err := json.NewEncoder(w).Encode(releases); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	s := Source{target: "windows-amd64", APIBase: srv.URL, Repo: repo, Client: srv.Client()}
	info, err := s.CheckUpdate(t.Context(), "v1.2.2", ChannelAlpha)
	if err != nil || !info.HasUpdate || info.Latest != tag || info.DownloadURL != download || info.AssetSHA256 != hash || info.PageURL != root+"/tag/"+tag {
		t.Fatalf("preview = %+v, error = %v", info, err)
	}
	info, err = s.CheckUpdate(t.Context(), "v1.2.2", ChannelStable)
	if err != nil || info.HasUpdate || info.DownloadURL != "" {
		t.Fatalf("stable offered a preview: %+v, error = %v", info, err)
	}
}
