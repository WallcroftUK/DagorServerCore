package net

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

func EnsureDevCertificate(certPath, keyPath string) (string, string, error) {
	if certPath == "" {
		certPath = filepath.Join(".work", "tls", "server.crt")
	}
	if keyPath == "" {
		keyPath = filepath.Join(".work", "tls", "server.key")
	}
	if _, e := os.Stat(certPath); e == nil {
		if _, e = os.Stat(keyPath); e == nil {
			return certPath, keyPath, nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(certPath), 0700); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(filepath.Dir(keyPath), 0700); err != nil {
		return "", "", err
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", "", err
	}
	now := time.Now()
	tmpl := x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "localhost development"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(365 * 24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return "", "", err
	}
	cf, err := os.OpenFile(certPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return "", "", err
	}
	if err = pem.Encode(cf, &pem.Block{Type: "CERTIFICATE", Bytes: der}); err != nil {
		_ = cf.Close()
		return "", "", err
	}
	if err = cf.Close(); err != nil {
		return "", "", err
	}
	kf, err := os.OpenFile(keyPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return "", "", err
	}
	if err = pem.Encode(kf, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}); err != nil {
		_ = kf.Close()
		return "", "", err
	}
	if err = kf.Close(); err != nil {
		return "", "", err
	}
	if _, err = os.Stat(certPath); err != nil {
		return "", "", fmt.Errorf("generated certificate unavailable: %w", err)
	}
	return certPath, keyPath, nil
}
