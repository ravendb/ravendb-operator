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
	"ravendb-operator/pkg/common"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func buildPodTemplateObjectMeta(labels map[string]string) metav1.ObjectMeta {
	return metav1.ObjectMeta{
		Labels: labels,
		Annotations: map[string]string{
			common.PodTemplateRevisionAnnotation: common.CurrentPodTemplateRevision,
		},
	}
}

func buildContainerSecurityContext() *corev1.SecurityContext {
	return &corev1.SecurityContext{
		RunAsNonRoot:             ptr.To(true),
		RunAsUser:                ptr.To(common.RavenDBUID),
		RunAsGroup:               ptr.To(common.RavenDBGID),
		AllowPrivilegeEscalation: ptr.To(false),
		Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
		SeccompProfile:           &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
	}
}

func buildPodSecurityContext(sysctls ...corev1.Sysctl) *corev1.PodSecurityContext {
	fsGroupChangePolicy := corev1.FSGroupChangeOnRootMismatch

	return &corev1.PodSecurityContext{
		RunAsNonRoot:        ptr.To(true),
		RunAsUser:           ptr.To(common.RavenDBUID),
		RunAsGroup:          ptr.To(common.RavenDBGID),
		FSGroup:             ptr.To(common.RavenDBGID),
		FSGroupChangePolicy: &fsGroupChangePolicy,
		SeccompProfile:      &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
		Sysctls:             sysctls,
	}
}
