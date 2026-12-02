//go:build linux && !android

package daemon

import (
	coci "github.com/containerd/containerd/v2/pkg/oci"
	"github.com/moby/moby/v2/daemon/container"
)

func withAnnotations(c *container.Container) coci.SpecOpts {
	return coci.WithAnnotations(c.HostConfig.Annotations)
}
