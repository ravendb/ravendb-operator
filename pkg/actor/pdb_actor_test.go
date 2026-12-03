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

package actor

import (
	"context"
	"testing"

	ravendbv1 "ravendb-operator/api/v1"
	"ravendb-operator/pkg/resource"

	"github.com/stretchr/testify/require"
	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

type recordingApplyClient struct {
	client.Client
	applied client.Object
}

func (c *recordingApplyClient) Patch(_ context.Context, object client.Object, _ client.Patch, _ ...client.PatchOption) error {
	c.applied = object.DeepCopyObject().(client.Object)
	return nil
}

func TestPodDisruptionBudgetActorAppliesABudgetOwnedByTheCluster(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, ravendbv1.AddToScheme(scheme))
	require.NoError(t, policyv1.AddToScheme(scheme))
	cluster := &ravendbv1.RavenDBCluster{
		TypeMeta:   metav1.TypeMeta{APIVersion: ravendbv1.GroupVersion.String(), Kind: "RavenDBCluster"},
		ObjectMeta: metav1.ObjectMeta{Name: "ravendb", Namespace: "databases", UID: "cluster-uid"},
	}
	kc := &recordingApplyClient{Client: fake.NewClientBuilder().WithScheme(scheme).Build()}
	budgetActor := NewPodDisruptionBudgetActor(resource.NewPodDisruptionBudgetBuilder())

	require.True(t, budgetActor.ShouldAct(cluster))
	_, err := budgetActor.Act(context.Background(), cluster, kc, scheme)

	require.NoError(t, err)
	budget, ok := kc.applied.(*policyv1.PodDisruptionBudget)
	require.True(t, ok, "the actor must apply a PodDisruptionBudget")
	require.Len(t, budget.OwnerReferences, 1)
	require.Equal(t, "cluster-uid", string(budget.OwnerReferences[0].UID))
	require.Equal(t, 1, budget.Spec.MaxUnavailable.IntValue())
}
