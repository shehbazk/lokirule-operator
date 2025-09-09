/*
Copyright 2025.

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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type LokiRuleSpec struct {
	// Groups is a list of rule groups
	// +kubebuilder:validation:MinItems=1
	Groups []RuleGroup `json:"groups"`
}

type RuleGroup struct {
	// Name of the group
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Rules in this group
	// +kubebuilder:validation:MinItems=1
	Rules []Rule `json:"rules"`
}

type Rule struct {
	// Name of the alert (optional, omit for recording rules)
	// +optional
	Alert string `json:"alert,omitempty"`

	// LogQL expression
	// +kubebuilder:validation:MinLength=1
	Expr string `json:"expr"`

	// How long the condition must be true before firing
	// e.g. "10m"
	// +optional
	For string `json:"for,omitempty"`

	// Extra labels for the alert
	// +optional
	Labels map[string]string `json:"labels,omitempty"`

	// Extra annotations for the alert
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// LokiRuleStatus defines the observed state of LokiRule
type LokiRuleStatus struct {
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// LokiRule is the Schema for the lokirules API
type LokiRule struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   LokiRuleSpec   `json:"spec,omitempty"`
	Status LokiRuleStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// LokiRuleList contains a list of LokiRule
type LokiRuleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []LokiRule `json:"items"`
}

func init() {
	SchemeBuilder.Register(&LokiRule{}, &LokiRuleList{})
}
