package controllers

import (
	"context"
	"strings"
	"testing"

	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestBuildVAP_Structure(t *testing.T) {
	vap := buildVAP("test-namespace")

	t.Run("metadata", func(t *testing.T) {
		if vap.Name != policyName {
			t.Errorf("expected name %q, got %q", policyName, vap.Name)
		}
		if vap.Labels["app.kubernetes.io/managed-by"] != "patterns-operator" {
			t.Error("expected managed-by label to be patterns-operator")
		}
	})

	t.Run("failure policy is Fail", func(t *testing.T) {
		if vap.Spec.FailurePolicy == nil {
			t.Fatal("expected FailurePolicy to be set")
		}
		if *vap.Spec.FailurePolicy != admissionregistrationv1.Fail {
			t.Errorf("expected FailurePolicy Fail, got %v", *vap.Spec.FailurePolicy)
		}
	})

	t.Run("match constraints", func(t *testing.T) {
		if vap.Spec.MatchConstraints == nil {
			t.Fatal("expected MatchConstraints to be set")
		}
		rules := vap.Spec.MatchConstraints.ResourceRules
		if len(rules) != 1 {
			t.Fatalf("expected 1 resource rule, got %d", len(rules))
		}

		rule := rules[0]
		if len(rule.Operations) != 2 {
			t.Fatalf("expected 2 operations, got %d", len(rule.Operations))
		}
		ops := map[admissionregistrationv1.OperationType]bool{}
		for _, op := range rule.Operations {
			ops[op] = true
		}
		if !ops[admissionregistrationv1.Create] {
			t.Error("expected CREATE operation")
		}
		if !ops[admissionregistrationv1.Update] {
			t.Error("expected UPDATE operation")
		}
		if ops[admissionregistrationv1.Delete] {
			t.Error("DELETE should not be in operations")
		}

		if len(rule.Rule.APIGroups) != 1 || rule.Rule.APIGroups[0] != patternAPIGrp {
			t.Errorf("expected API group [%s], got %v", patternAPIGrp, rule.Rule.APIGroups)
		}
		if len(rule.Rule.APIVersions) != 1 || rule.Rule.APIVersions[0] != "*" {
			t.Errorf("expected API versions [*], got %v", rule.Rule.APIVersions)
		}
		if len(rule.Rule.Resources) != 1 || rule.Rule.Resources[0] != "patterns" {
			t.Errorf("expected resources [patterns], got %v", rule.Rule.Resources)
		}
	})

	t.Run("validation expression and message", func(t *testing.T) {
		if len(vap.Spec.Validations) != 1 {
			t.Fatalf("expected 1 validation, got %d", len(vap.Spec.Validations))
		}
		v := vap.Spec.Validations[0]

		if v.Message == "" {
			t.Error("expected non-empty message")
		}
		if v.Reason == nil || *v.Reason != metav1.StatusReasonForbidden {
			t.Errorf("expected reason Forbidden, got %v", v.Reason)
		}
		if v.Expression == "" {
			t.Error("expected non-empty CEL expression")
		}
	})
}

func TestBuildVAP_CELExpressionTrustedIdentities(t *testing.T) {
	tests := []struct {
		namespace string
		expected  []string
	}{
		{
			namespace: "openshift-operators",
			expected: []string{
				"system:serviceaccount:openshift-operators:patterns-operator-controller-manager",
				"system:masters",
				"cluster-admins",
				"kube:admin",
				"kubeadmin",
				"system:admin",
			},
		},
		{
			namespace: "patterns-operator",
			expected: []string{
				"system:serviceaccount:patterns-operator:patterns-operator-controller-manager",
			},
		},
		{
			namespace: "my-custom-ns",
			expected: []string{
				"system:serviceaccount:my-custom-ns:patterns-operator-controller-manager",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.namespace, func(t *testing.T) {
			vap := buildVAP(tt.namespace)
			expr := vap.Spec.Validations[0].Expression
			for _, frag := range tt.expected {
				if !strings.Contains(expr, frag) {
					t.Errorf("CEL expression missing %q:\n%s", frag, expr)
				}
			}
		})
	}
}

func TestBuildVAP_CELExpressionDoesNotContainWrongNamespace(t *testing.T) {
	vap := buildVAP("my-namespace")
	expr := vap.Spec.Validations[0].Expression

	if strings.Contains(expr, "openshift-operators") {
		t.Errorf("CEL expression should not contain default namespace when custom is provided:\n%s", expr)
	}
}

func TestBuildVAPBinding_Structure(t *testing.T) {
	binding := buildVAPBinding()

	t.Run("metadata", func(t *testing.T) {
		if binding.Name != policyName {
			t.Errorf("expected name %q, got %q", policyName, binding.Name)
		}
		if binding.Labels["app.kubernetes.io/managed-by"] != "patterns-operator" {
			t.Error("expected managed-by label to be patterns-operator")
		}
	})

	t.Run("spec", func(t *testing.T) {
		if binding.Spec.PolicyName != policyName {
			t.Errorf("expected policyName %q, got %q", policyName, binding.Spec.PolicyName)
		}
		if len(binding.Spec.ValidationActions) != 1 {
			t.Fatalf("expected 1 action, got %d", len(binding.Spec.ValidationActions))
		}
		if binding.Spec.ValidationActions[0] != admissionregistrationv1.Deny {
			t.Errorf("expected Deny, got %v", binding.Spec.ValidationActions[0])
		}
	})
}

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

	binding, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicyBindings().Get(ctx, policyName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("expected binding to exist: %v", err)
	}
	if binding.Spec.PolicyName != policyName {
		t.Errorf("expected binding to reference policy %s, got %s", policyName, binding.Spec.PolicyName)
	}
}

func TestReconcileAdmissionPolicy_Idempotent(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()
	ns := "openshift-operators"

	if err := reconcileAdmissionPolicy(ctx, clientset, ns); err != nil {
		t.Fatalf("first reconcile: %v", err)
	}

	// Running again with the same namespace should succeed without error
	if err := reconcileAdmissionPolicy(ctx, clientset, ns); err != nil {
		t.Fatalf("second reconcile (idempotent): %v", err)
	}

	// Third time for good measure
	if err := reconcileAdmissionPolicy(ctx, clientset, ns); err != nil {
		t.Fatalf("third reconcile (idempotent): %v", err)
	}

	// Still only one VAP and one binding
	vapList, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().List(ctx, metav1.ListOptions{})
	if err != nil {
		t.Fatalf("listing VAPs: %v", err)
	}
	if len(vapList.Items) != 1 {
		t.Errorf("expected exactly 1 VAP, got %d", len(vapList.Items))
	}

	bindingList, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicyBindings().List(ctx, metav1.ListOptions{})
	if err != nil {
		t.Fatalf("listing bindings: %v", err)
	}
	if len(bindingList.Items) != 1 {
		t.Errorf("expected exactly 1 binding, got %d", len(bindingList.Items))
	}
}

func TestReconcileAdmissionPolicy_UpdatesVAPOnNamespaceChange(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()

	if err := reconcileAdmissionPolicy(ctx, clientset, "old-namespace"); err != nil {
		t.Fatalf("first reconcile: %v", err)
	}

	if err := reconcileAdmissionPolicy(ctx, clientset, "new-namespace"); err != nil {
		t.Fatalf("second reconcile: %v", err)
	}

	vap, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().Get(ctx, policyName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("expected VAP to exist: %v", err)
	}

	expr := vap.Spec.Validations[0].Expression
	if !strings.Contains(expr, "new-namespace") {
		t.Errorf("expected CEL expression to reference new-namespace, got: %s", expr)
	}
	if strings.Contains(expr, "old-namespace") {
		t.Errorf("expected CEL expression to no longer reference old-namespace, got: %s", expr)
	}
}

func TestReconcileAdmissionPolicy_UpdatesBindingWhenAlreadyExists(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()

	// Pre-create a binding with wrong actions
	wrongBinding := &admissionregistrationv1.ValidatingAdmissionPolicyBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name: policyName,
		},
		Spec: admissionregistrationv1.ValidatingAdmissionPolicyBindingSpec{
			PolicyName:        "wrong-policy",
			ValidationActions: []admissionregistrationv1.ValidationAction{admissionregistrationv1.Warn},
		},
	}
	if _, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicyBindings().Create(
		ctx, wrongBinding, metav1.CreateOptions{}); err != nil {
		t.Fatalf("creating wrong binding: %v", err)
	}

	if err := reconcileAdmissionPolicy(ctx, clientset, "openshift-operators"); err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	binding, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicyBindings().Get(ctx, policyName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("getting binding: %v", err)
	}
	if binding.Spec.PolicyName != policyName {
		t.Errorf("expected policyName to be corrected to %q, got %q", policyName, binding.Spec.PolicyName)
	}
	if len(binding.Spec.ValidationActions) != 1 || binding.Spec.ValidationActions[0] != admissionregistrationv1.Deny {
		t.Errorf("expected Deny action after update, got %v", binding.Spec.ValidationActions)
	}
}

