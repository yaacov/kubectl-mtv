package health

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/version"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"

	"github.com/yaacov/kubectl-mtv/pkg/util/client"
)

// GVRs used for platform detection
var (
	clusterVersionGVR = schema.GroupVersionResource{
		Group:    "config.openshift.io",
		Version:  "v1",
		Resource: "clusterversions",
	}

	kubeVirtGVR = schema.GroupVersionResource{
		Group:    "kubevirt.io",
		Version:  "v1",
		Resource: "kubevirts",
	}

	hyperConvergedGVR = schema.GroupVersionResource{
		Group:    "hco.kubevirt.io",
		Version:  "v1beta1",
		Resource: "hyperconvergeds",
	}

	clusterServiceVersionGVR = schema.GroupVersionResource{
		Group:    "operators.coreos.com",
		Version:  "v1alpha1",
		Resource: "clusterserviceversions",
	}
)

// usableVersion reports whether v looks like a human-readable version rather
// than an image digest ("sha256:..."). Digests are what KubeVirt reports in
// observedKubeVirtVersion/targetKubeVirtVersion when the workload image is
// pinned by digest, which is not useful to display.
func usableVersion(v string) bool {
	return v != "" && !strings.Contains(v, ":")
}

// CheckPlatformHealth detects cluster platform information: Kubernetes or
// OpenShift version, and KubeVirt / OpenShift Virtualization version.
//
// On OpenShift, the downstream OCP version (from the ClusterVersion resource)
// is reported in place of the upstream Kubernetes GitVersion, and on OpenShift
// Virtualization the downstream product version (from the KubeVirt CR or the
// HyperConverged CR / kubevirt-hyperconverged-operator CSV) is reported in
// place of the upstream KubeVirt version. The upstream values are still kept
// in PlatformHealth for callers that need them.
//
// Downstream (OpenShift Virtualization) detection requires OpenShift as
// evidence — HyperConverged CRs and the CSV name also exist in community
// deployments on upstream Kubernetes, which are reported as upstream KubeVirt.
//
// Platform detection is informational only and never fails the health check.
// Genuine detection errors (as opposed to absent optional APIs) are collected
// into PlatformHealth.Error; genuinely absent resources are treated as normal.
func CheckPlatformHealth(ctx context.Context, configFlags *genericclioptions.ConfigFlags) (p PlatformHealth) {
	var errs []string
	errf := func(format string, args ...interface{}) {
		klog.V(2).Infof(format, args...)
		errs = append(errs, fmt.Sprintf(format, args...))
	}
	defer func() {
		// Only record detection problems; the caller renders them as warnings.
		if len(errs) > 0 {
			p.Error = strings.Join(errs, "; ")
		}
	}()

	// 1. Kubernetes server version (context-aware /version request)
	restConfig, err := configFlags.ToRESTConfig()
	if err != nil {
		errf("cannot get REST config: %v", err)
	} else if clientset, err := kubernetes.NewForConfig(restConfig); err != nil {
		errf("cannot create kubernetes client: %v", err)
	} else {
		var sv version.Info
		if body, err := clientset.Discovery().RESTClient().Get().AbsPath("/version").Do(ctx).Raw(); err != nil {
			errf("cannot get server version: %v", err)
		} else if err := json.Unmarshal(body, &sv); err != nil {
			errf("cannot decode server version: %v", err)
		} else {
			p.KubernetesVersion = sv.GitVersion
		}
	}

	dynamicClient, err := client.GetDynamicClient(configFlags)
	if err != nil {
		errf("cannot create dynamic client: %v", err)
		// Without a dynamic client no further detection is possible
		return p
	}

	// 2. OpenShift detection via ClusterVersion "version"
	cv, err := dynamicClient.Resource(clusterVersionGVR).Get(ctx, "version", metav1.GetOptions{})
	switch {
	case err == nil:
		p.IsOpenShift = true
		// Prefer the desired version; fall back to the latest completed history entry
		if desired, found, _ := unstructured.NestedString(cv.Object, "status", "desired", "version"); found && desired != "" {
			p.OpenShiftVersion = desired
		} else if history, found, _ := unstructured.NestedSlice(cv.Object, "status", "history"); found && len(history) > 0 {
			if entry, ok := history[0].(map[string]interface{}); ok {
				if v, _ := entry["version"].(string); v != "" {
					p.OpenShiftVersion = v
				}
			}
		}
	case apierrors.IsNotFound(err):
		// Not an OpenShift cluster — expected for upstream Kubernetes
	default:
		errf("cannot get cluster version: %v", err)
	}

	// 3. KubeVirt detection via KubeVirt CRs
	var kvProductVersion string
	kvList, err := dynamicClient.Resource(kubeVirtGVR).List(ctx, metav1.ListOptions{})
	switch {
	case err == nil && len(kvList.Items) > 0:
		p.KubeVirtInstalled = true
		// Use the first KubeVirt CR (clusters typically have exactly one)
		kv := &kvList.Items[0]
		p.KubeVirtNamespace = kv.GetNamespace()
		// Prefer the deployed component version; fall back to the operator version.
		// Digests (sha256:...) are not useful to display.
		if v, found, _ := unstructured.NestedString(kv.Object, "status", "observedKubeVirtVersion"); found && usableVersion(v) {
			p.KubeVirtVersion = v
		} else if v, found, _ := unstructured.NestedString(kv.Object, "status", "targetKubeVirtVersion"); found && usableVersion(v) {
			p.KubeVirtVersion = v
		} else if v, found, _ := unstructured.NestedString(kv.Object, "status", "operatorVersion"); found {
			p.KubeVirtVersion = v
		}
		if phase, found, _ := unstructured.NestedString(kv.Object, "status", "phase"); found {
			p.KubeVirtPhase = phase
		}
		// The HCO-managed KubeVirt CR carries the downstream product version
		if v, found, _ := unstructured.NestedString(kv.Object, "spec", "productVersion"); found {
			kvProductVersion = v
		}
	case err != nil && !apierrors.IsNotFound(err):
		errf("cannot list kubevirts: %v", err)
	}

	// 4. OpenShift Virtualization detection via HyperConverged CRs.
	// Requires OpenShift as downstream evidence: community HCO deployments on
	// upstream Kubernetes also create HyperConverged CRs.
	hcoList, err := dynamicClient.Resource(hyperConvergedGVR).List(ctx, metav1.ListOptions{})
	switch {
	case err == nil && len(hcoList.Items) > 0:
		if p.IsOpenShift {
			p.IsOpenShiftVirtualization = true
			p.OpenShiftVirtualizationVersion = hcoOperatorVersion(&hcoList.Items[0])
			if p.OpenShiftVirtualizationVersion == "" {
				p.OpenShiftVirtualizationVersion = hcoList.Items[0].GetLabels()["app.kubernetes.io/version"]
			}
			// The KubeVirt CR's productVersion is authoritative when set
			if kvProductVersion != "" {
				p.OpenShiftVirtualizationVersion = kvProductVersion
			}
		} else {
			klog.V(2).Infof("HyperConverged CRs found on a non-OpenShift cluster (community HCO?), skipping downstream detection")
		}
	case err != nil && !apierrors.IsNotFound(err):
		errf("cannot list hyperconvergeds: %v", err)
	}

	// 5. Fall back to the kubevirt-hyperconverged-operator CSV for the
	// downstream version (also detects OCP-V when the HyperConverged CR is unreadable)
	if p.IsOpenShift && p.OpenShiftVirtualizationVersion == "" {
		v, err := findOpenShiftVirtCSVVersion(ctx, dynamicClient)
		switch {
		case err == nil && v != "":
			p.IsOpenShiftVirtualization = true
			p.OpenShiftVirtualizationVersion = v
		case err != nil && !apierrors.IsNotFound(err):
			errf("cannot list clusterserviceversions: %v", err)
		}
	}

	return p
}

