package controllers

import (
	"context"
	"testing"

	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestReconcileAdmissionPolicy_CreatesResources(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()

	if err := reconcileAdmissionPolicy(ctx, clientset, "openshift-operators"); err != nil {
		t.Fatalf("reconcileAdmissionPolicy: %v", err)
	}

	vap, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().Get(ctx, policyName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("expected VAP to exist: %v", err)
	}
	if vap.Spec.MatchConstraints == nil || len(vap.Spec.MatchConstraints.ResourceRules) == 0 {
		t.Fatal("expected VAP to have match constraints")
	}
	if vap.Spec.MatchConstraints.ResourceRules[0].Rule.APIGroups[0] != patternAPIGrp {
		t.Errorf("expected API group %s, got %s", patternAPIGrp, vap.Spec.MatchConstraints.ResourceRules[0].Rule.APIGroups[0])
	}
	if len(vap.Spec.Validations) != 1 {
		t.Fatalf("expected 1 validation, got %d", len(vap.Spec.Validations))
	}

	binding, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicyBindings().Get(ctx, policyName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("expected binding to exist: %v", err)
	}
	if binding.Spec.PolicyName != policyName {
		t.Errorf("expected binding to reference policy %s, got %s", policyName, binding.Spec.PolicyName)
	}
	if len(binding.Spec.ValidationActions) != 1 || binding.Spec.ValidationActions[0] != admissionregistrationv1.Deny {
		t.Errorf("expected Deny action, got %v", binding.Spec.ValidationActions)
	}
}

func TestReconcileAdmissionPolicy_UpdatesExisting(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()

	// First create with one namespace
	if err := reconcileAdmissionPolicy(ctx, clientset, "old-namespace"); err != nil {
		t.Fatalf("first reconcile: %v", err)
	}

	// Reconcile again with a different namespace
	if err := reconcileAdmissionPolicy(ctx, clientset, "new-namespace"); err != nil {
		t.Fatalf("second reconcile: %v", err)
	}

	vap, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().Get(ctx, policyName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("expected VAP to exist: %v", err)
	}

	expr := vap.Spec.Validations[0].Expression
	if !contains(expr, "new-namespace") {
		t.Errorf("expected CEL expression to reference new-namespace, got: %s", expr)
	}
	if contains(expr, "old-namespace") {
		t.Errorf("expected CEL expression to no longer reference old-namespace, got: %s", expr)
	}
}

func TestReconcileAdmissionPolicy_CELExpression(t *testing.T) {
	vap := buildVAP("patterns-operator")
	expr := vap.Spec.Validations[0].Expression

	expectedFragments := []string{
		"system:serviceaccount:patterns-operator:patterns-operator-controller-manager",
		"system:masters",
		"cluster-admins",
		"kube:admin",
		"kubeadmin",
		"system:admin",
	}
	for _, frag := range expectedFragments {
		if !contains(expr, frag) {
			t.Errorf("CEL expression missing %q:\n%s", frag, expr)
		}
	}
}

func TestBuildVAPBinding_HasDenyAction(t *testing.T) {
	binding := buildVAPBinding()
	if len(binding.Spec.ValidationActions) != 1 {
		t.Fatalf("expected 1 action, got %d", len(binding.Spec.ValidationActions))
	}
	if binding.Spec.ValidationActions[0] != admissionregistrationv1.Deny {
		t.Errorf("expected Deny, got %v", binding.Spec.ValidationActions[0])
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
