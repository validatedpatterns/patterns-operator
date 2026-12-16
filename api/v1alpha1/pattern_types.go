/*
Copyright 2022.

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
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// NodeMaintenanceFinalizer is a finalizer for a NodeMaintenance CR deletion
	PatternFinalizer string = "foregroundDeletePattern"
	PruneAnnotation  string = "patterns.gitops.hybrid-cloud-patterns.io/prune"
)

// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.
//  https://pkg.go.dev/encoding/json#Marshal

type PatternParameter struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make generate" to regenerate code after modifying this file
	// Foo is an example field of Pattern. Edit pattern_types.go to remove/update

	//+operator-sdk:csv:customresourcedefinitions:type=spec,order=1
	Name string `json:"name"`

	//+operator-sdk:csv:customresourcedefinitions:type=spec,order=2
	Value string `json:"value"`
}

// Future fields...
//   SendAnonymousUsage   bool   `json:"anonymousUsage,omitempty"`
//   Validation       bool   `json:"validation,omitempty"`
//   ValidationImage  string `json:"validationImage,omitempty"`
//   RequiredSecrets []string `json:"requiredSecrets,omitempty"`
// It would be great to use this, instead of ExtraParameters, but controller-gen barfs on it
//   Values      map[string]interface{} `json:"values,omitempty" yaml:"valuesLocal,omitempty"`

// PatternSpec defines the desired state of Pattern
type PatternSpec struct {
	// SPEC FIELDS - desired state of cluster
	// Important: Run "make generate" to regenerate code after modifying this file

	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=3
	ClusterGroupName string `json:"clusterGroupName,omitempty"`

	// Variant is an alias for ClusterGroupName. Only one of the two may be set.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=3
	Variant string `json:"variant,omitempty"`

	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=4
	GitConfig GitConfig `json:"gitSpec"`

	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=5
	MultiSourceConfig MultiSourceConfig `json:"multiSourceConfig,omitempty"`

	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=8
	GitOpsConfig *GitOpsConfig `json:"gitOpsSpec,omitempty"`

	// .Name is dot separated per the helm --set syntax, such as:
	//   global.something.field
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=6
	ExtraParameters []PatternParameter `json:"extraParameters,omitempty"`

	// URLs to additional Helm parameter files
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=7
	ExtraValueFiles []string `json:"extraValueFiles,omitempty"`

	// Analytics UUID. Leave empty to autogenerate a random one. Not PII information
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=9,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:advanced"}
	AnalyticsUUID string `json:"analyticsUUID,omitempty"`
	// Look for external changes every N minutes
	// ReconcileMinutes int    `json:"reconcileMinutes,omitempty"`

	// Comma separated capabilities to enable certain experimental features
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=10,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:advanced"}
	ExperimentalCapabilities string `json:"experimentalCapabilities,omitempty"`
}

type GitConfig struct {
	// (EXPERIMENTAL) Enable in-cluster git server (avoids the need of forking the upstream repository)
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=11,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:booleanSwitch"}
	// +kubebuilder:default:=false
	InClusterGitServer *bool `json:"inClusterGitServer,omitempty"`

	// Git repo containing the pattern to deploy. Must use https/http or, for ssh, git@server:foo/bar.git
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=12,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:fieldDependency:gitSpec.inClusterGitServer:false"}
	TargetRepo string `json:"targetRepo,omitempty"`

	// Branch, tag, or commit to deploy.  Does not support short-sha's. Default: HEAD
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=16
	TargetRevision string `json:"targetRevision,omitempty"`

	// Upstream git repo containing the pattern to deploy. Used when in-cluster fork to point to the upstream pattern repository.
	// Takes precedence over TargetRepo
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=14,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:fieldDependency:gitSpec.inClusterGitServer:true"}
	OriginRepo string `json:"originRepo,omitempty"`

	// (DEPRECATED) Branch, tag or commit in the upstream git repository. Does not support short-sha's. Default to HEAD
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=15,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:hidden"}
	OriginRevision string `json:"originRevision,omitempty"`

	// Optional. FQDN of the git server if automatic parsing from TargetRepo is broken
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=17,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:advanced"}
	Hostname string `json:"hostname,omitempty"`

	// Optional. K8s secret name where the info for connecting to git can be found. The supported secrets are modeled after the
	// private repositories in argo (https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/#repositories)
	// currently ssh and username+password are supported
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=18,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:advanced"}
	TokenSecret string `json:"tokenSecret,omitempty"`

	// Optional. K8s secret namespace where the token for connecting to git can be found
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=19,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:advanced"}
	TokenSecretNamespace string `json:"tokenSecretNamespace,omitempty"`
}

type MultiSourceConfig struct {
	// (EXPERIMENTAL) Enable multi-source support when deploying the clustergroup argo application
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=20,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:booleanSwitch"}
	// +kubebuilder:default:=true
	Enabled *bool `json:"enabled,omitempty"`

	// The helm chart url to fetch the helm charts from in order to deploy the pattern. Defaults to https://charts.validatedpatterns.io/
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=21,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:fieldDependency:multiSourceConfig.enabled:true","urn:alm:descriptor:com.tectonic.ui:advanced"}
	HelmRepoUrl string `json:"helmRepoUrl,omitempty"`

	// Which chart version for the clustergroup helm chart. Defaults to "0.8.*"
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=22,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:fieldDependency:multiSourceConfig.enabled:true","urn:alm:descriptor:com.tectonic.ui:advanced"}
	ClusterGroupChartVersion string `json:"clusterGroupChartVersion,omitempty"`

	// The url when deploying the clustergroup helm chart directly from a git repo
	// Defaults to '' which means not used (Only used when developing the clustergroup helm chart)
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=23,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:fieldDependency:multiSourceConfig.enabled:true","urn:alm:descriptor:com.tectonic.ui:advanced"}
	ClusterGroupGitRepoUrl string `json:"clusterGroupGitRepoUrl,omitempty"`

	// The git reference when deploying the clustergroup helm chart directly from a git repo
	// Defaults to 'main'. (Only used when developing the clustergroup helm chart)
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=24,xDescriptors={"urn:alm:descriptor:com.tectonic.ui:fieldDependency:multiSourceConfig.enabled:true","urn:alm:descriptor:com.tectonic.ui:advanced"}
	ClusterGroupChartGitRevision string `json:"clusterGroupChartGitRevision,omitempty"`
}

type GitOpsConfig struct {
	// Require manual intervention before Argo will sync new content. Default: False
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	ManualSync bool `json:"manualSync,omitempty"`
}

// PatternApplicationInfo defines the Applications
// Status for the Pattern.
// This structure is part of the PatternStatus as an array
// The Application Status will be included as part of the Observed state of Pattern
type PatternApplicationInfo struct {
	Name            string `json:"name,omitempty"`
	Namespace       string `json:"namespace,omitempty"`
	AppSyncStatus   string `json:"syncStatus,omitempty"`
	AppHealthStatus string `json:"healthStatus,omitempty"`
}

// PatternStatus defines the observed state of Pattern
type PatternStatus struct {
	// Observed state of the pattern

	// Last action related to the pattern
	// +operator-sdk:csv:customresourcedefinitions:type=status
	LastStep string `json:"lastStep,omitempty"`

	// Last error encountered by the pattern
	// +operator-sdk:csv:customresourcedefinitions:type=status
	LastError string `json:"lastError,omitempty"`

	// Number of updates to the pattern
	// +operator-sdk:csv:customresourcedefinitions:type=status
	Version int `json:"version,omitempty"`

	// +operator-sdk:csv:customresourcedefinitions:type=status
	ClusterName string `json:"clusterName,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	AppClusterDomain string `json:"appClusterDomain,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	ClusterDomain string `json:"clusterDomain,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	ClusterID string `json:"clusterID,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	ClusterPlatform string `json:"clusterPlatform,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	ClusterRegion string `json:"clusterRegion,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	ClusterVersion string `json:"clusterVersion,omitempty"`
	// +operator-sdk:csv:customerresourcedefinitions:type=conditions
	Conditions []PatternCondition `json:"conditions,omitempty"`
	//+operator-sdk:csv:customerresourcedefinitions:type=status
	Applications []PatternApplicationInfo `json:"applications,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	// +kubebuilder:default:=0
	AnalyticsSent int `json:"analyticsSent,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	AnalyticsUUID string `json:"analyticsUUID,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	LocalCheckoutPath string `json:"path,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	// DeletionPhase tracks the current phase of pattern deletion
	// Values: "" (not deleting), "DeleteSpokeChildApps" (Phase 1: Delete child applications from spoke clusters), "DeleteSpoke" (Phase 2: Delete app of apps from spoke),
	// 				 "DeleteHubChildApps" (Phase 3: Delete applications from hub), "DeleteHub" (Phase 4: Delete app of apps from hub)
	DeletionPhase PatternDeletionPhase `json:"deletionPhase,omitempty"`
}

// See: https://book.kubebuilder.io/reference/markers/crd.html
//      https://sdk.operatorframework.io/docs/building-operators/golang/references/markers/
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=patt
// +kubebuilder:printcolumn:name="Step",type=string,JSONPath=`.status.lastStep`,priority=1
// +kubebuilder:printcolumn:name="Error",type=string,JSONPath=`.status.lastError`,priority=2
// +operator-sdk:csv:customresourcedefinitions:resources={{"Pattern","v1alpha1","patterns"}}

// Pattern is the Schema for the patterns API
type Pattern struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PatternSpec   `json:"spec,omitempty"`
	Status PatternStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// PatternList contains a list of Pattern
type PatternList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Pattern `json:"items"`
}

type PatternCondition struct {
	// Type of deployment condition.
	Type PatternConditionType `json:"type"`
	// Status of the condition, one of True, False, Unknown.
	Status v1.ConditionStatus `json:"status"`
	// The last time this condition was updated.
	LastUpdateTime metav1.Time `json:"lastUpdateTime"`
	// Last time the condition transitioned from one status to another.
	LastTransitionTime metav1.Time `json:"lastTransitionTime,omitempty"`
	// A human readable message indicating details about the transition.
	Message string `json:"message,omitempty"`
}

type PatternConditionType string

const (
	GitOutOfSync PatternConditionType = "GitOutOfSync"
	GitInSync    PatternConditionType = "GitInSync"
	Synced       PatternConditionType = "Synced"
	OutOfSync    PatternConditionType = "OutOfSync"
	Unknown      PatternConditionType = "Unknown"
	Degraded     PatternConditionType = "Degraded"
	Progressing  PatternConditionType = "Progressing"
	Missing      PatternConditionType = "Missing"
	Suspended    PatternConditionType = "Suspended"
)

type PatternDeletionPhase string

const (
	InitializeDeletion   PatternDeletionPhase = ""
	DeleteSpokeChildApps PatternDeletionPhase = "DeleteSpokeChildApps"
	DeleteSpoke          PatternDeletionPhase = "DeleteSpoke"
	DeleteHubChildApps   PatternDeletionPhase = "DeleteHubChildApps"
	DeleteHub            PatternDeletionPhase = "DeleteHub"
)
