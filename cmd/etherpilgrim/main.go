// Command etherpilgrim ansluter en container till ett L2TP-VPN.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	xl2tpdConfigPath = "/etc/xl2tpd/xl2tpd.conf"
	pppOptionsPath   = "/etc/ppp/options.etherpilgrim"
	chapSecretsPath  = "/etc/ppp/chap-secrets" // #nosec G101 -- sökväg, inte en hemlighet
	papSecretsPath   = "/etc/ppp/pap-secrets"  // #nosec G101 -- sökväg, inte en hemlighet
	controlPath      = "/run/xl2tpd/l2tp-control"
	pidPath          = "/run/xl2tpd/xl2tpd.pid"
)

type config struct {
	server     string
	username   string
	password   string
	name       string
	iface      string
	mtu        int
	killSwitch bool
}

func loadConfig() (config, error) {
	killSwitch, err := strconv.ParseBool(envOr("KILLSWITCH_ENABLED", "true"))
	if err != nil {
		return config{}, errors.New("KILLSWITCH_ENABLED must be true or false")
	}
	mtu, err := parseMTU(os.Getenv("PPP_MTU"))
	if err != nil {
		return config{}, err
	}
	cfg := config{
		server:     strings.TrimSpace(os.Getenv("L2TP_SERVER")),
		username:   os.Getenv("L2TP_USERNAME"),
		password:   os.Getenv("L2TP_PASSWORD"),
		name:       envOr("L2TP_NAME", "etherpilgrim"),
		iface:      envOr("PPP_INTERFACE", "ppp0"),
		mtu:        mtu,
		killSwitch: killSwitch,
	}
	for _, validate := range []func(config) error{validateEndpoint, validateCredentials, validateNames} {
		if err := validate(cfg); err != nil {
			return config{}, err
		}
	}
	return cfg, nil
}

func parseMTU(raw string) (int, error) {
	if raw == "" {
		return 1410, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 576 || value > 1500 {
		return 0, errors.New("PPP_MTU must be an integer between 576 and 1500")
	}
	return value, nil
}

func validateEndpoint(cfg config) error {
	switch {
	case cfg.server == "":
		return errors.New("L2TP_SERVER is required")
	case !validServer(cfg.server):
		return errors.New("L2TP_SERVER must be an IPv4 address or DNS hostname, without a scheme or port")
	case cfg.killSwitch && net.ParseIP(cfg.server).To4() == nil:
		return errors.New("KILLSWITCH_ENABLED requires L2TP_SERVER to be an IPv4 address; DNS is blocked until the VPN is connected")
	}
	return nil
}

func validateCredentials(cfg config) error {
	switch {
	case strings.TrimSpace(cfg.username) == "" || strings.ContainsAny(cfg.username, "\r\n\t"):
		return errors.New("L2TP_USERNAME is required and must not contain control whitespace")
	case cfg.password == "" || strings.ContainsAny(cfg.password, "\r\n\t"):
		return errors.New("L2TP_PASSWORD is required and must not contain control whitespace")
	}
	return nil
}

func validateNames(cfg config) error {
	switch {
	case len(cfg.name) > 99:
		return errors.New("L2TP_NAME får vara högst 99 byte")
	case !validToken(cfg.name):
		return errors.New("L2TP_NAME får endast innehålla bokstäver, siffror, punkt, understreck och bindestreck")
	case !validPPPInterface(cfg.iface):
		return errors.New("PPP_INTERFACE must be a valid PPP interface name, for example ppp0")
	}
	return nil
}

func validServer(value string) bool {
	if ip := net.ParseIP(value); ip != nil {
		return ip.To4() != nil
	}
	if len(value) == 0 || len(value) > 253 {
		return false
	}
	value = strings.TrimSuffix(value, ".")
	for _, label := range strings.Split(value, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, char := range label {
			if !isASCIIAlnum(char) && char != '-' {
				return false
			}
		}
	}
	return true
}

func validToken(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if !isASCIIAlnum(char) && char != '.' && char != '_' && char != '-' {
			return false
		}
	}
	return true
}

func isASCIIAlnum(char rune) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9')
}

func validPPPInterface(name string) bool {
	return strings.HasPrefix(name, "ppp") && validToken(name) && len(name) <= 15
}

func envOr(key, fallback string) string {
	return cmp.Or(os.Getenv(key), fallback)
}

func writeConfig(cfg config) error {
	return writeConfigAt(cfg, "")
}

