package deps

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

type Authority struct {
	Cert *x509.Certificate
	Key  *ecdsa.PrivateKey
	PEM  []byte
}

// WriteFile replaces a complete file without exposing partial reads.
func WriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func template(name string) (*x509.Certificate, error) {
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return &x509.Certificate{SerialNumber: n, Subject: pkix.Name{CommonName: name}, NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(1, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true}, nil
}

func issue(ca *Authority, t *x509.Certificate) ([]byte, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	parent, signer := t, key
	if ca != nil {
		parent, signer = ca.Cert, ca.Key
	}
	der, err := x509.CreateCertificate(rand.Reader, t, parent, &key.PublicKey, signer)
	if err != nil {
		return nil, nil, err
	}
	raw, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: raw}), nil
}

func LoadCA(dir string) (*Authority, error) {
	path := filepath.Join(dir, "ca")
	cert, err := os.ReadFile(path + ".crt")
	key, keyErr := os.ReadFile(path + ".key")
	if errors.Is(err, os.ErrNotExist) && errors.Is(keyErr, os.ErrNotExist) {
		t, err := template("lab-ca")
		if err != nil {
			return nil, err
		}
		t.IsCA = true
		t.KeyUsage |= x509.KeyUsageCertSign
		t.NotAfter = time.Now().AddDate(10, 0, 0)
		cert, key, err = issue(nil, t)
		if err != nil {
			return nil, err
		}
		if err = WriteFile(path+".key", key); err != nil {
			return nil, err
		}
		if err = WriteFile(path+".crt", cert); err != nil {
			return nil, err
		}
	} else if err != nil || keyErr != nil {
		return nil, errors.Join(err, keyErr)
	}
	pair, err := tls.X509KeyPair(cert, key)
	if err != nil {
		return nil, err
	}
	signer, ok := pair.PrivateKey.(*ecdsa.PrivateKey)
	if !ok || pair.Leaf == nil || !pair.Leaf.IsCA {
		return nil, fmt.Errorf("invalid ECDSA authority")
	}
	return &Authority{pair.Leaf, signer, cert}, nil
}

func (ca *Authority) Server(name string, hosts ...string) ([]byte, []byte, error) {
	t, err := template(name)
	if err != nil {
		return nil, nil, err
	}
	t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	for _, host := range hosts {
		if ip := net.ParseIP(host); ip != nil {
			t.IPAddresses = append(t.IPAddresses, ip)
		} else {
			t.DNSNames = append(t.DNSNames, host)
		}
	}
	return issue(ca, t)
}

func (ca *Authority) Client(name string, groups ...string) ([]byte, []byte, error) {
	t, err := template(name)
	if err != nil {
		return nil, nil, err
	}
	t.Subject.Organization = groups
	t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	return issue(ca, t)
}

// Member uses a separate datastore CA for mutual TLS.
func (ca *Authority) Member(name, ip string) ([]byte, []byte, error) {
	t, err := template(name)
	if err != nil {
		return nil, nil, err
	}
	t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}
	t.IPAddresses = []net.IP{net.ParseIP(ip), net.ParseIP("127.0.0.1")}
	return issue(ca, t)
}
