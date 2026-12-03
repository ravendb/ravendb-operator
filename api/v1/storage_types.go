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

package v1

import (
	corev1 "k8s.io/api/core/v1"
)

type StorageSpec struct {

	// +kubebuilder:validation:Required
	Data VolumeSpec `json:"data"`

	// +kubebuilder:validation:Optional
	Logs *LogsSpec `json:"logs,omitempty"`

	// +kubebuilder:validation:Optional
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Additional Volumes"
	AdditionalVolumes *[]AdditionalVolume `json:"additionalVolumes,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=Retain;Delete
	// +kubebuilder:default=Retain
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Volume Deletion Policy"
	DeletionPolicy VolumeDeletionPolicy `json:"deletionPolicy,omitempty"`
}

type VolumeDeletionPolicy string

const (
	VolumeDeletionPolicyRetain VolumeDeletionPolicy = "Retain"
	VolumeDeletionPolicyDelete VolumeDeletionPolicy = "Delete"
)

type VolumeSpec struct {
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^\d+(Ei|Pi|Ti|Gi|Mi|Ki)$`
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Volume Size"
	Size string `json:"size"`

	// +kubebuilder:validation:Optional
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="StorageClass"
	StorageClassName *string `json:"storageClassName,omitempty"`

	// +kubebuilder:validation:Optional
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Access Modes"
	AccessModes *[]string `json:"accessModes,omitempty"`

	// +kubebuilder:validation:Optional
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="VolumeAttributesClass"
	VolumeAttributesClassName *string `json:"volumeAttributesClassName,omitempty"`
}

type LogsSpec struct {
	// +kubebuilder:validation:Optional
	RavenDB *LogSettings `json:"ravendb,omitempty"`

	// +kubebuilder:validation:Optional
	Audit *LogSettings `json:"audit,omitempty"`
}

type LogSettings struct {
	VolumeSpec `json:",inline"`

	// +kubebuilder:validation:Optional
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Logs Path"
	Path *string `json:"path,omitempty"`
}

type AdditionalVolume struct {
	// +kubebuilder:validation:Required
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Additional Volume Name"
	Name string `json:"name"`

	// +kubebuilder:validation:Required
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Additional Volume Mount Path"
	MountPath string `json:"mountPath"`

	// +kubebuilder:validation:Optional
	SubPath *string `json:"subPath,omitempty"`

	// +kubebuilder:validation:Required
	VolumeSource VolumeSource `json:"volumeSource"`
}

type VolumeSource struct {
	// +kubebuilder:validation:Optional
	ConfigMap *corev1.ConfigMapVolumeSource `json:"configMap,omitempty"`

	// +kubebuilder:validation:Optional
	Secret *corev1.SecretVolumeSource `json:"secret,omitempty"`

	// +kubebuilder:validation:Optional
	PersistentVolumeClaim *corev1.PersistentVolumeClaimVolumeSource `json:"persistentVolumeClaim,omitempty"`
}
