package daemon

import (
	"maps"

	coci "github.com/containerd/containerd/v2/pkg/oci"
	"github.com/moby/moby/v2/daemon/container"
)

var annotationLabelFilter func(key string) bool

// SetAnnotationLabelFilter sets the predicate selecting container labels
// forwarded into OCI spec annotations on Android. It must be called before the
// daemon starts. Explicit HostConfig.Annotations always take precedence.
func SetAnnotationLabelFilter(fn func(key string) bool) {
	annotationLabelFilter = fn
}

func withAnnotations(c *container.Container) coci.SpecOpts {
	if annotationLabelFilter == nil || c.Config == nil || len(c.Config.Labels) == 0 {
		return coci.WithAnnotations(c.HostConfig.Annotations)
	}
	merged := make(map[string]string, len(c.HostConfig.Annotations))
	for k, v := range c.Config.Labels {
		if annotationLabelFilter(k) {
			merged[k] = v
		}
	}
	if len(merged) == 0 {
		return coci.WithAnnotations(c.HostConfig.Annotations)
	}
	maps.Copy(merged, c.HostConfig.Annotations)
	return coci.WithAnnotations(merged)
}
