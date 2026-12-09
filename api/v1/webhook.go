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
	"context"

	"ravendb-operator/pkg/webhook"
	"ravendb-operator/pkg/webhook/validator"

	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

var ravendbclusterlog = logf.Log.WithName("ravendbcluster-resource")

func (r *RavenDBCluster) SetupWebhookWithManager(mgr ctrl.Manager) error {
	validator.Register(validator.NewImageValidator(mgr.GetClient()))
	validator.Register(validator.NewGeneralValidator(mgr.GetClient()))
	validator.Register(validator.NewNodeValidator(mgr.GetClient()))
	validator.Register(validator.NewEaValidator(mgr.GetClient()))
	validator.Register(validator.NewStorageValidator(mgr.GetClient()))
	validator.Register(validator.NewSingleClusterPerNamespaceValidator(mgr.GetClient()))

	return ctrl.NewWebhookManagedBy(mgr, r).
		WithValidator(clusterValidator{}).
		WithDefaulter(clusterDefaulter{}).
		Complete()
}

// +kubebuilder:webhook:path=/validate-ravendb-ravendb-io-v1-ravendbcluster,mutating=false,failurePolicy=fail,sideEffects=None,groups=ravendb.ravendb.io,resources=ravendbclusters,verbs=create;update,versions=v1,name=vravendbcluster.kb.io,admissionReviewVersions=v1

type clusterValidator struct{}

var _ admission.Validator[*RavenDBCluster] = clusterValidator{}

func (clusterValidator) ValidateCreate(ctx context.Context, cluster *RavenDBCluster) (admission.Warnings, error) {
	ravendbclusterlog.Info("validate create", "name", cluster.Name)
	return nil, webhook.ValidateCreate(ctx, cluster)
}

func (clusterValidator) ValidateUpdate(ctx context.Context, oldCluster, newCluster *RavenDBCluster) (admission.Warnings, error) {
	ravendbclusterlog.Info("validate update", "name", newCluster.Name)
	return nil, webhook.ValidateUpdate(ctx, oldCluster, newCluster)
}

func (clusterValidator) ValidateDelete(_ context.Context, cluster *RavenDBCluster) (admission.Warnings, error) {
	ravendbclusterlog.Info("validate delete", "name", cluster.Name)
	return nil, nil
}

// +kubebuilder:webhook:path=/mutate-ravendb-ravendb-io-v1-ravendbcluster,mutating=true,failurePolicy=fail,sideEffects=None,groups=ravendb.ravendb.io,resources=ravendbclusters,verbs=create;update,versions=v1,name=mravendbcluster.kb.io,admissionReviewVersions=v1

type clusterDefaulter struct{}

var _ admission.Defaulter[*RavenDBCluster] = clusterDefaulter{}

func (clusterDefaulter) Default(_ context.Context, cluster *RavenDBCluster) error {
	ravendbclusterlog.Info("mutate default", "name", cluster.Name)
	if err := webhook.Default(cluster); err != nil {
		ravendbclusterlog.Error(err, "mutation failed")
	}
	return nil
}