// hcoOperatorVersion returns the "operator" entry of status.versions of a
// HyperConverged CR ([{name: operator, version: x.y.z}]), or "" if missing.
func hcoOperatorVersion(hco *unstructured.Unstructured) string {
	versions, found, _ := unstructured.NestedSlice(hco.Object, "status", "versions")
	if !found {
		return ""
	}
	for _, item := range versions {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if name, _ := entry["name"].(string); name == "operator" {
			if v, _ := entry["version"].(string); v != "" {
				return v
			}
		}
	}
	return ""
}

// findOpenShiftVirtCSVVersion looks for the kubevirt-hyperconverged-operator CSV
// in any namespace and returns its spec.version, or "" if not found.
func findOpenShiftVirtCSVVersion(ctx context.Context, dynamicClient dynamic.Interface) (string, error) {
	csvList, err := dynamicClient.Resource(clusterServiceVersionGVR).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", err
	}
	for i := range csvList.Items {
		csv := &csvList.Items[i]
		name := csv.GetName()
		displayName, _, _ := unstructured.NestedString(csv.Object, "spec", "displayName")
		if strings.HasPrefix(name, "kubevirt-hyperconverged-operator.v") || displayName == "OpenShift Virtualization" {
			if v, found, _ := unstructured.NestedString(csv.Object, "spec", "version"); found && v != "" {
				return v, nil
			}
		}
	}
	return "", nil
}
