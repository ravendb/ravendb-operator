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
	"fmt"

	ravendbv1 "ravendb-operator/api/v1"
	"ravendb-operator/pkg/common"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	client "sigs.k8s.io/controller-runtime/pkg/client"
)

type StatefulSetBuilder struct {
	reader client.Reader
}

func NewStatefulSetBuilder(reader client.Reader) PerNodeBuilder {
	return &StatefulSetBuilder{reader: reader}
}


func (b *StatefulSetBuilder) Build(ctx context.Context, cluster *ravendbv1.RavenDBCluster, node ravendbv1.RavenDBNode) (client.Object, error) {
	adminCertificateThumbprint, err := b.adminCertificateThumbprint(ctx, cluster)
	if err != nil {
		return nil, err
	}
	return BuildStatefulSet(cluster, node, adminCertificateThumbprint)
}

func (b *StatefulSetBuilder) adminCertificateThumbprint(ctx context.Context, cluster *ravendbv1.RavenDBCluster) (string, error) {
	var secret corev1.Secret
	key := client.ObjectKey{Namespace: cluster.Namespace, Name: cluster.Spec.ClientCertSecretRef}
	if err := b.reader.Get(ctx, key, &secret); err != nil {
		return "", fmt.Errorf("get admin client certificate secret %q: %w", key.Name, err)
	}

	certificate, err := common.ClientCertificate(secret)
	if err != nil {
		return "", err
	}
	return common.CertificateThumbprint(certificate), nil
}


func BuildStatefulSet(cluster *ravendbv1.RavenDBCluster, node ravendbv1.RavenDBNode, adminCertificateThumbprint string) (*appsv1.StatefulSet, error) {
	stsName := common.NodeResourceName(node.Tag)

	replicas := int32(common.NumOfReplicas)
	labels := buildStatefulsetLabels(cluster, node)
	selector := &metav1.LabelSelector{MatchLabels: buildStatefulsetSelector(node)}
	annotations := buildStatefulsetAnnotations()
	ports := buildPorts()

	volumeClaims := BuildPVCs(cluster)
	volumes := buildVolumes(cluster, node)
	volumeMounts := buildVolumeMounts(cluster)

	envVars, _ := buildEnvVars(cluster, node, adminCertificateThumbprint)

	ipp := corev1.PullPolicy(cluster.Spec.ImagePullPolicy)

	containers := buildContainers(cluster.Spec.Image, envVars, ports, volumeMounts, ipp, cluster)

	affinity := buildAWSNodeAffinity(cluster, node.Tag)


	sts := &appsv1.StatefulSet{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "apps/v1",
			Kind:       "StatefulSet",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:        stsName,
			Namespace:   cluster.Namespace,
			Labels:      labels,
			Annotations: annotations,
		},
		Spec: appsv1.StatefulSetSpec{
			ServiceName: common.App,
			Replicas:    &replicas,
			Selector:    selector,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: buildPodTemplateObjectMeta(labels),
				Spec: corev1.PodSpec{
					Containers:                containers,
					Volumes:                   volumes,
					Affinity:                  affinity,
					NodeSelector:              buildNodeSelector(cluster),
					Tolerations:               buildTolerations(cluster),
					TopologySpreadConstraints: buildTopologySpreadConstraints(cluster),
					ServiceAccountName:        common.RavenDbNodeServiceAccount,

					// Treat port 443 as unprivileged so RavenDB needs no capability.
					SecurityContext: buildPodSecurityContext(corev1.Sysctl{
						Name:  "net.ipv4.ip_unprivileged_port_start",
						Value: "0",
					}),
				},
			},
			VolumeClaimTemplates:                 volumeClaims,
			PersistentVolumeClaimRetentionPolicy: buildVolumeClaimRetentionPolicy(cluster),
		},
	}

	return sts, nil
}

func buildVolumeClaimRetentionPolicy(cluster *ravendbv1.RavenDBCluster) *appsv1.StatefulSetPersistentVolumeClaimRetentionPolicy {
	whenDeleted := appsv1.RetainPersistentVolumeClaimRetentionPolicyType
	if cluster.Spec.StorageSpec.DeletionPolicy == ravendbv1.VolumeDeletionPolicyDelete {
		whenDeleted = appsv1.DeletePersistentVolumeClaimRetentionPolicyType
	}

	return &appsv1.StatefulSetPersistentVolumeClaimRetentionPolicy{
		WhenDeleted: whenDeleted,
		WhenScaled:  appsv1.RetainPersistentVolumeClaimRetentionPolicyType,
	}
}


