//go:build !windows || !amd64

package fetch

// Hosts without a matching Windows bundle keep their existing publishers.
const (
	AppReleasesRepo     = "Nwflower/Reims-Go"
	RuntimeReleasesRepo = "reims-go/reims-vgpu"
)
