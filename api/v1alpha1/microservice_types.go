package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// MicroserviceSpec defines the desired state of a Microservice
type MicroserviceSpec struct {
	// Image is the container image to deploy
	Image string `json:"image"`

	// Port is the container port the service listens on
	Port int32 `json:"port,omitempty"`

	// Replicas is the desired number of pod replicas
	// +kubebuilder:default=3
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=20
	Replicas int32 `json:"replicas,omitempty"`

	// Resources defines CPU/memory requests and limits
	Resources ResourceSpec `json:"resources,omitempty"`

	// Autoscaling enables HPA with the given thresholds
	Autoscaling *AutoscalingSpec `json:"autoscaling,omitempty"`

	// Health defines the health check configuration
	Health HealthSpec `json:"health,omitempty"`

	// Monitoring enables Prometheus scraping
	// +kubebuilder:default=true
	Monitoring bool `json:"monitoring,omitempty"`

	// Ingress configures external access
	Ingress *IngressSpec `json:"ingress,omitempty"`
}

type ResourceSpec struct {
	// +kubebuilder:default="100m"
	CPURequest string `json:"cpuRequest,omitempty"`
	// +kubebuilder:default="500m"
	CPULimit string `json:"cpuLimit,omitempty"`
	// +kubebuilder:default="128Mi"
	MemoryRequest string `json:"memoryRequest,omitempty"`
	// +kubebuilder:default="512Mi"
	MemoryLimit string `json:"memoryLimit,omitempty"`
}

type AutoscalingSpec struct {
	// +kubebuilder:default=10
	MaxReplicas int32 `json:"maxReplicas,omitempty"`
	// +kubebuilder:default=70
	TargetCPU int32 `json:"targetCPU,omitempty"`
}

type HealthSpec struct {
	// +kubebuilder:default="/api/health"
	Path string `json:"path,omitempty"`
	// +kubebuilder:default=10
	PeriodSeconds int32 `json:"periodSeconds,omitempty"`
}

type IngressSpec struct {
	Host string `json:"host"`
	// +kubebuilder:default=false
	TLS bool `json:"tls,omitempty"`
}

// MicroserviceStatus defines the observed state of a Microservice
type MicroserviceStatus struct {
	// ReadyReplicas is the number of pods that are ready
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// AvailableReplicas is the number of available pods
	AvailableReplicas int32 `json:"availableReplicas,omitempty"`

	// Phase is the current lifecycle phase
	// +kubebuilder:validation:Enum=Pending;Deploying;Running;Degraded;Failed
	Phase string `json:"phase,omitempty"`

	// Conditions represent the latest observations
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// ManagedResources lists the Kubernetes resources created by this operator
	ManagedResources []string `json:"managedResources,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Image",type=string,JSONPath=`.spec.image`
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Microservice is the Schema for the microservices API
type Microservice struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MicroserviceSpec   `json:"spec,omitempty"`
	Status MicroserviceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// MicroserviceList contains a list of Microservice
type MicroserviceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Microservice `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Microservice{}, &MicroserviceList{})
}
