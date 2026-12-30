package v1

import (
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CDPipelineSpec defines the desired state of CDPipeline.
type CDPipelineSpec struct {
	// +kubebuilder:validation:MinLength=2

	// Name of CD pipeline
	Name string `json:"name"`

	// Description of CD pipeline.
	// +optional
	// +kubebuilder:example="This is a CD pipeline for deploying applications"
	Description string `json:"description,omitempty"`

	// Type of workload to be deployed, e.g., container, custom.
	// +kubebuilder:default="container"
	DeploymentType string `json:"deploymentType"`

	// +kubebuilder:validation:MinItems=1

	// A list of docker streams
	InputDockerStreams []string `json:"inputDockerStreams"`

	// +kubebuilder:validation:MinItems=1

	// A list of applications included in CDPipeline.
	Applications []string `json:"applications"`

	// A list of applications which will promote after successful release.
	// +nullable
	// +optional
	ApplicationsToPromote []string `json:"applicationsToPromote"`
}

type ActionType string

const (
	AcceptCDStageRegistration          ActionType = "accept_cd_stage_registration"
	SetupInitialStructureForCDPipeline ActionType = "setup_initial_structure"
)

// Result describes how action were performed.
// Once action ended, we record a result of this action.
// +kubebuilder:validation:Enum=success;error
type Result string

const (
	// Success result of operation.
	Success Result = "success"

	// Error result point to unsuccessful operation.
	Error Result = "error"
)

// CDPipelineStatus defines the observed state of CDPipeline.
type CDPipelineStatus struct {
	// This flag indicates neither CDPipeline are initialized and ready to work. Defaults to false.
	Available bool `json:"available"`

	// Information when the last time the action were performed.
	LastTimeUpdated metaV1.Time `json:"last_time_updated"`

	// Specifies a current status of CDPipeline.
	Status string `json:"status"`

	// Name of user who made a last change.
	Username string `json:"username"`

	// The last Action was performed.
	Action ActionType `json:"action"`

	// A result of an action which were performed.
	// - "success": action where performed successfully;
	// - "error": error has occurred;
	Result Result `json:"result"`

	// Detailed information regarding action result
	// which were performed
	// +optional
	DetailedMessage string `json:"detailed_message,omitempty"`

	// Specifies a current state of CDPipeline.
	Value string `json:"value"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Available",type="string",JSONPath=".status.available",description="This flag indicates neither CDPipeline are initialized and ready to work"
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.status",description="Specifies a current status of CDPipeline"
// +kubebuilder:validation:XValidation:rule="oldSelf.hasValue() || (size(self.metadata.name) <= 60 && self.metadata.name.matches('^[a-z0-9]([-a-z0-9]*[a-z0-9])?$'))",message="metadata.name must be a DNS label of at most 60 characters: lowercase letters, digits and '-', starting and ending with a letter or digit",optionalOldSelf=true
// +kubebuilder:validation:XValidation:rule="(has(self.spec) && self.spec.name == self.metadata.name) || (oldSelf.hasValue() && has(self.spec) && has(oldSelf.value().spec) && oldSelf.value().spec.name == self.spec.name)",message="spec.name must be equal to metadata.name",fieldPath=".spec.name",optionalOldSelf=true

// CDPipeline is the Schema for the cdpipelines API.
type CDPipeline struct {
	metaV1.TypeMeta   `json:",inline"`
	metaV1.ObjectMeta `json:"metadata,omitempty"`

	Spec   CDPipelineSpec   `json:"spec,omitempty"`
	Status CDPipelineStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// CDPipelineList contains a list of CDPipeline.
type CDPipelineList struct {
	metaV1.TypeMeta `json:",inline"`
	metaV1.ListMeta `json:"metadata,omitempty"`

	Items []CDPipeline `json:"items"`
}

func init() {
	SchemeBuilder.Register(addKnownTypes(&CDPipeline{}, &CDPipelineList{}))
}
