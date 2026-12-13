package charts

import (
	"strings"
	"testing"

	"github.com/gardener/gardener/pkg/chartrenderer"
	"k8s.io/apimachinery/pkg/version"
)

const ccmChart = InternalChartsPath + "/seed-controlplane/charts/hcloud-cloud-controller-manager"

func renderCCM(t *testing.T, values map[string]any) string {
	t.Helper()
	// Set by gardener for every shoot control plane chart.
	values["global"] = map[string]any{"genericTokenKubeconfigSecretName": "generic-token-kubeconfig"}
	r := chartrenderer.NewWithServerVersion(&version.Info{GitVersion: "v1.35.0"})
	rc, err := r.RenderEmbeddedFS(InternalChart, ccmChart, "ccm", "shoot--foo--bar", values)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return string(rc.Manifest())
}

// Shoots run Cilium in tunnel mode (vxlan) and need no Hetzner network routes.
// The route controller lists the routes about every 10 s per shoot and used up
// the project's API limit (3600/h per project). It stays off for every shoot,
// also when the pod network is private and node CIDRs are allocated.
func TestCCMNeverConfiguresCloudRoutes(t *testing.T) {
	for name, values := range map[string]map[string]any{
		"private pod network": {"kubernetesVersion": "1.35.0", "podNetwork": "10.240.0.0/16"},
		"no pod network":      {"kubernetesVersion": "1.35.0", "podNetwork": ""},
	} {
		t.Run(name, func(t *testing.T) {
			m := renderCCM(t, values)
			if n := strings.Count(m, "--configure-cloud-routes"); n != 1 {
				t.Errorf("want exactly one --configure-cloud-routes flag, got %d", n)
			}
			if !strings.Contains(m, "--configure-cloud-routes=false") {
				t.Errorf("CCM must run with --configure-cloud-routes=false")
			}
		})
	}
}

// Node CIDR allocation stays as before for a private pod network.
func TestCCMKeepsNodeCIDRAllocation(t *testing.T) {
	m := renderCCM(t, map[string]any{"kubernetesVersion": "1.35.0", "podNetwork": "10.240.0.0/16"})
	for _, arg := range []string{"--allocate-node-cidrs=true", "--cluster-cidr=10.240.0.0/16"} {
		if !strings.Contains(m, arg) {
			t.Errorf("missing %s", arg)
		}
	}
}
