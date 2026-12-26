// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

package setup

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BlueRival/garm-proxmox-ve/internal/config"
	"github.com/BlueRival/garm-proxmox-ve/internal/pvefake"
)

// Each wrong option ends init with a reason, before it changes anything.
func TestWrongOptions(t *testing.T) {
	for name, tc := range map[string]struct {
		option func(*Options)
		want   string
	}{
		"no range":          {func(o *Options) { o.VMIDRange = "" }, "--vmid-range is required"},
		"range below 100":   {func(o *Options) { o.VMIDRange = "50-99" }, "VMIDs go from 100"},
		"range of one":      {func(o *Options) { o.VMIDRange = "7000-7000" }, "at least two VMIDs"},
		"range in use":      {func(o *Options) { o.VMIDRange = "1000-1100" }, `1003 (VM "precious" on pve1)`},
		"template outside":  {func(o *Options) { o.TemplateVMID = 9000 }, "outside the VMID range"},
		"unknown node":      {func(o *Options) { o.Nodes = []string{"pve9"} }, `"pve9" is not an online node`},
		"no node":           {func(o *Options) { o.Nodes = []string{" "} }, "at least one node"},
		"unknown image":     {func(o *Options) { o.Image = "beos" }, `unknown image "beos"`},
		"unknown bridge":    {func(o *Options) { o.Bridge = "vmbr9" }, `bridge "vmbr9" does not exist`},
		"VLAN too high":     {func(o *Options) { o.VLAN = 4095 }, "from 0 to 4094"},
		"pool name":         {func(o *Options) { o.Pool = "a b" }, "invalid pool name"},
		"user without @":    {func(o *Options) { o.User = "garm" }, "invalid user"},
		"storage name":      {func(o *Options) { o.ISOStorage = "a b" }, "invalid storage name"},
		"storage path":      {func(o *Options) { o.ISOStoragePath = "var/lib" }, "must be absolute"},
		"no confirmation":   {func(o *Options) { o.Yes = false }, "add --yes"},
		"provider URL":      {func(o *Options) { o.ProviderAPIURL = "ftp://pve1" }, "--provider-api-url: the scheme must be https or http"},
		"remote, no login":  {func(o *Options) { o.APIURL = "SERVER"; o.InsecureSkipVerify = true }, "pass --admin-token-id or --admin-user"},
		"remote, untrusted": {func(o *Options) { o.APIURL = "SERVER" }, "pass --tls-fingerprint"},
		"remote, no secret": {func(o *Options) {
			o.APIURL, o.InsecureSkipVerify, o.AdminTokenID, o.AdminTokenSecretFile = "SERVER", true, adminTokenID, "/does/not/exist"
		}, "reading --admin-token-secret-file"},
		"remote, empty secret": {func(o *Options) {
			o.APIURL, o.InsecureSkipVerify, o.AdminTokenID, o.AdminTokenSecretFile = "SERVER", true, adminTokenID, os.DevNull
		}, "--admin-token-secret-file is empty"},
	} {
		t.Run(name, func(t *testing.T) {
			tb := newTestbed(t)
			o := tb.options(tc.option)
			if o.APIURL == "SERVER" {
				o.APIURL = tb.srv.URL
			}
			err := tb.run(o, tb.env("", false))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
			if tb.srv.HasUser("garm@pve") || tb.srv.HasPool("garm-runners") || len(tb.srv.VMIDs()) != 2 {
				t.Error("init changed the server")
			}
		})
	}
}

func TestRangeListsAtMostFiveGuests(t *testing.T) {
	tb := newTestbed(t)
	for id := 7000; id < 7008; id++ {
		tb.srv.AddVM(pvefake.VM{VMID: id, Node: "pve1", Config: map[string]string{"name": "in-use"}})
	}
	err := tb.run(tb.options(), tb.env("", false))
	if err == nil || strings.Count(err.Error(), "in-use") != 5 || !strings.Contains(err.Error(), "and 3 more") {
		t.Fatalf("error = %v", err)
	}
}

func TestAnswerNoToTheQuestions(t *testing.T) {
	tb := newTestbed(t)
	o := tb.options(func(o *Options) { o.Yes = false })
	// Nodes, range, image, Docker, storage, bridge, VLAN, URL, then no.
	if err := tb.run(o, tb.env(strings.Repeat("\n", 8)+"n\n", true)); err == nil || !strings.Contains(err.Error(), "canceled") {
		t.Fatalf("error = %v", err)
	}
	o = Options{}
	env := tb.env("not a url://\n"+tb.srv.URL+"\nn\n", true)
	env.IsRoot = func() bool { return false }
	if err := tb.run(o, env); err == nil || !strings.Contains(err.Error(), "certificate not trusted") {
		t.Fatalf("error = %v", err)
	}
}

