package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Setenv("L2TP_SERVER", "192.0.2.1")
	t.Setenv("L2TP_USERNAME", "vpn-user")
	t.Setenv("L2TP_PASSWORD", "a password with spaces")
	t.Setenv("L2TP_NAME", "")
	t.Setenv("PPP_INTERFACE", "")
	t.Setenv("PPP_MTU", "")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if cfg.server != "192.0.2.1" || cfg.username != "vpn-user" {
		t.Fatalf("unexpected endpoint/auth config: %#v", cfg)
	}
	if cfg.name != "etherpilgrim" || cfg.iface != "ppp0" || cfg.mtu != 1410 {
		t.Fatalf("unexpected defaults: %#v", cfg)
	}
}

func TestLoadConfigRejectsMissingCredentials(t *testing.T) {
	t.Setenv("L2TP_SERVER", "192.0.2.1")
	t.Setenv("L2TP_USERNAME", "vpn-user")
	t.Setenv("L2TP_PASSWORD", "")

	if _, err := loadConfig(); err == nil {
		t.Fatal("expected missing password to be rejected")
	}
}

func TestLoadConfigRejectsInvalidMTU(t *testing.T) {
	t.Setenv("L2TP_SERVER", "192.0.2.1")
	t.Setenv("L2TP_USERNAME", "vpn-user")
	t.Setenv("L2TP_PASSWORD", "secret")
	t.Setenv("PPP_MTU", "9000")

	if _, err := loadConfig(); err == nil {
		t.Fatal("expected out-of-range MTU to be rejected")
	}
}

func TestQuoteEscapesSecrets(t *testing.T) {
	got := quote(`a "quoted" password\path`)
	want := `"a \"quoted\" password\\path"`
	if got != want {
		t.Fatalf("quote() = %q, want %q", got, want)
	}
}

func TestWriteConfigCreatesPrivateCredentialFiles(t *testing.T) {
	root := t.TempDir()
	cfg := config{server: "192.0.2.1", username: "vpn-user", password: "secret", name: "etherpilgrim", mtu: 1410}
	if err := writeConfigAt(cfg, root); err != nil {
		t.Fatalf("writeConfigAt() error = %v", err)
	}

	for _, name := range []string{"chap-secrets", "pap-secrets", "options.etherpilgrim"} {
		path := filepath.Join(root, "etc", "ppp", name)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", name, err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s permissions = %o, want 600", name, info.Mode().Perm())
		}
	}
	secret, err := os.ReadFile(filepath.Join(root, "etc", "ppp", "chap-secrets"))
	if err != nil {
		t.Fatal(err)
	}
	if string(secret) != `"vpn-user" * "secret" *`+"\n" {
		t.Fatalf("unexpected CHAP secrets content: %q", secret)
	}
}

func TestServerValidation(t *testing.T) {
	for _, value := range []string{"192.0.2.1", "vpn.example.net", "vpn.example.net."} {
		if !validServer(value) {
			t.Errorf("validServer(%q) = false", value)
		}
	}
	for _, value := range []string{"https://vpn.example.net", "vpn.example.net:1701", "vpn.example.net;evil", "::1", "-bad.example"} {
		if validServer(value) {
			t.Errorf("validServer(%q) = true, want false", value)
		}
	}
}

func TestValidToken(t *testing.T) {
	if !validToken("ppp0_test-1") {
		t.Fatal("expected ordinary interface token to be valid")
	}
	if validToken("ppp0;touch") {
		t.Fatal("expected config punctuation to be rejected")
	}
}

func TestParseRoute(t *testing.T) {
	gateway, device := parseRoute("198.51.100.10 via 172.18.0.1 dev eth0 src 172.18.0.5")
	if gateway != "172.18.0.1" || device != "eth0" {
		t.Fatalf("parseRoute() = (%q, %q)", gateway, device)
	}
}

func TestParseRouteWithoutGateway(t *testing.T) {
	gateway, device := parseRoute("198.51.100.10 dev eth0 src 172.18.0.5")
	if gateway != "" || device != "eth0" {
		t.Fatalf("parseRoute() = (%q, %q)", gateway, device)
	}
}

func TestCheckInterface(t *testing.T) {
	if err := checkInterface("lo"); err != nil {
		t.Fatalf("loopback interface should be up: %v", err)
	}
	if err := checkInterface("etherpilgrim-test-missing"); err == nil {
		t.Fatal("expected missing interface to be unhealthy")
	}
}
