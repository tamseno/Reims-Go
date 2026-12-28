package runtime

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Nwflower/reims-go/internal/config"
	"github.com/Nwflower/reims-go/internal/fetch"
)

func TestForkReleaseDiscoveryVerificationAndInstall(t *testing.T) {
	const repo = fetch.WindowsReleasesRepo
	const id = "abc123456"
	const tag = "runtime-" + id
	const sources = "reims-runtime-src-" + id + ".tar.zst"
	const prefix = "/" + repo + "/releases/download/" + tag + "/"
	archive := HostRuntimeArchiveName(id)
	if archive == "" {
		t.Skip("no portable runtime for this host")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, archive)
	manifest, err := json.Marshal(Manifest{
		SchemaVersion: 2, Commit: id, Platform: HostRuntimePlatform(), SourcePackage: sources,
		SHA256: map[string]string{testControlRel(): sha256Hex("ctl"), testQemuRel(): sha256Hex("qemu")},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeTestTarZst(t, file, []tarEntry{
		{name: "manifest.json", body: string(manifest)},
		{name: testControlRel(), body: "ctl", mode: 0o755},
		{name: testQemuRel(), body: "qemu", mode: 0o755},
	})
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/"+repo+"/releases", func(w http.ResponseWriter, r *http.Request) {
		rel := ghRelease{TagName: tag, Prerelease: true}
		for _, name := range []string{archive, sumsAsset, sources} {
			rel.Assets = append(rel.Assets, ghAsset{Name: name, URL: "http://" + r.Host + prefix + name})
		}
		if err := json.NewEncoder(w).Encode([]ghRelease{{TagName: "v1.0.0"}, rel}); err != nil {
			t.Error(err)
		}
	})
	mux.HandleFunc(prefix+sumsAsset, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", sha256Hex(string(data)), archive)
	})
	mux.HandleFunc(prefix+archive, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(data) })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected fallback %s", r.URL.Path)
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	src := Source{APIBase: srv.URL, WebBase: srv.URL, Repo: repo, Client: srv.Client()}
	stable, err := src.ListRemote(t.Context(), false)
	if err != nil || len(stable) != 0 {
		t.Fatalf("stable = %+v, error = %v", stable, err)
	}
	list, err := src.ListRemote(t.Context(), true)
	if err != nil || len(list) != 1 || list[0].Commit != id || list[0].Channel != ChannelAlpha {
		t.Fatalf("preview = %+v, error = %v", list, err)
	}
	cfg := &config.Config{DataRoot: t.TempDir()}
	remote := list[0]
	wrong := remote
	wrong.SumsURL = strings.Replace(remote.SumsURL, repo, upstreamRuntimeRepo, 1)
	if _, err := src.Download(t.Context(), wrong, DownloadsDir(cfg), nil); err == nil {
		t.Fatal("accepted checksums from another repository")
	}
	path, err := src.Download(t.Context(), remote, DownloadsDir(cfg), nil)
	if err != nil {
		t.Fatal(err)
	}
	wrong = remote
	wrong.Commit = "123456789"
	if _, err := installArchive(cfg, path, "", &wrong); err == nil || !strings.Contains(err.Error(), "selected release") {
		t.Fatalf("wrong manifest ID: %v", err)
	}
	if IsInstalled(cfg, id) {
		t.Fatal("mismatched manifest reached the runtime directory")
	}
	inst, err := src.InstallDownload(cfg, remote, path)
	if err != nil || inst == nil || inst.Commit != id {
		t.Fatalf("install = %+v, error = %v", inst, err)
	}
}

func TestForkUnavailableNeverContactsUpstream(t *testing.T) {
	fake := newFakeGitHub(t)
	src := fake.source()
	src.Repo = fetch.WindowsReleasesRepo
	if got, err := src.ListRemote(t.Context(), true); err == nil || len(got) != 0 {
		t.Fatalf("unavailable fork returned upstream packages: %+v, error = %v", got, err)
	}
}

func TestForkWebFallbackKeepsReleaseAndChecksumsTogether(t *testing.T) {
	const repo = fetch.WindowsReleasesRepo
	const tag = "runtime-abc123456"
	archive := HostRuntimeArchiveName("abc123456")
	if archive == "" {
		t.Skip("no portable runtime for this host")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/"+repo+"/releases", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})
	mux.HandleFunc("/"+repo+"/releases.atom", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<feed><entry><title>Runtime (alpha)</title><link href="http://%s/%s/releases/tag/%s"/></entry></feed>`, r.Host, repo, tag)
	})
	mux.HandleFunc("/"+repo+"/releases/expanded_assets/"+tag, func(w http.ResponseWriter, _ *http.Request) {
		for _, file := range []string{archive, "reims-runtime-src-abc123456.tar.zst", sumsAsset} {
			fmt.Fprintf(w, `<a href="/%s/releases/download/%s/%s">asset</a>`, repo, tag, file)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	src := Source{APIBase: srv.URL, WebBase: srv.URL, Repo: repo, Client: srv.Client()}
	releases, err := src.ListRemote(t.Context(), true)
	if err != nil || len(releases) != 1 || releases[0].Channel != ChannelAlpha {
		t.Fatalf("fallback = %+v, error = %v", releases, err)
	}
	r := releases[0]
	r.SourceURL = strings.Replace(r.SourceURL, tag, "runtime-abc123456-p1", 1)
	if src.matchesRelease(r) {
		t.Fatal("source archive from a different tag was accepted")
	}
}
