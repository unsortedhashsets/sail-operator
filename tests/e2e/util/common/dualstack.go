//go:build e2e

// Copyright Istio Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package common

import (
	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/env"
	"github.com/istio-ecosystem/sail-operator/tests/e2e/util/kubectl"

	"istio.io/istio/pkg/ptr"
)

// IsDualStack reports whether the suite is running against a dual-stack cluster. IP_FAMILY is set
// by the caller of the suite (tests/e2e/common-operator-integ-suite.sh, which gets it from the
// Jenkins job's cluster detection), not probed from the cluster.
//
// Note that IP_FAMILY=ipv6 is deliberately not dual-stack: a single-stack IPv6 cluster has no IPv4
// to fall back to, so the control plane needs no extra configuration there.
func IsDualStack() bool {
	return env.Get("IP_FAMILY", "ipv4") == "dual"
}

// DualStackValues makes values produce a dual-stack control plane when the cluster is dual-stack,
// and returns them unchanged otherwise - so callers can wrap unconditionally.
//
// Control planes created from an Istio CR get these same settings from kubectl.CreateFromString.
// Installs that go through the install library bypass that hook entirely, so they have to opt in
// here. Without it a suite stands up a single-stack, IPv4-primary control plane on a dual-stack
// cluster and still passes, which is indistinguishable from real dual-stack coverage - the exact
// failure mode OSSM-15863 is about.
//
// A nil values is allowed and yields a values carrying only the dual-stack settings, so call sites
// that intentionally install with chart defaults do not acquire any other configuration.
// Existing pilot env vars and proxy metadata are preserved.
func DualStackValues(values *v1.Values) *v1.Values {
	if !IsDualStack() {
		return values
	}
	if values == nil {
		values = &v1.Values{}
	}

	// ipFamilyPolicy makes the istiod Service dual-stack; without it the Service is single-stack on
	// the cluster's primary family and the mesh only ever sees one family.
	if values.Pilot == nil {
		values.Pilot = &v1.PilotConfig{}
	}
	values.Pilot.IpFamilyPolicy = ptr.Of("RequireDualStack")

	// ISTIO_DUAL_STACK on istiod makes it generate dual-stack listeners/clusters; the same flag in
	// proxyMetadata is what gets it to the sidecars and gateways.
	if values.Pilot.Env == nil {
		values.Pilot.Env = map[string]string{}
	}
	values.Pilot.Env["ISTIO_DUAL_STACK"] = "true"

	if values.MeshConfig == nil {
		values.MeshConfig = &v1.MeshConfig{}
	}
	if values.MeshConfig.DefaultConfig == nil {
		values.MeshConfig.DefaultConfig = &v1.MeshConfigProxyConfig{}
	}
	if values.MeshConfig.DefaultConfig.ProxyMetadata == nil {
		values.MeshConfig.DefaultConfig.ProxyMetadata = map[string]string{}
	}
	values.MeshConfig.DefaultConfig.ProxyMetadata["ISTIO_DUAL_STACK"] = "true"

	// Log it: a silently applied (or silently skipped) mutation is exactly what made single-family
	// runs on dual-stack clusters indistinguishable from real coverage.
	kubectl.LogDualStack("install library values patched for dual-stack (ipFamilyPolicy=RequireDualStack)")
	return values
}
