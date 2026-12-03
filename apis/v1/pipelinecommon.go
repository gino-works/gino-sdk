package v1

import (
	"strings"

	k8scorev1 "k8s.io/api/core/v1"
)

// DefaultPipelineWorkerSpecTargetsPerReplica is the default value (not stored on cr) for the
// targets per replica for a pipeline worker.
const DefaultPipelineWorkerSpecTargetsPerReplica int32 = 25

// Image is a container image reference; unset fields inherit from the enclosing level.
type Image struct { //nolint: recvcheck
	// Repository is the image repository to use.
	// +optional
	Repository string `json:"repository,omitempty"`
	// Tag is the image tag to use.
	// +optional
	Tag string `json:"tag,omitempty"`
	// Digest pins the image (sha256:...); when set it is used instead of Tag.
	// +kubebuilder:validation:Pattern=`^sha256:[a-f0-9]{64}$`
	// +optional
	Digest string `json:"digest,omitempty"`
	// PullPolicy is the image pull policy for the worker.
	// +kubebuilder:validation:Enum=IfNotPresent;Always;Never
	// +optional
	PullPolicy string `json:"pullPolicy,omitempty"`
}

// WorkerSpec holds common worker spec data -- image and resources for example.
type WorkerSpec struct { //nolint: recvcheck
	// Image is the override image to set on this worker, defaulted to whatever the controller was
	// deployed w/ for this otherwise.
	// +optional
	Image Image `json:"image,omitzero"`
	// Resources define standard k8s resources for the worker. This does not scale with the target
	// count, so set a low request (if at all), and a limit that aligns with your specified target
	// count.
	// +optional
	Resources k8scorev1.ResourceRequirements `json:"resources,omitzero"`
	// NodeSelector constrains the worker's pods to nodes with these labels.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// Tolerations let the worker's pods schedule onto matching tainted nodes.
	// +optional
	// +listType=atomic
	Tolerations []k8scorev1.Toleration `json:"tolerations,omitempty"`
	// TargetsPerReplica is how many targets one replica takes: the replica count is
	// ceil(targets / TargetsPerReplica). Collectors get their own targets sharded by the controller
	// based on the endpoints this pipeline targets -- Processing tier things are shared consumers
	// on the queue and this just drives replica count of those workers. Default value of 25 is
	// applied by the controller but not stored in the cr in order to not have the apiserver churn
	// if/when users apply an unset field here.
	// +kubebuilder:validation:Minimum=1
	// +optional
	TargetsPerReplica int32 `json:"targetsPerReplica,omitempty"`
}

// ResolvedTargetsPerReplica returns the resolved targets per replica for this workerspec.
func (s WorkerSpec) ResolvedTargetsPerReplica() int32 {
	if s.TargetsPerReplica == 0 {
		return DefaultPipelineWorkerSpecTargetsPerReplica
	}

	return s.TargetsPerReplica
}

// Merge returns i with every set field of over laid on top.
func (i Image) Merge(over Image) Image {
	if over.Repository != "" {
		i.Repository = over.Repository
	}

	if over.Tag != "" {
		i.Tag = over.Tag
	}

	if over.Digest != "" {
		i.Digest = over.Digest
	}

	if over.PullPolicy != "" {
		i.PullPolicy = over.PullPolicy
	}

	return i
}

// Ref renders the image reference to run: repository@digest when pinned, else repository:tag,
// else just the repository.
func (i Image) Ref() string {
	switch {
	case i.Digest != "":
		return i.Repository + "@" + i.Digest
	case i.Tag != "":
		return i.Repository + ":" + i.Tag
	default:
		return i.Repository
	}
}

// ParseImageRef splits a reference as Ref renders it -- "repo", "repo:tag" or "repo@digest" --
// into an Image. A ':' before the last '/' is a registry port, not a tag.
func ParseImageRef(ref string) Image {
	if repository, digest, ok := strings.Cut(ref, "@"); ok {
		return Image{Repository: repository, Digest: digest}
	}

	slash := strings.LastIndex(ref, "/")

	if colon := strings.LastIndex(ref, ":"); colon > slash {
		return Image{Repository: ref[:colon], Tag: ref[colon+1:]}
	}

	return Image{Repository: ref}
}

// WorkerLoggingSpec holds common worker logging configs.
type WorkerLoggingSpec struct {
	// LogLevel sets the logger level.
	// +kubebuilder:validation:Enum=error;warn;info;debug
	// +kubebuilder:default=warn
	// +optional
	LogLevel string `json:"logLevel,omitempty"`
	// LogDevMode enables the dev mode with pretty printing/colors.
	// +optional
	LogDevMode bool `json:"logDevMode,omitempty"`
	// LogRecorderMode enables the logger to record messages and emit them when an error is
	// encountered.
	// +optional
	LogRecorderMode bool `json:"logRecorderMode,omitempty"`
}

// WorkerAugments holds common augments (secrets/env/tbd) for workers.
type WorkerAugments struct {
	// Secrets are the names of secrets to mount on the worker, each at /secrets/<name>/<key>. A
	// name is a Secret in the manager namespace (where the worker runs) or, when there is none, one
	// replicated there from the manager's mount (--replicate-dir, typically a csi secrets mount),
	// so credentials need not be placed per pipeline. The pipeline's SecretsReplicated condition
	// says when one is neither.
	Secrets []string `json:"secrets,omitempty"`

	// ExtraEnv are extra env vars that will be mounted on the loader.
	ExtraEnv []EnvVar `json:"extraEnv,omitempty"`
}
