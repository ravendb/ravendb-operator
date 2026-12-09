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
	apiresource "k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/util/intstr"
)

type ContainerBuilder struct{}

func NewContainerBuilder() *ContainerBuilder {
	return &ContainerBuilder{}
}

func BuildRavenDBContainer(image string, env []corev1.EnvVar, ports []corev1.ContainerPort, mounts []corev1.VolumeMount, ipp corev1.PullPolicy, resources corev1.ResourceRequirements) corev1.Container {
	return corev1.Container{
		Name:            common.App,
		Image:           image,
		Env:             env,
		Ports:           ports,
		VolumeMounts:    mounts,
		ImagePullPolicy: ipp,
		Resources:       resources,
		ReadinessProbe:  ravenDBReadinessProbe(),
		SecurityContext: buildContainerSecurityContext(),
	}
}

func ravenDBReadinessProbe() *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			HTTPGet: &corev1.HTTPGetAction{
				Path:   common.RavenDBAlivePath,
				Port:   intstr.FromString(common.HttpsPortName),
				Scheme: corev1.URISchemeHTTPS,
			},
		},
		PeriodSeconds:    10,
		TimeoutSeconds:   5,
		FailureThreshold: 3,
	}
}

func ravenDBResources(cluster *ravendbv1.RavenDBCluster) corev1.ResourceRequirements {
	if cluster.Spec.Resources == nil {
		return corev1.ResourceRequirements{}
	}
	return *cluster.Spec.Resources
}

func bootstrapperResources() corev1.ResourceRequirements {
	return corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    apiresource.MustParse(common.BootstrapperCPURequest),
			corev1.ResourceMemory: apiresource.MustParse(common.BootstrapperMemoryRequest),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceMemory: apiresource.MustParse(common.BootstrapperMemoryLimit),
		},
	}
}

func BuildClusterBootstrapperContainer(image string, vMounts []corev1.VolumeMount, env []corev1.EnvVar) corev1.Container {
	return corev1.Container{
		Name:    "ravendb-cluster-initializer",
		Image:   image,
		Command: []string{"/bin/sh", "-c"},
		Args: []string{`
			echo ">> Starting RavenDB cluster bootstrapper..."
			/ravendb/scripts/check-nodes-discoverability.sh &&
			/ravendb/scripts/init-cluster.sh
		`},
		VolumeMounts:    vMounts,
		Env:             env,
		Resources:       bootstrapperResources(),
		SecurityContext: buildContainerSecurityContext(),
	}
}

// TODO: might use sidecars later
// func BuildSidecarContainers(sidecars []ravendbv1.Sidecar, additionalMounts []corev1.VolumeMount) []corev1.Container {
// 	var containers []corev1.Container

// 	for _, s := range sidecars {
// 		container := corev1.Container{
// 			Name:      s.Name,
// 			Image:     s.Image,
// 			Command:   s.Command,
// 			Env:       s.Env,
// 			Ports:     s.Ports,
// 			Resources: getResourcesOrEmpty(s.Resources),
// 		}
// 		containers = append(containers, container)
// 	}
// 	return containers
// }

// func getResourcesOrEmpty(res *corev1.ResourceRequirements) corev1.ResourceRequirements {
// 	if res == nil {
// 		return corev1.ResourceRequirements{}
// 	}
// 	return *res
// }
