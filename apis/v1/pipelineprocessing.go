package v1

// ProcessingSpec holds configuration data for the processing tiers.
type ProcessingSpec struct {
	Transform TransformSpec `json:"transform"`
	Enrich    EnrichSpec    `json:"enrich"`
	Load      LoadSpec      `json:"load"`
}

// TransformSpec holds configuration data for the transformation tier.
type TransformSpec struct {
	WorkerSpec        `json:",inline"`
	WorkerLoggingSpec `json:",inline"`
	WorkerAugments    `json:",inline"`
}

// EnrichSpec holds configuration data for the enrichment tier.
type EnrichSpec struct {
	WorkerSpec        `json:",inline"`
	WorkerLoggingSpec `json:",inline"`
	WorkerAugments    `json:",inline"`
}

// LoadSpec holds configuration data for the loading tier.
type LoadSpec struct {
	WorkerSpec        `json:",inline"`
	WorkerLoggingSpec `json:",inline"`
	WorkerAugments    `json:",inline"`
}

// EnvVar is a simplified env var to use with gino workers.
type EnvVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
