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
	ravendbv1 "ravendb-operator/api/v1"
	"ravendb-operator/pkg/common"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func RavenDBNodePodsSelector(cluster *ravendbv1.RavenDBCluster) *metav1.LabelSelector {
	return &metav1.LabelSelector{
		MatchLabels: map[string]string{
			common.LabelAppName:  common.App,
			common.LabelInstance: cluster.Name,
		},
		MatchExpressions: []metav1.LabelSelectorRequirement{
			{Key: common.LabelNodeTag, Operator: metav1.LabelSelectorOpExists},
		},
	}
}

func buildNodeSelector(cluster *ravendbv1.RavenDBCluster) map[string]string {
	if cluster.Spec.Scheduling == nil {
		return nil
	}
	return cluster.Spec.Scheduling.NodeSelector
}

func buildTolerations(cluster *ravendbv1.RavenDBCluster) []corev1.Toleration {
	if cluster.Spec.Scheduling == nil {
		return nil
	}
	return cluster.Spec.Scheduling.Tolerations
}

func buildTopologySpreadConstraints(cluster *ravendbv1.RavenDBCluster) []corev1.TopologySpreadConstraint {
	if cluster.Spec.Scheduling == nil || len(cluster.Spec.Scheduling.TopologySpreadConstraints) == 0 {
		return []corev1.TopologySpreadConstraint{
			spreadAsEvenlyAsPossible(cluster, corev1.LabelHostname),
			spreadAsEvenlyAsPossible(cluster, corev1.LabelTopologyZone),
		}
	}

	declared := cluster.Spec.Scheduling.TopologySpreadConstraints
	constraints := make([]corev1.TopologySpreadConstraint, 0, len(declared))
	for _, declaredConstraint := range declared {
		constraint := *declaredConstraint.DeepCopy()
		if constraint.LabelSelector == nil {
			constraint.LabelSelector = RavenDBNodePodsSelector(cluster)
		}
		constraints = append(constraints, constraint)
	}
	return constraints
}

func spreadAsEvenlyAsPossible(cluster *ravendbv1.RavenDBCluster, topologyKey string) corev1.TopologySpreadConstraint {
	return corev1.TopologySpreadConstraint{
		MaxSkew:           1,
		TopologyKey:       topologyKey,
		WhenUnsatisfiable: corev1.ScheduleAnyway,
		LabelSelector:     RavenDBNodePodsSelector(cluster),
	}
}
