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
	"testing"

	"ravendb-operator/pkg/common"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
)

func TestRavenDBContainerIsReadyOnceTheServerAnswersAlive(t *testing.T) {
	cluster := minimalCluster()

	sts, err := BuildStatefulSet(cluster, cluster.Spec.Nodes[0], "")

	require.NoError(t, err)
	container := sts.Spec.Template.Spec.Containers[0]
	require.NotNil(t, container.ReadinessProbe)
	require.NotNil(t, container.ReadinessProbe.HTTPGet)
	require.Equal(t, common.RavenDBAlivePath, container.ReadinessProbe.HTTPGet.Path)
	require.Equal(t, corev1.URISchemeHTTPS, container.ReadinessProbe.HTTPGet.Scheme)
	require.Equal(t, common.HttpsPortName, container.ReadinessProbe.HTTPGet.Port.String())
	require.Nil(t, container.LivenessProbe)
	require.True(t, containerExposesPort(container, common.HttpsPortName))
}

func TestNodeServiceKeepsRoutingToNodesThatAreNotReady(t *testing.T) {
	cluster := minimalCluster()

	svc, err := BuildService(cluster, cluster.Spec.Nodes[0])

	require.NoError(t, err)
	require.True(t, svc.Spec.PublishNotReadyAddresses)
}

func containerExposesPort(container corev1.Container, name string) bool {
	for _, port := range container.Ports {
		if port.Name == name {
			return true
		}
	}
	return false
}
