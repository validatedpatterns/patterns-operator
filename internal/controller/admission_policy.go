package controllers

import (
	"context"
	"fmt"

	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

const (
	policyName    = "patterns-cr-creation"
	patternAPIGrp = "gitops.hybrid-cloud-patterns.io"
)

//+kubebuilder:rbac:groups=admissionregistration.k8s.io,resources=validatingadmissionpolicies,verbs=get;list;create;update;delete
//+kubebuilder:rbac:groups=admissionregistration.k8s.io,resources=validatingadmissionpolicybindings,verbs=get;list;create;update;delete

// reconcileAdmissionPolicy ensures a ValidatingAdmissionPolicy and its
// binding exist that restrict Pattern CR creation/update to trusted
// requesters. This mitigates CVE-2026-133354 (RHSB-2026-022).
func reconcileAdmissionPolicy(ctx context.Context, client kubernetes.Interface, operatorNamespace string) error {
	if err := reconcileVAP(ctx, client, operatorNamespace); err != nil {
		return err
	}
	return reconcileVAPBinding(ctx, client)
}

func reconcileVAP(ctx context.Context, client kubernetes.Interface, operatorNamespace string) error {
	desired := buildVAP(operatorNamespace)
	vapClient := client.AdmissionregistrationV1().ValidatingAdmissionPolicies()

	existing, err := vapClient.Get(ctx, policyName, metav1.GetOptions{})
	if kerrors.IsNotFound(err) {
		_, err = vapClient.Create(ctx, desired, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return fmt.Errorf("getting ValidatingAdmissionPolicy: %w", err)
	}

	existing.Spec = desired.Spec
	_, err = vapClient.Update(ctx, existing, metav1.UpdateOptions{})
	return err
}

func reconcileVAPBinding(ctx context.Context, client kubernetes.Interface) error {
	desired := buildVAPBinding()
	bindingClient := client.AdmissionregistrationV1().ValidatingAdmissionPolicyBindings()

	existing, err := bindingClient.Get(ctx, policyName, metav1.GetOptions{})
	if kerrors.IsNotFound(err) {
		_, err = bindingClient.Create(ctx, desired, metav1.CreateOptions{})
		return err
	}
	if err != nil {
		return fmt.Errorf("getting ValidatingAdmissionPolicyBinding: %w", err)
	}

	existing.Spec = desired.Spec
	_, err = bindingClient.Update(ctx, existing, metav1.UpdateOptions{})
	return err
}

func buildVAP(operatorNamespace string) *admissionregistrationv1.ValidatingAdmissionPolicy {
	failurePolicy := admissionregistrationv1.Fail
	operatorSA := fmt.Sprintf("system:serviceaccount:%s:patterns-operator-controller-manager", operatorNamespace)

	celExpr := fmt.Sprintf(
		"request.userInfo.username == '%s'"+
			" || request.userInfo.groups.exists(g, g == 'system:masters')"+
			" || request.userInfo.groups.exists(g, g == 'cluster-admins')"+
			" || request.userInfo.username in ['kube:admin', 'kubeadmin', 'system:admin']",
		operatorSA,
	)

	return &admissionregistrationv1.ValidatingAdmissionPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name: policyName,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "patterns-operator",
			},
		},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicySpec{
			FailurePolicy: &failurePolicy,
			MatchConstraints: &admissionregistrationv1.MatchResources{
				ResourceRules: []admissionregistrationv1.NamedRuleWithOperations{
					{
						RuleWithOperations: admissionregistrationv1.RuleWithOperations{
							Operations: []admissionregistrationv1.OperationType{
								admissionregistrationv1.Create,
								admissionregistrationv1.Update,
							},
							Rule: admissionregistrationv1.Rule{
								APIGroups:   []string{patternAPIGrp},
								APIVersions: []string{"*"},
								Resources:   []string{"patterns"},
							},
						},
					},
				},
			},
			Validations: []admissionregistrationv1.Validation{
				{
					Expression: celExpr,
					Message:    "Pattern resources can only be managed by cluster administrators",
					Reason:     reasonPtr(metav1.StatusReasonForbidden),
				},
			},
		},
	}
}

func buildVAPBinding() *admissionregistrationv1.ValidatingAdmissionPolicyBinding {
	return &admissionregistrationv1.ValidatingAdmissionPolicyBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name: policyName,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "patterns-operator",
			},
		},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicyBindingSpec{
			PolicyName:        policyName,
			ValidationActions: []admissionregistrationv1.ValidationAction{admissionregistrationv1.Deny},
		},
	}
}

func reasonPtr(r metav1.StatusReason) *metav1.StatusReason {
	return &r
}