func writeConfigAt(cfg config, root string) error {
	for _, dir := range []string{"/etc/xl2tpd", "/etc/ppp", "/run/xl2tpd"} {
		// Kataloger kräver körrättighet; 0700 är endast ägaren.
		// nosemgrep
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}

	xl2tpd := fmt.Sprintf("[global]\n\n[lac %s]\nlns = %s\nredial = yes\nredial timeout = 15\npppoptfile = %s\n", cfg.name, cfg.server, pppOptionsPath)
	pppOptions := fmt.Sprintf("name %s\nifname %s\nuser %s\npassword %s\nnoauth\nmtu %d\nmru %d\ndefaultroute\nusepeerdns\npersist\nholdoff 5\nmaxfail 0\nlcp-echo-interval 30\nlcp-echo-failure 4\nlock\n", quote(cfg.username), cfg.iface, quote(cfg.username), quote(cfg.password), cfg.mtu, cfg.mtu)

	for _, path := range []string{filepath.Join(root, chapSecretsPath), filepath.Join(root, papSecretsPath)} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove obsolete credentials file %s: %w", path, err)
		}
	}
	writes := []struct {
		path string
		data string
	}{
		{filepath.Join(root, xl2tpdConfigPath), xl2tpd},
		{filepath.Join(root, pppOptionsPath), pppOptions},
	}
	for _, item := range writes {
		if err := writePrivateFile(item.path, item.data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", item.path, err)
		}
	}
	return nil
}

func writePrivateFile(path, data string, mode os.FileMode) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, mode) // #nosec G304 -- fasta sökvägar
	if err != nil {
		return err
	}
	if err := file.Chmod(mode); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Truncate(0); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.WriteString(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return nil
}

func quote(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		if err := checkTunnelReady(envOr("PPP_INTERFACE", "ppp0")); err != nil {
			log.Print("PPP tunnel health check failed")
			os.Exit(1)
		}
		return
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	if !cfg.killSwitch {
		if err := removeKillSwitch(); err != nil {
			log.Fatalf("remove disabled kill switch: %v", err)
		}
	}
	serverIP, err := resolveServer(cfg.server)
	if err != nil {
		log.Fatal("resolve L2TP server failed")
	}
	cfg.server = serverIP.String()
	if cfg.killSwitch {
		if err := installKillSwitch(cfg.iface, serverIP); err != nil {
			log.Fatalf("install fail-closed kill switch: %v", err)
		}
		log.Print("fail-closed kill switch enabled")
	} else {
		log.Print("WARNING: kill switch disabled; traffic may leave through the underlay when the VPN is down")
	}
	if err := writeConfig(cfg); err != nil {
		log.Fatal(err)
	}
	if err := pinServerRoute(serverIP); err != nil {
		log.Fatalf("preserve underlay route to L2TP server: %v", err)
	}
	if err := removeDefaultRoutes(runIP); err != nil {
		log.Fatalf("remove underlay default route: %v", err)
	}

	if err := runClient(cfg.name); err != nil {
		log.Fatal(err)
	}
}

// runClient kör xl2tpd tills klienten stoppas. Fel returneras i stället för att
// avsluta processen, så att de uppskjutna anropen körs.
func runClient(name string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cmd := exec.Command("xl2tpd", "-D", "-c", xl2tpdConfigPath, "-C", controlPath, "-p", pidPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start xl2tpd: %w", err)
	}
	log.Print("xl2tpd started; requesting L2TP connection")

	if err := dial(ctx, name); err != nil && ctx.Err() == nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return err
	}

	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait() }()
	select {
	case <-ctx.Done():
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-waitErr:
			log.Printf("xl2tpd stopped: %v", err)
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			err := <-waitErr
			log.Printf("xl2tpd killed: %v", err)
		}
	case err := <-waitErr:
		if err != nil {
			return fmt.Errorf("xl2tpd exited: %w", err)
		}
	}
	return nil
}

