package version

import (
	"regexp"
	"runtime"
	"strings"

	"github.com/Nwflower/reims-go/internal/fetch"
)

const officialReleases = DefaultWebBase + "/" + DefaultReleasesRepo + "/releases"

var safeTag = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*$`)

func (s Source) platformTarget() string {
	if s.target != "" {
		return s.target
	}
	return runtime.GOOS + "-" + runtime.GOARCH
}

func (s Source) windowsFeed() bool {
	return s.platformTarget() == "windows-amd64" && strings.EqualFold(s.Repo, fetch.WindowsReleasesRepo)
}

// Release discovery is shared. Manual updates only expose canonical links,
// never arbitrary URLs supplied by a release feed.
func (s Source) selectAsset(info *UpdateInfo, best releaseCandidate) {
	target := s.platformTarget()
	windows := s.windowsFeed()
	const windowsReleases = DefaultWebBase + "/" + fetch.WindowsReleasesRepo + "/releases"
	if windows {
		if !safeTag.MatchString(best.rel.TagName) {
			return
		}
		info.PageURL = windowsReleases + "/tag/" + best.rel.TagName
	}
	if strings.HasPrefix(target, "darwin-") {
		info.PageURL = officialReleases
		if s.Repo != DefaultReleasesRepo || !safeTag.MatchString(best.rel.TagName) {
			return
		}
		info.PageURL += "/tag/" + best.rel.TagName
	}
	if !safeTag.MatchString(best.ver) {
		return
	}
	base := "reims-go-" + strings.ToLower(best.ver) + "-"
	for _, a := range best.rel.Assets {
		name := strings.ToLower(a.Name)
		digest := parseSHA256Digest(a.Digest)
		switch target {
		case "windows-amd64":
			if windows && (digest == "" || a.URL != windowsReleases+"/download/"+best.rel.TagName+"/"+a.Name) {
				continue
			}
			if name != base+"windows-amd64.exe" && (name != base+"windows-amd64.zip" || digest == "") {
				continue
			}
			if info.DownloadURL != "" && digest == "" {
				continue
			}
		case "darwin-arm64":
			if name != base+"darwin-arm64.zip" && name != base+"macos-arm64.zip" && name != base+"darwin-arm64.dmg" && name != base+"macos-arm64.dmg" {
				continue
			}
			if a.URL != officialReleases+"/download/"+best.rel.TagName+"/"+a.Name {
				continue
			}
		default:
			return
		}
		if a.URL == "" {
			continue
		}
		info.AssetName, info.AssetSize, info.AssetSHA256, info.DownloadURL = a.Name, a.Size, digest, a.URL
		// A desktop self-update keeps the installed runtime. Prefer the
		// executable so the offline bundle is never downloaded in its place.
		if windows {
			if strings.HasSuffix(name, ".exe") {
				return
			}
			continue
		}
		if strings.HasSuffix(name, ".zip") || target == "darwin-arm64" {
			return
		}
	}
}
