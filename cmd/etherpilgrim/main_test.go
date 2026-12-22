package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// setBaseEnv sätter de tre obligatoriska variablerna till giltiga värden.
func setBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("L2TP_SERVER", "192.0.2.1")
	t.Setenv("L2TP_USERNAME", "vpn-user")
	t.Setenv("L2TP_PASSWORD", "secret")
}

func TestLoadConfig(t *testing.T) {
	t.Setenv("L2TP_SERVER", "192.0.2.1")
	t.Setenv("L2TP_USERNAME", "vpn-user")
	t.Setenv("L2TP_PASSWORD", "a password with spaces")
	t.Setenv("L2TP_NAME", "")
	t.Setenv("PPP_INTERFACE", "")
	t.Setenv("PPP_MTU", "")
	t.Setenv("KILLSWITCH_ENABLED", "")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if cfg.server != "192.0.2.1" || cfg.username != "vpn-user" {
		t.Fatalf("unexpected endpoint/auth config: %#v", cfg)
	}
	if cfg.name != "etherpilgrim" || cfg.iface != "ppp0" || cfg.mtu != 1410 || !cfg.killSwitch {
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

func TestLoadConfigKillSwitchToggle(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("KILLSWITCH_ENABLED", "false")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if cfg.killSwitch {
		t.Fatal("expected kill switch to be disabled")
	}
}

func TestLoadConfigAllowsHostnameWhenKillSwitchDisabled(t *testing.T) {
	t.Setenv("L2TP_SERVER", "vpn.example.net")
	t.Setenv("L2TP_USERNAME", "vpn-user")
	t.Setenv("L2TP_PASSWORD", "secret")
	t.Setenv("KILLSWITCH_ENABLED", "false")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if cfg.killSwitch || cfg.server != "vpn.example.net" {
		t.Fatalf("unexpected config: %#v", cfg)
	}
}

func TestLoadConfigRejectsInvalidKillSwitchValue(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("KILLSWITCH_ENABLED", "sometimes")

	if _, err := loadConfig(); err == nil {
		t.Fatal("expected invalid KILLSWITCH_ENABLED value to be rejected")
	}
}

func TestLoadConfigRequiresIPv4ForKillSwitch(t *testing.T) {
	t.Setenv("L2TP_SERVER", "vpn.example.net")
	t.Setenv("L2TP_USERNAME", "vpn-user")
	t.Setenv("L2TP_PASSWORD", "secret")
	t.Setenv("KILLSWITCH_ENABLED", "true")

	if _, err := loadConfig(); err == nil {
		t.Fatal("expected hostname to be rejected while kill switch is enabled")
	}
}

func TestLoadConfigRejectsInvalidMTU(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("PPP_MTU", "9000")

	if _, err := loadConfig(); err == nil {
		t.Fatal("expected out-of-range MTU to be rejected")
	}
}

func TestLoadConfigL2TPNameLength(t *testing.T) {
	setBaseEnv(t)

	for _, test := range []struct {
		name    string
		wantErr bool
	}{
		{name: strings.Repeat("a", 99)},
		{name: strings.Repeat("a", 100), wantErr: true},
	} {
		t.Run(fmt.Sprintf("%d-bytes", len(test.name)), func(t *testing.T) {
			t.Setenv("L2TP_NAME", test.name)
			_, err := loadConfig()
			if (err != nil) != test.wantErr {
				t.Fatalf("loadConfig() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestQuoteEscapesSecrets(t *testing.T) {
	got := quote(`a "quoted" password\path`)
	want := `"a \"quoted\" password\\path"`
	if got != want {
		t.Fatalf("quote() = %q, want %q", got, want)
	}
}

func TestWriteConfigStoresLiteralPasswordPrivately(t *testing.T) {
	root := t.TempDir()
	pppDir := filepath.Join(root, "etc", "ppp")
	if err := os.MkdirAll(pppDir, 0o700); err != nil {
		t.Fatal(err)
	}
	optionsPath := filepath.Join(pppDir, "options.etherpilgrim")
	if err := os.WriteFile(optionsPath, []byte("old options"), 0o644); err != nil { // #nosec G306 -- testar att rättigheterna skärps
		t.Fatal(err)
	}
	for _, name := range []string{"chap-secrets", "pap-secrets"} {
		if err := os.WriteFile(filepath.Join(pppDir, name), []byte("old secret"), 0o644); err != nil { // #nosec G306 -- testar att rättigheterna skärps
			t.Fatal(err)
		}
	}

	cfg := config{server: "192.0.2.1", username: "vpn-user", password: "@/missing-password", name: "etherpilgrim", iface: "ppp1", mtu: 1410}
	if err := writeConfigAt(cfg, root); err != nil {
		t.Fatalf("writeConfigAt() error = %v", err)
	}

	info, err := os.Stat(optionsPath)
	if err != nil {
		t.Fatalf("stat options file: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("options permissions = %o, want 600", info.Mode().Perm())
	}
	options, err := os.ReadFile(optionsPath) // #nosec G304 -- testets egen fil
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`user "vpn-user"`, `password "@/missing-password"`, "ifname ppp1", "\ndefaultroute\n"} {
		if !strings.Contains(string(options), want) {
			t.Errorf("PPP options do not contain %q: %s", want, options)
		}
	}

	for _, name := range []string{"chap-secrets", "pap-secrets"} {
		if _, err := os.Stat(filepath.Join(pppDir, name)); !os.IsNotExist(err) {
			t.Errorf("obsolete %s still exists (stat error = %v)", name, err)
		}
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

func TestResolveServerUsesLiteralIPv4WithoutDNS(t *testing.T) {
	ip, err := resolveServer("192.0.2.1")
	if err != nil {
		t.Fatalf("resolveServer(IPv4 literal) error = %v", err)
	}
	if got := ip.String(); got != "192.0.2.1" {
		t.Fatalf("resolveServer(IPv4 literal) = %s, want 192.0.2.1", got)
	}
}

func TestResolveServerUsesIPv4(t *testing.T) {
	ip, err := resolveServer("localhost")
	if err != nil {
		t.Fatalf("resolveServer(localhost) error = %v", err)
	}
	if ip.To4() == nil {
		t.Fatalf("resolveServer(localhost) = %v, want IPv4", ip)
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

func TestKillSwitchRulesFailClosed(t *testing.T) {
	rules, err := killSwitchRules("ppp1", net.ParseIP("192.0.2.1"))
	if err != nil {
		t.Fatalf("killSwitchRules() error = %v", err)
	}
	for _, want := range []string{
		resetTable + "add table inet etherpilgrim\n",
		"add chain inet etherpilgrim output { type filter hook output priority -300; policy drop; }",
		"oifname != \"ppp1\" udp dport 53 drop",
		"oifname != \"ppp1\" tcp dport 53 drop",
		"oifname \"lo\" accept",
		"oifname \"ppp1\" accept",
		"ip daddr 192.0.2.1 udp dport 1701 accept",
	} {
		if !strings.Contains(rules, want) {
			t.Errorf("kill switch rules do not contain %q: %s", want, rules)
		}
	}
	for _, forbidden := range []string{"udp dport 53 accept", "tcp dport 53 accept", "policy accept", "ip6"} {
		if strings.Contains(rules, forbidden) {
			t.Errorf("kill switch rules unexpectedly contain %q: %s", forbidden, rules)
		}
	}
}

func TestKillSwitchRulesRejectInvalidInputs(t *testing.T) {
	if _, err := killSwitchRules("eth0", net.ParseIP("192.0.2.1")); err == nil {
		t.Fatal("expected non-PPP interface to be rejected")
	}
	if _, err := killSwitchRules("ppp0", net.ParseIP("2001:db8::1")); err == nil {
		t.Fatal("expected IPv6 server address to be rejected")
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

func TestDefaultRouteDevices(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{name: "PPP default route", input: "default dev ppp0 scope link\n", want: []string{"ppp0"}},
		{name: "PPP default route with gateway", input: "default via 10.0.0.1 dev ppp0 proto static metric 50\n", want: []string{"ppp0"}},
		{name: "underlay default route", input: "default via 172.18.0.1 dev eth0\n", want: []string{"eth0"}},
		{name: "multiple default routes", input: "default dev ppp0 scope link\ndefault via 172.18.0.1 dev eth0 metric 100\n", want: []string{"ppp0", "eth0"}},
		{name: "no default route", input: "192.0.2.0/24 dev eth0\n", want: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := defaultRouteDevices(test.input)
			if !slices.Equal(got, test.want) {
				t.Fatalf("defaultRouteDevices() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestValidateDefaultRoute(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		wantErr bool
	}{
		{name: "PPP is the only default route", output: "default dev ppp0 scope link\n"},
		{name: "PPP default route with gateway", output: "default via 10.0.0.1 dev ppp0 proto static metric 50\n"},
		{name: "underlay is the default route", output: "default via 172.18.0.1 dev eth0\n", wantErr: true},
		{name: "underlay default route listed before PPP", output: "default via 172.18.0.1 dev eth0\ndefault dev ppp0 scope link\n", wantErr: true},
		{name: "underlay default route remains", output: "default dev ppp0 scope link\ndefault via 172.18.0.1 dev eth0 metric 100\n", wantErr: true},
		{name: "default route has no device", output: "default via 172.18.0.1\n", wantErr: true},
		{name: "no default route", output: "192.0.2.0/24 dev eth0\n", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateDefaultRoute("ppp0", test.output)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateDefaultRoute() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestRemoveDefaultRoutes(t *testing.T) {
	tests := []struct {
		name    string
		routes  int
		wantErr bool
	}{
		{name: "none", routes: 0},
		{name: "two", routes: 2},
		{name: "at the limit", routes: 16},
		{name: "over the limit", routes: 17, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			remaining := test.routes
			err := removeDefaultRoutes(func(args ...string) (string, error) {
				switch args[2] {
				case "del":
					remaining--
				case "show":
					return strings.Repeat("default dev eth0\n", remaining), nil
				}
				return "", nil
			})
			if (err != nil) != test.wantErr {
				t.Fatalf("removeDefaultRoutes() error = %v, remaining = %d", err, remaining)
			}
		})
	}
}

func TestRemoveDefaultRoutesReportsListOutput(t *testing.T) {
	err := removeDefaultRoutes(func(...string) (string, error) {
		return "permission denied\n", errors.New("exit status 1")
	})
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("removeDefaultRoutes() error = %v", err)
	}
}
