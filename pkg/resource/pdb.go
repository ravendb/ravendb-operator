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

	ravendbv1 "ravendb-operator/api/v1"
	"ravendb-operator/pkg/common"

	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	client "sigs.k8s.io/controller-runtime/pkg/client"
)

type PodDisruptionBudgetBuilder struct{}

func NewPodDisruptionBudgetBuilder() PerClusterBuilder {
	return &PodDisruptionBudgetBuilder{}
}

func (b *PodDisruptionBudgetBuilder) Build(ctx context.Context, cluster *ravendbv1.RavenDBCluster) (client.Object, error) {
	return BuildPodDisruptionBudget(cluster), nil
}

func BuildPodDisruptionBudget(cluster *ravendbv1.RavenDBCluster) *policyv1.PodDisruptionBudget {
	oneNodeAtATime := intstr.FromInt32(1)
	evictUnhealthyPodsFreely := policyv1.AlwaysAllow

	return &policyv1.PodDisruptionBudget{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "policy/v1",
			Kind:       "PodDisruptionBudget",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      common.RavenDbDisruptionBudget,
			Namespace: cluster.Namespace,
			Labels: map[string]string{
				common.LabelAppName:   common.App,
				common.LabelManagedBy: common.Manager,
				common.LabelInstance:  cluster.Name,
			},
		},
		Spec: policyv1.PodDisruptionBudgetSpec{
			MaxUnavailable:             &oneNodeAtATime,
			Selector:                   RavenDBNodePodsSelector(cluster),
			UnhealthyPodEvictionPolicy: &evictUnhealthyPodsFreely,
		},
	}
}
