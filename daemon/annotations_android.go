package daemon

import (
	"maps"
	"strings"

	coci "github.com/containerd/containerd/v2/pkg/oci"
	"github.com/moby/moby/v2/daemon/container"
)

const rosettaAnnotationPrefix = "dev.rosetta."

func withAnnotations(c *container.Container) coci.SpecOpts {
	merged := make(map[string]string, len(c.HostConfig.Annotations))
	if c.Config != nil {
		for k, v := range c.Config.Labels {
			if strings.HasPrefix(k, rosettaAnnotationPrefix) {
				merged[k] = v
			}
		}
	}
	maps.Copy(merged, c.HostConfig.Annotations)
	return coci.WithAnnotations(merged)
}
