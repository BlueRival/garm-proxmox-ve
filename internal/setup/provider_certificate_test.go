// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package setup

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BlueRival/garm-proxmox-ve/internal/config"
	"github.com/BlueRival/garm-proxmox-ve/internal/pve"
	"github.com/BlueRival/garm-proxmox-ve/internal/tui"
)

// otherServer serves the mock Proxmox API with a certificate of its own, and
// returns its address and the fingerprint of that certificate.
func (tb *testbed) otherServer() (address, fingerprint string) {
	tb.t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		tb.t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		tb.t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		tb.t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(tb.srv.Config.Handler.ServeHTTP))
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	srv.StartTLS()
	tb.t.Cleanup(srv.Close)
	return srv.URL, pve.Fingerprint(cert)
}

// session returns an init session that is about to choose how the provider
// checks the certificate of address.
func (tb *testbed) session(stdin string, interactive bool, address string) *session {
	env := tb.env(stdin, interactive)
	return &session{env: env, providerURL: address, ui: tui.New(env.Stdin, env.Stderr, env.Interactive, env.ReadPassword)}
}

func TestUnconfirmedProviderCertificateIsRefused(t *testing.T) {
	tb := newTestbed(t)
	address, fingerprint := tb.otherServer()
	o := tb.options(func(o *Options) { o.ProviderAPIURL = address })
	err := tb.run(o, tb.env("", false))
	if err == nil || !strings.Contains(err.Error(), fingerprint) {
		t.Fatalf("error = %v, want one that names %s", err, fingerprint)
	}
	if _, err := config.Load(o.ConfigFile); err == nil {
		t.Fatal("init wrote a configuration file")
	}
	if guests := tb.srv.VMIDs(); len(guests) != 2 {
		t.Fatalf("init created VMs before it refused the certificate: %v", guests)
	}
}

func TestProviderCertificateIsAsked(t *testing.T) {
	for name, tc := range map[string]struct {
		answer  string
		trusted bool
	}{
		"yes": {"y\n", true},
		"no":  {"n\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			tb := newTestbed(t)
			address, fingerprint := tb.otherServer()
			s := tb.session(tc.answer, true, address)
			err := s.chooseProviderTLS(context.Background())
			if !strings.Contains(tb.stderr.String(), "Trust this certificate?") {
				t.Fatalf("init did not ask:\n%s", tb.stderr.String())
			}
			if tc.trusted != (err == nil) || tc.trusted != (s.tls.fingerprint == fingerprint) {
				t.Fatalf("error = %v, pinned = %q", err, s.tls.fingerprint)
			}
		})
	}
}

func TestConfirmedProviderCertificateIsNotAskedAgain(t *testing.T) {
	for name, confirm := range map[string]func(*session, string){
		"admin connection": func(s *session, fp string) {
			s.adminConn.TLSFingerprint = strings.ToLower(strings.ReplaceAll(fp, ":", ""))
		},
		"configuration file": func(s *session, fp string) {
			s.existing = &config.Config{}
			s.existing.Proxmox.TLSFingerprint = fp
		},
		"insecure flag": func(s *session, _ string) { s.adminConn.InsecureSkipVerify = true },
	} {
		t.Run(name, func(t *testing.T) {
			tb := newTestbed(t)
			address, fingerprint := tb.otherServer()
			s := tb.session("", false, address)
			confirm(s, fingerprint)
			if err := s.chooseProviderTLS(context.Background()); err != nil || s.tls.fingerprint != fingerprint {
				t.Fatalf("error = %v, pinned = %q, want %q", err, s.tls.fingerprint, fingerprint)
			}
		})
	}
}
