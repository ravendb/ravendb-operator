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

package resource

import (
	"context"
	"testing"

	"ravendb-operator/pkg/common"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestRavenDBNodesTrustTheAdminCertificateFromTheirFirstStart(t *testing.T) {
	cluster := minimalCluster()

	sts, err := BuildStatefulSet(cluster, cluster.Spec.Nodes[0], "A9993E364706816ABA3E25717850C26C9CD0D89D")

	require.NoError(t, err)
	require.Contains(t, sts.Spec.Template.Spec.Containers[0].Env, corev1.EnvVar{
		Name:  "RAVEN_Security_WellKnownCertificates_Admin",
		Value: "A9993E364706816ABA3E25717850C26C9CD0D89D",
	})
}

func TestStatefulSetNeedsTheAdminCertificateSecret(t *testing.T) {
	cluster := minimalCluster()
	cluster.Namespace = "ravendb"
	reader := fake.NewClientBuilder().Build()

	_, err := NewStatefulSetBuilder(reader).Build(context.Background(), cluster, cluster.Spec.Nodes[0])

	require.ErrorContains(t, err, cluster.Spec.ClientCertSecretRef)
}

func TestBootstrapperDoesNotMountTheServerCertificate(t *testing.T) {
	job, err := BuildJob(minimalCluster())

	require.NoError(t, err)
	for _, volume := range job.Spec.Template.Spec.Volumes {
		require.NotEqual(t, common.CertVolumeName, volume.Name)
	}
}
