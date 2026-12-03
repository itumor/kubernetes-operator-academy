// Merge these declarations into the generated api/v1alpha1/webapp_types.go.
package v1alpha1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type WebAppSpec struct {
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=12
	Replicas int32 `json:"replicas"`
	// +kubebuilder:validation:MinLength=1
	Image string `json:"image"`
}

type WebAppStatus struct {
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	ReadyReplicas      int32 `json:"readyReplicas,omitempty"`
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}
