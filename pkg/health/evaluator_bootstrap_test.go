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

package health

import (
	"testing"

	ravendbv1 "ravendb-operator/api/v1"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func bootstrapConditionFor(job JobFact) conditionResult {
	return (&evaluator{}).evalBootstrap(&ravendbv1.RavenDBCluster{}, &ResourceFacts{Jobs: []JobFact{job}})
}

func TestBootstrapIsStillRunningWhileTheJobRetriesAFailedAttempt(t *testing.T) {
	result := bootstrapConditionFor(JobFact{Active: 1, Failed: 2})

	require.Equal(t, metav1.ConditionFalse, result.status)
	require.Equal(t, ravendbv1.ReasonBootstrapJobRunning, result.reason)
}

func TestBootstrapFailsOnceTheJobGivesUpRetrying(t *testing.T) {
	result := bootstrapConditionFor(JobFact{Failed: 4, GaveUpRetrying: true})

	require.Equal(t, metav1.ConditionFalse, result.status)
	require.Equal(t, ravendbv1.ReasonBootstrapFailed, result.reason)
}

func TestBootstrapCompletesWhenTheJobSucceeds(t *testing.T) {
	result := bootstrapConditionFor(JobFact{Failed: 1, Succeeded: true, Completed: true})

	require.Equal(t, metav1.ConditionTrue, result.status)
	require.Equal(t, ravendbv1.ReasonCompleted, result.reason)
}
