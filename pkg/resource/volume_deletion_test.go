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

	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
)

func retentionPolicyFor(t *testing.T, policy ravendbv1.VolumeDeletionPolicy) *appsv1.StatefulSetPersistentVolumeClaimRetentionPolicy {
	t.Helper()
	cluster := minimalCluster()
	cluster.Spec.StorageSpec.DeletionPolicy = policy
	sts, err := BuildStatefulSet(cluster, cluster.Spec.Nodes[0], "")
	require.NoError(t, err)
	require.NotNil(t, sts.Spec.PersistentVolumeClaimRetentionPolicy)
	return sts.Spec.PersistentVolumeClaimRetentionPolicy
}

func TestVolumesOutliveTheClusterByDefault(t *testing.T) {
	for _, policy := range []ravendbv1.VolumeDeletionPolicy{"", ravendbv1.VolumeDeletionPolicyRetain} {
		retention := retentionPolicyFor(t, policy)

		require.Equal(t, appsv1.RetainPersistentVolumeClaimRetentionPolicyType, retention.WhenDeleted)
		require.Equal(t, appsv1.RetainPersistentVolumeClaimRetentionPolicyType, retention.WhenScaled)
	}
}

func TestDeletePolicyRemovesVolumesWithTheCluster(t *testing.T) {
	retention := retentionPolicyFor(t, ravendbv1.VolumeDeletionPolicyDelete)

	require.Equal(t, appsv1.DeletePersistentVolumeClaimRetentionPolicyType, retention.WhenDeleted)
	require.Equal(t, appsv1.RetainPersistentVolumeClaimRetentionPolicyType, retention.WhenScaled)
}
