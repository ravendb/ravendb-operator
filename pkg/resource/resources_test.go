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
	apiresource "k8s.io/apimachinery/pkg/api/resource"
)

func TestRavenDBContainerHasNoResourcesWhenSpecOmitsThem(t *testing.T) {
	cluster := minimalCluster()

	sts, err := BuildStatefulSet(cluster, cluster.Spec.Nodes[0], "")

	require.NoError(t, err)
	require.Empty(t, sts.Spec.Template.Spec.Containers[0].Resources.Requests)
	require.Empty(t, sts.Spec.Template.Spec.Containers[0].Resources.Limits)
}

func TestRavenDBContainerUsesSpecResources(t *testing.T) {
	cluster := minimalCluster()
	declared := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    apiresource.MustParse("500m"),
			corev1.ResourceMemory: apiresource.MustParse("1Gi"),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceMemory: apiresource.MustParse("2Gi"),
		},
	}
	cluster.Spec.Resources = &declared

	sts, err := BuildStatefulSet(cluster, cluster.Spec.Nodes[0], "")

	require.NoError(t, err)
	require.Equal(t, declared, sts.Spec.Template.Spec.Containers[0].Resources)
}

func TestBootstrapperContainerRequestsResources(t *testing.T) {
	job, err := BuildJob(minimalCluster())

	require.NoError(t, err)
	resources := job.Spec.Template.Spec.Containers[0].Resources
	require.True(t, resources.Requests.Cpu().Equal(apiresource.MustParse(common.BootstrapperCPURequest)))
	require.True(t, resources.Requests.Memory().Equal(apiresource.MustParse(common.BootstrapperMemoryRequest)))
	require.True(t, resources.Limits.Memory().Equal(apiresource.MustParse(common.BootstrapperMemoryLimit)))
}
