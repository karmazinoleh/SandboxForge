/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

type LifecycleSpec struct {

	// +kubebuilder:validation:XValidation:rule=duration(self) > duration('0s')
	// +kubebuilder:default="10m"
	Ttl metav1.Duration `json:"ttl"`
}

type RuntimeSpec struct {
	// +required
	// +kubebuilder:default="python"
	// +kubebuilder:validation:Enum=python;node;go
	Type string `json:"type"`

	// +optional
	// +kubebuilder:default="3.13"
	Version string `json:"version,omitempty"`
}

// AgentSandboxSpec defines the desired state of AgentSandbox
type AgentSandboxSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// +required
	Runtime RuntimeSpec `json:"runtime"`

	// +optional
	Lifecycle LifecycleSpec `json:"lifecycle,omitempty"`
}

// AgentSandboxStatus defines the observed state of AgentSandbox.
type AgentSandboxStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the AgentSandbox resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// AgentSandbox is the Schema for the agentsandboxes API
type AgentSandbox struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of AgentSandbox
	// +required
	Spec AgentSandboxSpec `json:"spec"`

	// status defines the observed state of AgentSandbox
	// +optional
	Status AgentSandboxStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// AgentSandboxList contains a list of AgentSandbox
type AgentSandboxList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []AgentSandbox `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &AgentSandbox{}, &AgentSandboxList{})
		return nil
	})
}