func TestRemoteTokenWithCAFile(t *testing.T) {
	tb := newTestbed(t)
	secret := filepath.Join(tb.dir, "admin-secret")
	if err := os.WriteFile(secret, []byte(adminSecret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	o := tb.options(func(o *Options) {
		o.APIURL, o.CACertFile = tb.srv.URL, filepath.Join(tb.pveDir, "pve-root-ca.pem")
		o.AdminTokenSecretFile, o.TemplateVMID = secret, 7050
	})
	env := tb.env(adminTokenID+"\n"+strings.Repeat("\n", 10), true) // the account, then every default
	if err := tb.run(o, env); err != nil {
		t.Fatalf("init: %v\n%s", err, tb.stderr.String())
	}
	cfg, err := config.Load(o.ConfigFile)
	if err != nil || cfg.Proxmox.CACertFile != o.CACertOut || cfg.Proxmox.TLSFingerprint != "" {
		t.Fatalf("config = %+v, %v", cfg, err)
	}
	if vm, _ := tb.srv.GetVM(7050); !vm.Template {
		t.Fatalf("the template is not at --template-vmid: %+v", vm)
	}
	if len(tb.pveum) != 0 {
		t.Errorf("pveum ran on a remote server: %v", tb.pveum)
	}
	tb.noSecretLeak(adminSecret)
}

func TestTemporaryTokenProblems(t *testing.T) {
	for name, tc := range map[string]struct {
		add, remove func() ([]byte, error)
		want, warn  string
	}{
		"not created": {add: func() ([]byte, error) { return nil, errors.New("no permission") }, want: "no permission"},
		"no secret":   {add: func() ([]byte, error) { return []byte(`{}`), nil }, want: "unexpected pveum output"},
		"not deleted": {remove: func() ([]byte, error) { return nil, errors.New("locked") }, warn: "Delete it with: pveum user token remove"},
	} {
		t.Run(name, func(t *testing.T) {
			tb := newTestbed(t)
			env := tb.env("", false)
			env.Command = func(ctx context.Context, name string, args ...string) ([]byte, error) {
				if args[2] == "add" && tc.add != nil {
					return tc.add()
				}
				if args[2] == "remove" && tc.remove != nil {
					return tc.remove()
				}
				return tb.pveumStub(ctx, name, args...)
			}
			err := tb.run(tb.options(), env)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
			if !strings.Contains(tb.stderr.String(), tc.warn) {
				t.Fatalf("no warning %q in:\n%s", tc.warn, tb.stderr.String())
			}
		})
	}
}

// A storage that init made before gets the nodes and content it lacks.
func TestOwnStorageIsCompleted(t *testing.T) {
	tb := newTestbed(t)
	tb.srv.AddStorage(pvefake.Storage{ID: DefaultISOStorage, Type: "dir", Path: DefaultISOStoragePath, Content: []string{"iso"}, Nodes: []string{"pve2"}})
	if err := tb.run(tb.options(), tb.env("", false)); err != nil {
		t.Fatalf("init: %v\n%s", err, tb.stderr.String())
	}
	st, _ := tb.srv.GetStorage(DefaultISOStorage)
	if !slices.Equal(st.Content, []string{"iso", "import"}) || !slices.Equal(st.Nodes, []string{"pve2", "pve1"}) {
		t.Fatalf("storage = %+v", st)
	}
}

// Changed privileges are put back, and a token whose secret is gone is
// replaced.
func TestAccessIsRepaired(t *testing.T) {
	tb := newTestbed(t)
	o := tb.options()
	if err := tb.run(o, tb.env("", false)); err != nil {
		t.Fatal(err)
	}
	want, _ := tb.srv.Role("GarmProvider")
	old := tb.srv.TokenSecretOf("garm@pve!provider")
	tb.srv.SetRole("GarmProvider", []string{"VM.Audit"})
	if err := os.WriteFile(o.TokenSecretFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tb.run(o, tb.env("", false)); err != nil {
		t.Fatalf("init: %v\n%s", err, tb.stderr.String())
	}
	if got, _ := tb.srv.Role("GarmProvider"); !slices.Equal(got, want) {
		t.Errorf("privileges = %v, want %v", got, want)
	}
	secret := tb.srv.TokenSecretOf("garm@pve!provider")
	saved, _ := os.ReadFile(o.TokenSecretFile)
	if secret == old || strings.TrimSpace(string(saved)) != secret {
		t.Error("the saved secret is not the one of the new token")
	}
}

func TestBrokenConfigIsReplaced(t *testing.T) {
	tb := newTestbed(t)
	o := tb.options()
	if err := os.WriteFile(o.ConfigFile, []byte("[proxmox"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tb.run(o, tb.env("", false)); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(o.ConfigFile); err != nil || !strings.Contains(tb.stderr.String(), "is not valid TOML") {
		t.Fatalf("config: %v\n%s", err, tb.stderr.String())
	}
}

func TestTrustedHostName(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := func(names ...string) []byte {
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test"}, DNSNames: names,
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key)
		if err != nil {
			t.Fatal(err)
		}
		return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	}
	for name, data := range map[string][]byte{
		"not PEM":          []byte("text"),
		"only a key":       pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("x")}),
		"damaged":          pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("x")}),
		"without a name":   cert(),
		"wildcard":         cert("*.example.com"),
		"not trusted here": append(cert("pve1.example.com"), cert("ca.example.com")...),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "local"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "local", "pveproxy-ssl.pem"), data, 0o600); err != nil {
				t.Fatal(err)
			}
			if got := trustedHostName(dir); got != "" {
				t.Fatalf("trustedHostName = %q", got)
			}
		})
	}
}

func TestRunCommand(t *testing.T) {
	if out, err := runCommand(context.Background(), "sh", "-c", "echo out"); err != nil || string(out) != "out\n" {
		t.Fatalf("runCommand = %q, %v", out, err)
	}
	if _, err := runCommand(context.Background(), "sh", "-c", "echo reason >&2; exit 3"); err == nil || !strings.Contains(err.Error(), "reason") {
		t.Fatalf("error = %v", err)
	}
	if _, err := runCommand(context.Background(), "false"); err == nil {
		t.Fatal("no error for a command that fails without a word")
	}
}
