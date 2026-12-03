// Merge into the generated internal/controller/webapp_controller.go.
package controller

import (
	"context"
	platformv1alpha1 "example.com/academy/api/v1alpha1"
	"fmt"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

// +kubebuilder:rbac:groups=platform.academy.example,resources=webapps,verbs=get;list;watch
// +kubebuilder:rbac:groups=platform.academy.example,resources=webapps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=platform.academy.example,resources=webapps/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch
func (r *WebAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	app := &platformv1alpha1.WebApp{}
	if err := r.Get(ctx, req.NamespacedName, app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if !app.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}
	dep := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: app.Name, Namespace: app.Namespace}}
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, dep, func() error {
		if dep.ResourceVersion != "" && !metav1.IsControlledBy(dep, app) {
			return fmt.Errorf("deployment %s exists and is not owned by this WebApp", dep.Name)
		}
		labels := map[string]string{"app.kubernetes.io/instance": app.Name}
		if dep.Spec.Selector == nil {
			dep.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		}
		dep.Spec.Replicas = &app.Spec.Replicas
		dep.Spec.Template.Labels = labels
		dep.Spec.Template.Spec.Containers = []corev1.Container{{Name: "app", Image: app.Spec.Image}}
		return controllerutil.SetControllerReference(app, dep, r.Scheme)
	})
	if err != nil {
		return ctrl.Result{}, err
	}
	before := app.DeepCopy()
	app.Status.ObservedGeneration = app.Generation
	app.Status.ReadyReplicas = dep.Status.ReadyReplicas
	status, reason := metav1.ConditionFalse, "Progressing"
	if dep.Status.ObservedGeneration == dep.Generation && dep.Status.ReadyReplicas == app.Spec.Replicas {
		status, reason = metav1.ConditionTrue, "Available"
	}
	meta.SetStatusCondition(&app.Status.Conditions, metav1.Condition{Type: "Ready", Status: status, Reason: reason, Message: "Deployment readiness observed", ObservedGeneration: app.Generation})
	// Patch status only if changed; use optimistic-lock patch so concurrent writes retry.
	if before.Status.ObservedGeneration != app.Status.ObservedGeneration || before.Status.ReadyReplicas != app.Status.ReadyReplicas || !equalConditions(before.Status.Conditions, app.Status.Conditions) {
		if err := r.Status().Patch(ctx, app, client.MergeFromWithOptions(before, client.MergeFromWithOptimisticLock{})); err != nil {
			if apierrors.IsNotFound(err) {
				return ctrl.Result{}, nil
			}
			return ctrl.Result{}, err
		}
	}
	return ctrl.Result{}, nil
}

func equalConditions(a, b []metav1.Condition) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (r *WebAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&platformv1alpha1.WebApp{}).Owns(&appsv1.Deployment{}).Complete(r)
}
