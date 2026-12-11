package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	platformv1alpha1 "github.com/sheraz-amjad/devops-project-8-kubernetes-operator/api/v1alpha1"
)

const microserviceFinalizer = "platform.taskflow.dev/finalizer"

type MicroserviceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=platform.taskflow.dev,resources=microservices,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=platform.taskflow.dev,resources=microservices/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=platform.taskflow.dev,resources=microservices/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=autoscaling,resources=horizontalpodautoscalers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete

func (r *MicroserviceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the Microservice CR
	ms := &platformv1alpha1.Microservice{}
	if err := r.Get(ctx, req.NamespacedName, ms); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Handle deletion
	if !ms.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(ms, microserviceFinalizer) {
			logger.Info("Cleaning up managed resources")
			controllerutil.RemoveFinalizer(ms, microserviceFinalizer)
			if err := r.Update(ctx, ms); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Add finalizer
	if !controllerutil.ContainsFinalizer(ms, microserviceFinalizer) {
		controllerutil.AddFinalizer(ms, microserviceFinalizer)
		if err := r.Update(ctx, ms); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Update phase to Deploying
	ms.Status.Phase = "Deploying"
	if err := r.Status().Update(ctx, ms); err != nil {
		return ctrl.Result{}, err
	}

	// Reconcile Deployment
	if err := r.reconcileDeployment(ctx, ms); err != nil {
		return r.setFailedStatus(ctx, ms, err)
	}

	// Reconcile Service
	if err := r.reconcileService(ctx, ms); err != nil {
		return r.setFailedStatus(ctx, ms, err)
	}

	// Reconcile HPA if autoscaling is enabled
	if ms.Spec.Autoscaling != nil {
		if err := r.reconcileHPA(ctx, ms); err != nil {
			return r.setFailedStatus(ctx, ms, err)
		}
	}

	// Reconcile Ingress if configured
	if ms.Spec.Ingress != nil {
		if err := r.reconcileIngress(ctx, ms); err != nil {
			return r.setFailedStatus(ctx, ms, err)
		}
	}

	// Update status from Deployment
	return r.updateStatus(ctx, ms)
}

func (r *MicroserviceReconciler) reconcileDeployment(ctx context.Context, ms *platformv1alpha1.Microservice) error {
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ms.Name,
			Namespace: ms.Namespace,
		},
	}

	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error {
		labels := map[string]string{
			"app":                          ms.Name,
			"app.kubernetes.io/managed-by": "microservice-operator",
		}
		annotations := map[string]string{}
		if ms.Spec.Monitoring {
			annotations["prometheus.io/scrape"] = "true"
			annotations["prometheus.io/port"] = fmt.Sprintf("%d", ms.Spec.Port)
		}

		deploy.Labels = labels
		deploy.Spec = appsv1.DeploymentSpec{
			Replicas: &ms.Spec.Replicas,
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      labels,
					Annotations: annotations,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  ms.Name,
						Image: ms.Spec.Image,
						Ports: []corev1.ContainerPort{{
							ContainerPort: ms.Spec.Port,
						}},
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse(ms.Spec.Resources.CPURequest),
								corev1.ResourceMemory: resource.MustParse(ms.Spec.Resources.MemoryRequest),
							},
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse(ms.Spec.Resources.CPULimit),
								corev1.ResourceMemory: resource.MustParse(ms.Spec.Resources.MemoryLimit),
							},
						},
						LivenessProbe: &corev1.Probe{
							ProbeHandler: corev1.ProbeHandler{
								HTTPGet: &corev1.HTTPGetAction{
									Path: ms.Spec.Health.Path,
									Port: intstr.FromInt32(ms.Spec.Port),
								},
							},
							InitialDelaySeconds: 15,
							PeriodSeconds:       ms.Spec.Health.PeriodSeconds,
						},
						ReadinessProbe: &corev1.Probe{
							ProbeHandler: corev1.ProbeHandler{
								HTTPGet: &corev1.HTTPGetAction{
									Path: ms.Spec.Health.Path,
									Port: intstr.FromInt32(ms.Spec.Port),
								},
							},
							InitialDelaySeconds: 5,
							PeriodSeconds:       5,
						},
					}},
				},
			},
		}
		return controllerutil.SetControllerReference(ms, deploy, r.Scheme)
	})
	return err
}

