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

	ravendbv1 "ravendb-operator/api/v1"
	"ravendb-operator/pkg/common"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

func podSpecOf(t *testing.T, cluster *ravendbv1.RavenDBCluster) corev1.PodSpec {
	t.Helper()
	sts, err := BuildStatefulSet(cluster, cluster.Spec.Nodes[0], "")
	require.NoError(t, err)
	return sts.Spec.Template.Spec
}

func requireSelectsOnlyRavenDBNodePods(t *testing.T, cluster *ravendbv1.RavenDBCluster, selector *metav1.LabelSelector) {
	t.Helper()
	parsed, err := metav1.LabelSelectorAsSelector(selector)
	require.NoError(t, err)

	sts, err := BuildStatefulSet(cluster, cluster.Spec.Nodes[0], "")
	require.NoError(t, err)
	job, err := BuildJob(cluster)
	require.NoError(t, err)

	require.True(t, parsed.Matches(labels.Set(sts.Spec.Template.Labels)), "selector must match RavenDB node pods")
	require.False(t, parsed.Matches(labels.Set(job.Spec.Template.Labels)), "selector must not match the bootstrapper pod")
}

func TestRavenDBPodsSpreadAcrossHostsAndZonesByDefault(t *testing.T) {
	cluster := minimalCluster()
	cluster.Name = "ravendb"

	constraints := podSpecOf(t, cluster).TopologySpreadConstraints

	require.Len(t, constraints, 2)
	require.Equal(t, corev1.LabelHostname, constraints[0].TopologyKey)
	require.Equal(t, corev1.LabelTopologyZone, constraints[1].TopologyKey)
	for _, constraint := range constraints {
		require.EqualValues(t, 1, constraint.MaxSkew)
		require.Equal(t, corev1.ScheduleAnyway, constraint.WhenUnsatisfiable)
		requireSelectsOnlyRavenDBNodePods(t, cluster, constraint.LabelSelector)
	}
}

func TestDeclaredTopologySpreadConstraintsReplaceTheDefaults(t *testing.T) {
	cluster := minimalCluster()
	cluster.Name = "ravendb"
	ownSelector := &metav1.LabelSelector{MatchLabels: map[string]string{"team": "orders"}}
	cluster.Spec.Scheduling = &ravendbv1.SchedulingSpec{
		TopologySpreadConstraints: []corev1.TopologySpreadConstraint{
			{MaxSkew: 1, TopologyKey: corev1.LabelHostname, WhenUnsatisfiable: corev1.DoNotSchedule},
			{MaxSkew: 2, TopologyKey: corev1.LabelTopologyZone, WhenUnsatisfiable: corev1.ScheduleAnyway, LabelSelector: ownSelector},
		},
	}

	constraints := podSpecOf(t, cluster).TopologySpreadConstraints

	require.Len(t, constraints, 2)
	require.Equal(t, corev1.DoNotSchedule, constraints[0].WhenUnsatisfiable)
	requireSelectsOnlyRavenDBNodePods(t, cluster, constraints[0].LabelSelector)
	require.Equal(t, ownSelector, constraints[1].LabelSelector)
	require.Nil(t, cluster.Spec.Scheduling.TopologySpreadConstraints[0].LabelSelector, "the declared spec must not be mutated")
}

func TestNodeSelectorAndTolerationsReachTheRavenDBPods(t *testing.T) {
	cluster := minimalCluster()
	nodeSelector := map[string]string{"node-pool": "databases"}
	tolerations := []corev1.Toleration{
		{Key: "dedicated", Operator: corev1.TolerationOpEqual, Value: "ravendb", Effect: corev1.TaintEffectNoSchedule},
	}
	cluster.Spec.Scheduling = &ravendbv1.SchedulingSpec{NodeSelector: nodeSelector, Tolerations: tolerations}

	podSpec := podSpecOf(t, cluster)

	require.Equal(t, nodeSelector, podSpec.NodeSelector)
	require.Equal(t, tolerations, podSpec.Tolerations)
}

func TestRavenDBNodePodsSelectorIsScopedToTheCluster(t *testing.T) {
	cluster := minimalCluster()
	cluster.Name = "orders"
	parsed, err := metav1.LabelSelectorAsSelector(RavenDBNodePodsSelector(cluster))
	require.NoError(t, err)

	otherClusterPod := labels.Set{
		common.LabelAppName:  common.App,
		common.LabelInstance: "billing",
		common.LabelNodeTag:  "a",
	}

	require.False(t, parsed.Matches(otherClusterPod))
}