func buildContainers(image string, env []corev1.EnvVar, ports []corev1.ContainerPort, mounts []corev1.VolumeMount, ipp corev1.PullPolicy, cluster *ravendbv1.RavenDBCluster) []corev1.Container {
	rdbContainer := BuildRavenDBContainer(image, env, ports, mounts, ipp, ravenDBResources(cluster))

	// TODO: might use sidecars later
	// sideCarContainers := BuildSidecarContainers(cluster.Spec.Sidecars, nil)
	// containers := append([]corev1.Container{rdbContainer}, sideCarContainers...)
	// return containers

	return []corev1.Container{rdbContainer}

}



func buildStatefulsetSelector(node ravendbv1.RavenDBNode) map[string]string {
	return map[string]string{
		common.LabelNodeTag: node.Tag}
}


func buildStatefulsetLabels(cluster *ravendbv1.RavenDBCluster, node ravendbv1.RavenDBNode) map[string]string {
	return map[string]string{
		common.LabelAppName:   common.App,
		common.LabelManagedBy: common.Manager,
		common.LabelInstance:  cluster.Name,
		common.LabelNodeTag:   node.Tag,
	}
}

func buildStatefulsetAnnotations() map[string]string {
	return map[string]string{
		common.IngressSSLPassthroughAnnotation: "true",
	}
}


func buildEnvVars(cluster *ravendbv1.RavenDBCluster, node ravendbv1.RavenDBNode, adminCertificateThumbprint string) ([]corev1.EnvVar, error) {
	env := common.BuildCommonEnvVars(cluster, node)

	switch cluster.Spec.Mode {

	case ravendbv1.ModeLetsEncrypt:
		env = append(env, common.BuildSecureLetsEncryptEnvVars(cluster)...)

	case ravendbv1.ModeNone:
		env = append(env, common.BuildSecureEnvVars(cluster)...)
	}

	env = append(env, common.BuildWellKnownAdminEnvVar(adminCertificateThumbprint))

	env = append(env, common.BuildAdditionalEnvVars(cluster)...)

	env = append(env, corev1.EnvVar{
		Name: "POD_NAMESPACE",
		ValueFrom: &corev1.EnvVarSource{
			FieldRef: &corev1.ObjectFieldSelector{
				FieldPath: "metadata.namespace",
			},
		},
	})

	return env, nil
}

func buildPorts() []corev1.ContainerPort {
	return []corev1.ContainerPort{
		{Name: common.HttpsPortName, ContainerPort: 443},
		{Name: common.TcpPortName, ContainerPort: 38888},
	}
}


func buildVolumes(cluster *ravendbv1.RavenDBCluster, node ravendbv1.RavenDBNode) []corev1.Volume {

	var volumes []corev1.Volume
	var certSecret *string

	switch cluster.Spec.Mode {

	case ravendbv1.ModeLetsEncrypt:
		if node.CertSecretRef != nil {
			certSecret = node.CertSecretRef
		}

	case ravendbv1.ModeNone:
		if cluster.Spec.ClusterCertSecretRef != nil {
			certSecret = cluster.Spec.ClusterCertSecretRef
		}
	}

	volumes = append(volumes, buildPVCVolume(common.DataVolumeName))
	volumes = append(volumes, buildSecretVolume(common.CertVolumeName, *certSecret))
	volumes = append(volumes, buildSecretVolume(common.LicenseVolumeName, cluster.Spec.LicenseSecretRef))

	// certs scripts
	volumes = append(volumes, buildConfigMapVolume(
		common.CertHookVolumeName,
		common.CertHookConfigMap,
		map[string]string{
			common.UpdateCertHookKey: common.UpdateCertHookKey,
			common.GetCertHookKey:    common.GetCertHookKey,
		},
		common.ConfigMapExecMode,
	))

	if cluster.Spec.StorageSpec.Logs != nil {
		if cluster.Spec.StorageSpec.Logs.RavenDB != nil {
			volumes = append(volumes, buildPVCVolume(common.LogsVolumeName))
		}
		if cluster.Spec.StorageSpec.Logs.Audit != nil {
			volumes = append(volumes, buildPVCVolume(common.AuditVolumeName))
		}
	}

	if cluster.Spec.StorageSpec.AdditionalVolumes != nil {
		volumes = append(volumes, buildAdditionalVolumes(*cluster.Spec.StorageSpec.AdditionalVolumes)...)
	}

	return volumes
}