func (r *MicroserviceReconciler) reconcileService(ctx context.Context, ms *platformv1alpha1.Microservice) error {
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ms.Name,
			Namespace: ms.Namespace,
		},
	}

	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		svc.Spec = corev1.ServiceSpec{
			Selector: map[string]string{"app": ms.Name},
			Ports: []corev1.ServicePort{{
				Port:       80,
				TargetPort: intstr.FromInt32(ms.Spec.Port),
			}},
		}
		return controllerutil.SetControllerReference(ms, svc, r.Scheme)
	})
	return err
}

func (r *MicroserviceReconciler) reconcileHPA(ctx context.Context, ms *platformv1alpha1.Microservice) error {
	hpa := &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ms.Name,
			Namespace: ms.Namespace,
		},
	}

	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, hpa, func() error {
		hpa.Spec = autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Name:       ms.Name,
			},
			MinReplicas: &ms.Spec.Replicas,
			MaxReplicas: ms.Spec.Autoscaling.MaxReplicas,
			Metrics: []autoscalingv2.MetricSpec{{
				Type: autoscalingv2.ResourceMetricSourceType,
				Resource: &autoscalingv2.ResourceMetricSource{
					Name: corev1.ResourceCPU,
					Target: autoscalingv2.MetricTarget{
						Type:               autoscalingv2.UtilizationMetricType,
						AverageUtilization: &ms.Spec.Autoscaling.TargetCPU,
					},
				},
			}},
		}
		return controllerutil.SetControllerReference(ms, hpa, r.Scheme)
	})
	return err
}

func (r *MicroserviceReconciler) reconcileIngress(ctx context.Context, ms *platformv1alpha1.Microservice) error {
	ing := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ms.Name,
			Namespace: ms.Namespace,
		},
	}

	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, ing, func() error {
		pathType := networkingv1.PathTypePrefix
		ing.Spec = networkingv1.IngressSpec{
			Rules: []networkingv1.IngressRule{{
				Host: ms.Spec.Ingress.Host,
				IngressRuleValue: networkingv1.IngressRuleValue{
					HTTP: &networkingv1.HTTPIngressRuleValue{
						Paths: []networkingv1.HTTPIngressPath{{
							Path:     "/",
							PathType: &pathType,
							Backend: networkingv1.IngressBackend{
								Service: &networkingv1.IngressServiceBackend{
									Name: ms.Name,
									Port: networkingv1.ServiceBackendPort{Number: 80},
								},
							},
						}},
					},
				},
			}},
		}
		return controllerutil.SetControllerReference(ms, ing, r.Scheme)
	})
	return err
}

func (r *MicroserviceReconciler) updateStatus(ctx context.Context, ms *platformv1alpha1.Microservice) (ctrl.Result, error) {
	deploy := &appsv1.Deployment{}
	if err := r.Get(ctx, types.NamespacedName{Name: ms.Name, Namespace: ms.Namespace}, deploy); err != nil {
		return ctrl.Result{}, err
	}

	ms.Status.ReadyReplicas = deploy.Status.ReadyReplicas
	ms.Status.AvailableReplicas = deploy.Status.AvailableReplicas
	ms.Status.ManagedResources = []string{"Deployment", "Service"}
	if ms.Spec.Autoscaling != nil {
		ms.Status.ManagedResources = append(ms.Status.ManagedResources, "HPA")
	}
	if ms.Spec.Ingress != nil {
		ms.Status.ManagedResources = append(ms.Status.ManagedResources, "Ingress")
	}

	if deploy.Status.ReadyReplicas == ms.Spec.Replicas {
		ms.Status.Phase = "Running"
	} else if deploy.Status.ReadyReplicas > 0 {
		ms.Status.Phase = "Degraded"
	} else {
		ms.Status.Phase = "Pending"
	}

	if err := r.Status().Update(ctx, ms); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *MicroserviceReconciler) setFailedStatus(ctx context.Context, ms *platformv1alpha1.Microservice, reconcileErr error) (ctrl.Result, error) {
	ms.Status.Phase = "Failed"
	_ = r.Status().Update(ctx, ms)
	return ctrl.Result{}, reconcileErr
}

func (r *MicroserviceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&platformv1alpha1.Microservice{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Owns(&autoscalingv2.HorizontalPodAutoscaler{}).
		Owns(&networkingv1.Ingress{}).
		Complete(r)
}