func dial(ctx context.Context, name string) error {
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		info, err := os.Stat(controlPath)
		if err == nil && info.Mode()&os.ModeNamedPipe != 0 {
			file, openErr := os.OpenFile(controlPath, os.O_WRONLY|syscall.O_NONBLOCK, 0)
			if openErr == nil {
				_, writeErr := fmt.Fprintf(file, "c %s\n", name)
				_ = file.Close()
				if writeErr == nil {
					log.Print("L2TP connection requested")
					return nil
				}
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("xl2tpd control FIFO did not become ready at %s", controlPath)
}

func resolveServer(server string) (net.IP, error) {
	addresses, err := net.LookupIP(server)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", server, err)
	}
	for _, address := range addresses {
		if ip := address.To4(); ip != nil {
			return ip, nil
		}
	}
	return nil, fmt.Errorf("%s has no IPv4 address; this client currently requires IPv4 L2TP", server)
}

// resetTable tar bort tabellen om den finns. "add" före "delete" gör att
// transaktionen lyckas även när tabellen saknas.
const resetTable = "add table inet etherpilgrim\ndelete table inet etherpilgrim\n"

func killSwitchRules(iface string, server net.IP) (string, error) {
	ip := server.To4()
	if ip == nil {
		return "", errors.New("kill switch requires an IPv4 L2TP server address")
	}
	if !validPPPInterface(iface) {
		return "", errors.New("kill switch requires a valid PPP interface name")
	}
	return fmt.Sprintf(
		resetTable+
			"add table inet etherpilgrim\n"+
			"add chain inet etherpilgrim output { type filter hook output priority -300; policy drop; }\n"+
			"add rule inet etherpilgrim output oifname != %q udp dport 53 drop\n"+
			"add rule inet etherpilgrim output oifname != %q tcp dport 53 drop\n"+
			"add rule inet etherpilgrim output oifname \"lo\" accept\n"+
			"add rule inet etherpilgrim output oifname %q accept\n"+
			"add rule inet etherpilgrim output ip daddr %s udp dport 1701 accept\n",
		iface,
		iface,
		iface,
		ip.String(),
	), nil
}

func applyNft(rules string) error {
	cmd := exec.Command("nft", "-f", "-")
	cmd.Stdin = strings.NewReader(rules)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("apply nftables rules: %w (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func installKillSwitch(iface string, server net.IP) error {
	rules, err := killSwitchRules(iface, server)
	if err != nil {
		return err
	}
	return applyNft(rules)
}

func removeKillSwitch() error {
	return applyNft(resetTable)
}

func pinServerRoute(server net.IP) error {
	ip := server.To4()
	if ip == nil {
		return fmt.Errorf("L2TP server address %s is not IPv4", server)
	}
	output, err := exec.Command("ip", "-4", "route", "get", ip.String()).Output() // #nosec G204 -- tolkad IP
	if err != nil {
		return fmt.Errorf("find current route to %s: %w", ip, err)
	}
	gateway, device := parseRoute(string(output))
	if device == "" {
		return fmt.Errorf("no underlay interface found for %s (route: %s)", ip, strings.TrimSpace(string(output)))
	}
	args := []string{"-4", "route", "replace", ip.String() + "/32"}
	if gateway != "" {
		args = append(args, "via", gateway)
	}
	args = append(args, "dev", device)
	if output, err := runIP(args...); err != nil {
		return fmt.Errorf("pin route to %s: %w (%s)", ip, err, strings.TrimSpace(output))
	}
	log.Printf("pinned underlay route for L2TP server %s", ip)
	return nil
}

// removeDefaultRoutes tar bort containerns ursprungliga standardrutter. pppd
// lägger sin rutt efter befintliga rutter med samma metric, så annars används
// aldrig tunneln.
func removeDefaultRoutes(run func(args ...string) (string, error)) error {
	const maxDeletions = 16
	for deleted := 0; ; deleted++ {
		output, err := run("-4", "route", "show", "default")
		if err != nil {
			return fmt.Errorf("list default routes: %w (%s)", err, strings.TrimSpace(output))
		}
		if strings.TrimSpace(output) == "" {
			return nil
		}
		if deleted == maxDeletions {
			return fmt.Errorf("default routes remain after %d deletions", maxDeletions)
		}
		if output, err := run("-4", "route", "del", "default"); err != nil {
			return fmt.Errorf("delete default route: %w (%s)", err, strings.TrimSpace(output))
		}
	}
}

func runIP(args ...string) (string, error) {
	output, err := exec.Command("ip", args...).CombinedOutput() // #nosec G204 -- fast program, inget skal
	return string(output), err
}

func parseRoute(output string) (gateway, device string) {
	fields := strings.Fields(output)
	for i := 0; i < len(fields)-1; i++ {
		switch fields[i] {
		case "via":
			gateway = fields[i+1]
		case "dev":
			device = fields[i+1]
		}
	}
	return gateway, device
}

func checkTunnelReady(name string) error {
	if err := checkInterface(name); err != nil {
		return err
	}
	output, err := exec.Command("ip", "-4", "route", "show", "default").Output()
	if err != nil {
		return errors.New("could not inspect IPv4 default route")
	}
	return validateDefaultRoute(name, string(output))
}

func validateDefaultRoute(name, output string) error {
	devices := defaultRouteDevices(output)
	if len(devices) == 0 {
		return errors.New("IPv4 default route is missing")
	}
	for _, device := range devices {
		if device != name {
			return errors.New("IPv4 default route does not use the PPP interface")
		}
	}
	return nil
}

func defaultRouteDevices(output string) []string {
	var devices []string
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "default" {
			continue
		}
		_, device := parseRoute(line)
		if device == "" {
			return append(devices, "")
		}
		devices = append(devices, device)
	}
	return devices
}

func checkInterface(name string) error {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return errors.New("PPP interface is not present")
	}
	if iface.Flags&net.FlagUp == 0 {
		return errors.New("PPP interface is down")
	}
	return nil
}
