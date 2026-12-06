package v1

// CollectionSpec is the spec for a Collection resource.
type CollectionSpec struct {
	// Workers holds configurations for the workers in this CollectionSpec.
	Workers CollectionWorkers `json:"workers"`
	// Rollout determines how the worker deployments get rolled out -- either paced by a limiter
	// or immediately pushed as fast as the global limiter allows.
	// +kubebuilder:default=paced
	// +optional
	Rollout RolloutMode `json:"rollout,omitempty"`
}

// CollectionWorkers holds configuration data (including if the worker should be enabled) about
// the workers for this CollectionSpec.
type CollectionWorkers struct {
	TCP  TCPWorkerSpec  `json:"tcp"`
	Cli  CliWorkerSpec  `json:"cli"`
	HTTP HTTPWorkerSpec `json:"http"`
}

// TCPWorkerSpec defines configuration for tcp workers.
type TCPWorkerSpec struct {
	WorkerSpec        `json:",inline"`
	WorkerLoggingSpec `json:",inline"`
}

// CliWorkerSpec defines configuration for cli workers.
type CliWorkerSpec struct {
	WorkerSpec        `json:",inline"`
	WorkerLoggingSpec `json:",inline"`
}

// HTTPWorkerSpec defines configuration for http workers.
type HTTPWorkerSpec struct {
	WorkerSpec        `json:",inline"`
	WorkerLoggingSpec `json:",inline"`
}
