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
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

func TestClientCertificateRequiresThePFX(t *testing.T) {
	_, err := ClientCertificate(corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "admin"}})

	require.ErrorContains(t, err, `client secret "admin" missing "client.pfx"`)
}

func TestClientCertificateReadsEveryCommonPFXEncoding(t *testing.T) {
	encoders := map[string]*pkcs12.Encoder{
		"AES and SHA-256, as OpenSSL 3 writes": pkcs12.Modern,
		"3DES and SHA-1, as older tools write":  pkcs12.LegacyDES,
		"unencrypted":                          pkcs12.Passwordless,
	}
	issuer, issuerKey := selfSignedIssuer(t)
	admin, adminKey := issuedCertificate(t, issuer, issuerKey)

	for encoding, encoder := range encoders {
		t.Run(encoding, func(t *testing.T) {
			pfx, err := encoder.Encode(adminKey, admin, []*x509.Certificate{issuer}, "")
			require.NoError(t, err)

			certificate, err := ClientCertificate(secretWithPFX(pfx))

			require.NoError(t, err)
			require.Equal(t, [][]byte{admin.Raw, issuer.Raw}, certificate.Certificate)
		})
	}
}

func TestClientCertificatePicksTheCertificateOfThePrivateKey(t *testing.T) {
	issuer, issuerKey := selfSignedIssuer(t)
	admin, adminKey := issuedCertificate(t, issuer, issuerKey)
	pfxListingTheIssuerFirst, err := pkcs12.Modern.Encode(adminKey, issuer, []*x509.Certificate{admin}, "")
	require.NoError(t, err)

	certificate, err := ClientCertificate(secretWithPFX(pfxListingTheIssuerFirst))

	require.NoError(t, err)
	require.Equal(t, [][]byte{admin.Raw, issuer.Raw}, certificate.Certificate)
}

func TestClientCertificateRejectsAPFXWithoutTheCertificateOfItsKey(t *testing.T) {
	issuer, issuerKey := selfSignedIssuer(t)
	_, unrelatedKey := issuedCertificate(t, issuer, issuerKey)
	pfx, err := pkcs12.Modern.Encode(unrelatedKey, issuer, nil, "")
	require.NoError(t, err)

	_, err = ClientCertificate(secretWithPFX(pfx))

	require.ErrorContains(t, err, "no certificate matches the private key")
}

func TestCertificateThumbprintIsTheUppercaseSHA1OfTheLeaf(t *testing.T) {
	certificate := tls.Certificate{Certificate: [][]byte{[]byte("abc"), []byte("issuer")}}

	require.Equal(t, "A9993E364706816ABA3E25717850C26C9CD0D89D", CertificateThumbprint(certificate))
}

func secretWithPFX(pfx []byte) corev1.Secret {
	return corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "admin"},
		Data:       map[string][]byte{ClientCertificatePFXKey: pfx},
	}
}

func selfSignedIssuer(t *testing.T) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	template := certificateTemplate("issuer")
	template.IsCA = true
	template.BasicConstraintsValid = true
	template.KeyUsage = x509.KeyUsageCertSign
	return signedCertificate(t, template, template, &key.PublicKey, key), key
}

func issuedCertificate(t *testing.T, issuer *x509.Certificate, issuerKey *ecdsa.PrivateKey) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	template := certificateTemplate("admin")
	template.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	return signedCertificate(t, template, issuer, &key.PublicKey, issuerKey), key
}

func certificateTemplate(commonName string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
}

func signedCertificate(t *testing.T, template, parent *x509.Certificate, publicKey *ecdsa.PublicKey, signingKey *ecdsa.PrivateKey) *x509.Certificate {
	t.Helper()
	der, err := x509.CreateCertificate(rand.Reader, template, parent, publicKey, signingKey)
	require.NoError(t, err)
	certificate, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	return certificate
}