func TestReconcileAdmissionPolicy_UpdatesVAPWhenTampered(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()

	if err := reconcileAdmissionPolicy(ctx, clientset, "openshift-operators"); err != nil {
		t.Fatalf("first reconcile: %v", err)
	}

	// Tamper with the VAP by clearing its validations
	vap, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().Get(ctx, policyName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("getting VAP: %v", err)
	}
	vap.Spec.Validations = nil
	if _, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().Update(
		ctx, vap, metav1.UpdateOptions{}); err != nil {
		t.Fatalf("tampering with VAP: %v", err)
	}

	// Reconcile should restore the validations
	if err := reconcileAdmissionPolicy(ctx, clientset, "openshift-operators"); err != nil {
		t.Fatalf("second reconcile: %v", err)
	}

	restored, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().Get(ctx, policyName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("getting restored VAP: %v", err)
	}
	if len(restored.Spec.Validations) != 1 {
		t.Fatalf("expected validations to be restored, got %d", len(restored.Spec.Validations))
	}
	if restored.Spec.Validations[0].Expression == "" {
		t.Error("expected restored CEL expression to be non-empty")
	}
}

func TestReconcileVAP_IndependentCreate(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()

	if err := reconcileVAP(ctx, clientset, "openshift-operators"); err != nil {
		t.Fatalf("reconcileVAP: %v", err)
	}

	// VAP should exist
	if _, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().Get(
		ctx, policyName, metav1.GetOptions{}); err != nil {
		t.Fatalf("expected VAP to exist: %v", err)
	}

	// Binding should NOT exist (we only called reconcileVAP, not reconcileVAPBinding)
	_, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicyBindings().Get(
		ctx, policyName, metav1.GetOptions{})
	if err == nil {
		t.Error("expected binding to NOT exist when only reconcileVAP was called")
	}
}

func TestReconcileVAPBinding_IndependentCreate(t *testing.T) {
	ctx := context.Background()
	clientset := fake.NewSimpleClientset()

	if err := reconcileVAPBinding(ctx, clientset); err != nil {
		t.Fatalf("reconcileVAPBinding: %v", err)
	}

	// Binding should exist
	if _, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicyBindings().Get(
		ctx, policyName, metav1.GetOptions{}); err != nil {
		t.Fatalf("expected binding to exist: %v", err)
	}

	// VAP should NOT exist
	_, err := clientset.AdmissionregistrationV1().ValidatingAdmissionPolicies().Get(
		ctx, policyName, metav1.GetOptions{})
	if err == nil {
		t.Error("expected VAP to NOT exist when only reconcileVAPBinding was called")
	}
}
