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

package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	appsv1alpha1 "github.com/example/symphony-operator/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/pointer"
)

// SymphonyErpReconciler reconciles a SymphonyErp object
type SymphonyErpReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.example.com,resources=symphonyerps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.example.com,resources=symphonyerps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.example.com,resources=symphonyerps/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the SymphonyErp object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.4/pkg/reconcile
func (r *SymphonyErpReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var erp appsv1alpha1.SymphonyErp
	if err := r.Get(ctx, req.NamespacedName, &erp); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Build ERPNext Deployment manifest
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "erpnext",
			Namespace: req.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: pointer.Int32(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "erpnext"},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "erpnext"}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  "erpnext",
						Image: "frappe/erpnext:" + erp.Spec.ErpNextVersion,
						Ports: []corev1.ContainerPort{{ContainerPort: 8000}},
						Env: []corev1.EnvVar{
							{Name: "SITE_NAME", Value: erp.Spec.SiteName},
							{Name: "ADMIN_PASSWORD", Value: erp.Spec.AdminPassword},
							{Name: "DB_HOST", Value: erp.Spec.DBHost},
							{Name: "DB_PORT", Value: erp.Spec.DBPort},
							{Name: "DB_USER", Value: erp.Spec.DBUser},
							{Name: "DB_PASSWORD", Value: erp.Spec.DBPassword},
							{Name: "DB_NAME", Value: erp.Spec.DBName},
							{Name: "DB_CONNECTION_STRING", Value: erp.Spec.DBConnectionString},
						},
					}},
				},
			},
		},
	}

	// Build ERPNext Service manifest
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "erpnext",
			Namespace: req.Namespace,
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{"app": "erpnext"},
			Ports:    []corev1.ServicePort{{Protocol: corev1.ProtocolTCP, Port: 80, TargetPort: intstr.IntOrString{Type: intstr.Int, IntVal: 8000}}},
		},
	}

	// Build Redis Deployment
	redisDeployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "redis",
			Namespace: req.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: pointer.Int32(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "redis"},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "redis"}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  "redis",
						Image: "redis:7",
						Ports: []corev1.ContainerPort{{ContainerPort: 6379}},
					}},
				},
			},
		},
	}

	redisService := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "redis",
			Namespace: req.Namespace,
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{"app": "redis"},
			Ports:    []corev1.ServicePort{{Protocol: corev1.ProtocolTCP, Port: 6379}},
		},
	}

	// Build ERPNext Worker Deployment
	workerDeployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "erpnext-worker",
			Namespace: req.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: pointer.Int32(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "erpnext-worker"},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "erpnext-worker"}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:    "worker",
						Image:   "frappe/erpnext:" + erp.Spec.ErpNextVersion,
						Command: []string{"bench", "worker"},
						Env: []corev1.EnvVar{
							{Name: "SITE_NAME", Value: erp.Spec.SiteName},
							{Name: "ADMIN_PASSWORD", Value: erp.Spec.AdminPassword},
							{Name: "REDIS_HOST", Value: "redis"},
							{Name: "DB_HOST", Value: erp.Spec.DBHost},
							{Name: "DB_PORT", Value: erp.Spec.DBPort},
							{Name: "DB_USER", Value: erp.Spec.DBUser},
							{Name: "DB_PASSWORD", Value: erp.Spec.DBPassword},
							{Name: "DB_NAME", Value: erp.Spec.DBName},
							{Name: "DB_CONNECTION_STRING", Value: erp.Spec.DBConnectionString},
						},
					}},
				},
			},
		},
	}

	// Build ERPNext Scheduler Deployment
	schedulerDeployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "erpnext-scheduler",
			Namespace: req.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: pointer.Int32(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "erpnext-scheduler"},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "erpnext-scheduler"}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:    "scheduler",
						Image:   "frappe/erpnext:" + erp.Spec.ErpNextVersion,
						Command: []string{"bench", "schedule"},
						Env: []corev1.EnvVar{
							{Name: "SITE_NAME", Value: erp.Spec.SiteName},
							{Name: "ADMIN_PASSWORD", Value: erp.Spec.AdminPassword},
							{Name: "REDIS_HOST", Value: "redis"},
							{Name: "DB_HOST", Value: erp.Spec.DBHost},
							{Name: "DB_PORT", Value: erp.Spec.DBPort},
							{Name: "DB_USER", Value: erp.Spec.DBUser},
							{Name: "DB_PASSWORD", Value: erp.Spec.DBPassword},
							{Name: "DB_NAME", Value: erp.Spec.DBName},
							{Name: "DB_CONNECTION_STRING", Value: erp.Spec.DBConnectionString},
						},
					}},
				},
			},
		},
	}

	// Build Nginx Deployment manifest
	nginxDeployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "nginx",
			Namespace: req.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: pointer.Int32(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "nginx"},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "nginx"}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  "nginx",
						Image: erp.Spec.NginxImage,
						Ports: []corev1.ContainerPort{{ContainerPort: 8080}},
						Env:   []corev1.EnvVar{{Name: "FRAPPE_SITE_NAME_HEADER", Value: erp.Spec.SiteName}},
					}},
				},
			},
		},
	}

	nginxService := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "nginx",
			Namespace: req.Namespace,
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{"app": "nginx"},
			Ports:    []corev1.ServicePort{{Protocol: corev1.ProtocolTCP, Port: 8080}},
		},
	}

	// Update ERPNext, Worker, Scheduler to use erp.Spec.ErpNextImage if set
	if erp.Spec.ErpNextImage != "" {
		deployment.Spec.Template.Spec.Containers[0].Image = erp.Spec.ErpNextImage
		workerDeployment.Spec.Template.Spec.Containers[0].Image = erp.Spec.ErpNextImage
		schedulerDeployment.Spec.Template.Spec.Containers[0].Image = erp.Spec.ErpNextImage
	}

	// Create or update all resources
	for _, obj := range []client.Object{deployment, service, redisDeployment, redisService, workerDeployment, schedulerDeployment, nginxDeployment, nginxService} {
		if err := r.Client.Create(ctx, obj); err != nil && !errors.IsAlreadyExists(err) {
			log.Error(err, "Failed to create resource", "name", obj.GetName())
			return ctrl.Result{}, err
		}
	}

	log.Info("ERPNext resources ensured for SymphonyErp", "name", erp.Name)
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *SymphonyErpReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.SymphonyErp{}).
		Named("symphonyerp").
		Complete(r)
}
