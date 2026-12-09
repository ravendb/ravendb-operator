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

package common

import (
	"crypto"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

const (
	ClientCertificatePFXKey      = "client.pfx"
	ClientCertificatePasswordKey = "password"
)

func ClientCertificate(secret corev1.Secret) (tls.Certificate, error) {
	pfx := secret.Data[ClientCertificatePFXKey]
	if len(pfx) == 0 {
		return tls.Certificate{}, fmt.Errorf("client secret %q missing %q", secret.GetName(), ClientCertificatePFXKey)
	}

	privateKey, firstCertificate, remainingCertificates, err := pkcs12.DecodeChain(pfx, string(secret.Data[ClientCertificatePasswordKey]))
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("decode %s from %q: %w", ClientCertificatePFXKey, secret.GetName(), err)
	}

	certificates := append([]*x509.Certificate{firstCertificate}, remainingCertificates...)
	leaf, err := certificateOfKey(privateKey, certificates)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("%s from %q: %w", ClientCertificatePFXKey, secret.GetName(), err)
	}

	chain := [][]byte{leaf.Raw}
	for _, certificate := range certificates {
		if certificate != leaf {
			chain = append(chain, certificate.Raw)
		}
	}
	return tls.Certificate{Certificate: chain, PrivateKey: privateKey, Leaf: leaf}, nil
}

func CertificateThumbprint(certificate tls.Certificate) string {
	digest := sha1.Sum(certificate.Certificate[0])
	return strings.ToUpper(hex.EncodeToString(digest[:]))
}

func certificateOfKey(privateKey any, certificates []*x509.Certificate) (*x509.Certificate, error) {
	signer, ok := privateKey.(crypto.Signer)
	if !ok {
		return nil, fmt.Errorf("unsupported private key type %T", privateKey)
	}
	publicKey, ok := signer.Public().(interface{ Equal(crypto.PublicKey) bool })
	if !ok {
		return nil, fmt.Errorf("unsupported public key type %T", signer.Public())
	}

	for _, certificate := range certificates {
		if publicKey.Equal(certificate.PublicKey) {
			return certificate, nil
		}
	}
	return nil, fmt.Errorf("no certificate matches the private key")
}