func buildVolumeMounts(cluster *ravendbv1.RavenDBCluster) []corev1.VolumeMount {
	vMounts := []corev1.VolumeMount{
		buildVolumeMount(common.DataVolumeName, common.DataMountPath),
		buildVolumeMount(common.CertVolumeName, common.CertMountPath),
		buildVolumeMount(common.LicenseVolumeName, common.LicenseMountPath),
	}

	getCertScriptMount := buildVolumeMount(common.CertHookVolumeName, common.GetCertScriptPath)
	getCertScriptMount.SubPath = common.GetCertHookKey
	getCertScriptMount.ReadOnly = true

	updateCertScriptMount := buildVolumeMount(common.CertHookVolumeName, common.UpdateCertScriptPath)
	updateCertScriptMount.SubPath = common.UpdateCertHookKey
	updateCertScriptMount.ReadOnly = true

	vMounts = append(vMounts, updateCertScriptMount, getCertScriptMount)

	if logs := cluster.Spec.StorageSpec.Logs; logs != nil {
		if logs.RavenDB != nil {
			path := common.LogsMountPath
			if logs.RavenDB.Path != nil {
				path = *logs.RavenDB.Path
			}
			vMounts = append(vMounts, buildVolumeMount(common.LogsVolumeName, path))
		}

		if logs.Audit != nil {
			path := common.AuditMountPath
			if logs.Audit.Path != nil {
				path = *logs.Audit.Path
			}
			vMounts = append(vMounts, buildVolumeMount(common.AuditVolumeName, path))
		}
	}

	if cluster.Spec.StorageSpec.AdditionalVolumes != nil {
		for _, av := range *cluster.Spec.StorageSpec.AdditionalVolumes {
			mount := corev1.VolumeMount{
				Name:      av.Name,
				MountPath: av.MountPath,
			}
			if av.SubPath != nil {
				mount.SubPath = *av.SubPath
			}
			vMounts = append(vMounts, mount)
		}
	}

	return vMounts
}


func BuildPVCs(cluster *ravendbv1.RavenDBCluster) []corev1.PersistentVolumeClaim {
	var pvcs []corev1.PersistentVolumeClaim

	data := cluster.Spec.StorageSpec.Data
	pvcs = append(pvcs, buildPersistentVolumeClaim(
		common.DataVolumeName,
		data.Size,
		data.StorageClassName,
		data.AccessModes,
		data.VolumeAttributesClassName,
	))

	logs := cluster.Spec.StorageSpec.Logs
	if logs != nil {
		if logs.RavenDB != nil {
			pvcs = append(pvcs, buildPersistentVolumeClaim(
				common.LogsVolumeName,
				logs.RavenDB.Size,
				logs.RavenDB.StorageClassName,
				logs.RavenDB.AccessModes,
				logs.RavenDB.VolumeAttributesClassName,
			))
		}

		if logs.Audit != nil {
			pvcs = append(pvcs, buildPersistentVolumeClaim(
				common.AuditVolumeName,
				logs.Audit.Size,
				logs.Audit.StorageClassName,
				logs.Audit.AccessModes,
				logs.Audit.VolumeAttributesClassName,
			))
		}
	}

	return pvcs
}


func buildAWSNodeAffinity(cluster *ravendbv1.RavenDBCluster, tag string) *corev1.Affinity {
	if cluster.Spec.ExternalAccessConfiguration == nil ||

		cluster.Spec.ExternalAccessConfiguration.Type != ravendbv1.ExternalAccessTypeAWS ||
		cluster.Spec.ExternalAccessConfiguration.AWSExternalAccess == nil {
		return nil
	}

	var matchExpressions []corev1.NodeSelectorRequirement
	for _, mapping := range cluster.Spec.ExternalAccessConfiguration.AWSExternalAccess.NodeMappings {
		if mapping.Tag == tag {
			matchExpressions = append(matchExpressions, corev1.NodeSelectorRequirement{
				Key:      common.TopologyZoneLabel,
				Operator: corev1.NodeSelectorOpIn,
				Values:   []string{mapping.AvailabilityZone},
			})
			break
		}
	}

	if len(matchExpressions) == 0 {
		return nil
	}

	return &corev1.Affinity{
		NodeAffinity: &corev1.NodeAffinity{
			RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
				NodeSelectorTerms: []corev1.NodeSelectorTerm{
					{
						MatchExpressions: matchExpressions,
					},
				},
			},
		},
	}
}
