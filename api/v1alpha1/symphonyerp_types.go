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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// SymphonyErpSpec defines the desired state of SymphonyErp
type SymphonyErpSpec struct {
	// ERPNext configuration fields
	SiteName           string `json:"siteName"`
	ErpNextVersion     string `json:"erpNextVersion"`
	ErpNextImage       string `json:"erpNextImage"`
	AdminPassword      string `json:"adminPassword"`
	DBHost             string `json:"dbHost"`
	DBPort             string `json:"dbPort"`
	DBUser             string `json:"dbUser"`
	DBPassword         string `json:"dbPassword"`
	DBName             string `json:"dbName"`
	DBConnectionString string `json:"dbConnectionString,omitempty"`
	NginxImage         string `json:"nginxImage"`
}

// SymphonyErpStatus defines the observed state of SymphonyErp.
type SymphonyErpStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the SymphonyErp resource.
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

// SymphonyErp is the Schema for the symphonyerps API
type SymphonyErp struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              SymphonyErpSpec   `json:"spec,omitempty"`
	Status            SymphonyErpStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// SymphonyErpList contains a list of SymphonyErp
type SymphonyErpList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SymphonyErp `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SymphonyErp{}, &SymphonyErpList{})
}
