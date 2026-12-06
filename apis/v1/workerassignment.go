package v1

import (
	apimachineryapismetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// IndexWorkerAssignmentSecret is the index field for looking up what secrets are mapped to what
// workeraissgnment objects.
const IndexWorkerAssignmentSecret = ".spec.endpoints[*].credentials, distinct" //nolint: gosec

// WorkerAssignment is maybe the most important gino crd -- it defines how and where workers get
// placed -- the workers being the *thing* that does the collection of data, ingesting it into the
// gino pipeline.
// Short name gwa -> "gino worker assignment".
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path="workerassignments"
// +kubebuilder:resource:shortName=gwa
type WorkerAssignment struct {
	apimachineryapismetav1.TypeMeta   `json:",inline"`
	apimachineryapismetav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   WorkerAssignmentSpec   `json:"spec"`
	Status WorkerAssignmentStatus `json:"status,omitzero"`
}

// WorkerAssignmentList is the list type for WorkerAssignments.
// +kubebuilder:object:root=true
type WorkerAssignmentList struct {
	apimachineryapismetav1.TypeMeta `json:",inline"`
	apimachineryapismetav1.ListMeta `json:"metadata,omitempty"`

	Items []WorkerAssignment `json:"items"`
}

// WorkerAssignmentSpec holds assignment data.
type WorkerAssignmentSpec struct {
	// Pipeline is the name of the pipeline this assignment is a child of.
	Pipeline string `json:"pipeline"`
	// Cluster is the name of the cluster this assignment runs in.
	Cluster string `json:"cluster"`
	// Kind is the kind of the collector this worker will realize.
	Kind CollectorKind `json:"kind"`
	// Shard is this assignment's index among the assignments for the same pipeline/cluster/kind in
	// this namespace. It is how placement stays sticky across reconciles: endpoints already on a
	// shard stay there. Always 0 when targetsPerReplica is 1 (one assignment per endpoint).
	// +optional
	Shard int32 `json:"shard,omitempty"`
	// WorkerSpec holds image/resource spec information for this worker; unset is the controller's
	// defaults.
	// +optional
	WorkerSpec WorkerSpec `json:"workerSpec,omitzero"`
	// Logging holds the logging configuration for this worker.
	// +optional
	Logging WorkerLoggingSpec `json:"logging,omitzero"`
	// InputSets are the resolved inputs for this kind, keyed by Platform name. Every endpoint on
	// a platform collects the same inputs, so they are stored once and referenced.
	InputSets map[string][]AssignedInput `json:"inputSets"`
	// Endpoints hold the endpoint info required for the worker to work.
	// +listType=atomic
	// +kubebuilder:validation:MinItems=1
	Endpoints []WorkerAssignmentEndpoint `json:"endpoints"`
	// Rollout determines how the worker deployments get rolled out -- either paced by a limiter
	// or immediately pushed as fast as the global limiter allows.
	// +kubebuilder:default=paced
	// +optional
	Rollout RolloutMode `json:"rollout,omitempty"`
}

// WorkerAssignmentEndpoint is a single endpoint this worker works for, including the info about the
// endpoint needed to do the work. This is the final/resolved content that also rides along with all
// messages related to this endpoint (such that downstream workers have "full" information about
// the endpoint).
type WorkerAssignmentEndpoint struct {
	// Name is the endpoint name.
	Name string `json:"name"`
	// Namespace is the namespace the endpoint lives in.
	Namespace string `json:"namespace"`
	// Location is the resolved (final) location of the endpoint (if set).
	// +optional
	Location string `json:"location,omitempty"`
	// LocationType is the resolved location type (if set).
	// +optional
	LocationType string `json:"locationType,omitempty"`
	// Cluster is the cluster that collects the endpoint: where its collection (sessions, probes)
	// originates from -- e.g. the source of a latency measurement.
	// +optional
	Cluster string `json:"cluster,omitempty"`
	// Host is the host to connect to for this endpoint.
	Host string `json:"host"`
	// Vendor, Platform and Profile are the endpoint's resolved identity. They ride on every
	// collected message as metadata; the Platform CR that applies is InputSet.
	Vendor   string `json:"vendor,omitempty"`
	Platform string `json:"platform,omitempty"`
	Profile  string `json:"profile,omitempty"`
	// PlatformName is the key into spec.inputSets -- the matched Platform's name.
	PlatformName string `json:"platformName"`
	// CliDefinition is the matched Platform's cli.definition: the cli driver definition the
	// collector connects with. Empty is the collector's own pick for Vendor/Platform.
	// +optional
	CliDefinition string `json:"cliDefinition,omitzero"`
	// Credentials names the Secret in the endpoint's (and so the worker's) namespace holding this
	// endpoint's credentials for this kind; empty when none were resolved, in which case the
	// plugin's Open gets no credentials.
	Credentials string            `json:"credentials,omitempty"`
	Tags        map[string]string `json:"tags,omitempty"`
	// InterfaceTags are the resolved interface classification rules, evaluated by the enricher
	// against the interfaces it sees; they ride on collected messages like Tags.
	// +listType=atomic
	// +optional
	InterfaceTags []InterfaceTag `json:"interfaceTags,omitempty"`
}

// WorkerAssignmentStatus is the status for a WorkerAssignment resource.
type WorkerAssignmentStatus struct {
	// Conditions: Ready (from whichever realizer runs it, core or remote).
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []apimachineryapismetav1.Condition `json:"conditions,omitempty"`

	// Relay is set by core for assignments that run on a remote cluster.
	// +optional
	Relay *WorkerAssignmentRelayStatus `json:"relay,omitempty"`
}

// WorkerAssignmentRelayStatus is how far along the relay is for a remote assignment.
type WorkerAssignmentRelayStatus struct {
	// PublishedRevision is the resourceVersion core last published.
	PublishedRevision string `json:"publishedRevision,omitempty"`
	// AppliedRevision is the revision the remote last reported holding; equal to
	// PublishedRevision when the remote is caught up.
	// +optional
	AppliedRevision string `json:"appliedRevision,omitempty"`
	// LastReported is when the remote last said anything about this assignment.
	// +optional
	LastReported *apimachineryapismetav1.Time `json:"lastReported,omitempty"`
}
