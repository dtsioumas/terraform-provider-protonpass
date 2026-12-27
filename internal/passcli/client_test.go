package passcli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const canary = "synthetic-canary-secret-never-echo"

// TestMain lets the test binary act as a fake pass-cli: with
// FAKE_PASS_CLI_LOG set it records argv and stdin, then answers.
func TestMain(m *testing.M) {
	if logPath := os.Getenv("FAKE_PASS_CLI_LOG"); logPath != "" {
		os.Exit(fakePassCLI(logPath))
	}
	os.Exit(m.Run())
}

func fakePassCLI(logPath string) int {
	args := os.Args[1:]
	stdin, _ := readAllIfPiped()
	entry, _ := json.Marshal(map[string]any{"args": args, "stdin": string(stdin)})
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		fmt.Fprintln(f, string(entry))
		f.Close()
	}
	switch {
	case len(args) == 1 && args[0] == "--version":
		fmt.Println(os.Getenv("FAKE_PASS_CLI_VERSION"))
	case len(args) >= 2 && args[0] == "vault" && args[1] == "list":
		fmt.Println(`{"vaults":[{"name":"Operations","vault_id":"v1","share_id":"s1"},{"name":"Dup","vault_id":"v2","share_id":"s2"},{"name":"Dup","vault_id":"v3","share_id":"s3"}]}`)
	case len(args) >= 1 && args[0] == "echo-stdin":
		// Simulates a CLI that echoes its input in an error message.
		fmt.Fprintf(os.Stderr, "Error: bad template %s\n", stdin)
		return 2
	default:
		fmt.Fprintln(os.Stderr, "unknown command")
		return 64
	}
	return 0
}

func readAllIfPiped() ([]byte, error) {
	st, err := os.Stdin.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice != 0 {
		return nil, err
	}
	buf := new(strings.Builder)
	b := make([]byte, 4096)
	for {
		n, err := os.Stdin.Read(b)
		buf.Write(b[:n])
		if err != nil {
			break
		}
	}
	return []byte(buf.String()), nil
}

func fakeClient(t *testing.T, version string) (*Client, string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(t.TempDir(), "calls.jsonl")
	t.Setenv("FAKE_PASS_CLI_LOG", logPath)
	t.Setenv("FAKE_PASS_CLI_VERSION", version)
	return &Client{Path: exe}, logPath
}

func TestCheckVersionAcceptsTheTestedRange(t *testing.T) {
	c, _ := fakeClient(t, "Proton Pass CLI 2.8.2 (281af0b)")
	v, err := c.CheckVersion(context.Background())
	if err != nil || v != (Version{2, 8, 2}) {
		t.Fatalf("got %v, %v", v, err)
	}
}

func TestCheckVersionRefusesUntestedVersions(t *testing.T) {
	for _, out := range []string{"Proton Pass CLI 2.7.9", "Proton Pass CLI 3.0.0", "no version here"} {
		c, _ := fakeClient(t, out)
		if _, err := c.CheckVersion(context.Background()); err == nil {
			t.Errorf("%q: expected a refusal", out)
		}
	}
}

func TestFindVaultRequiresExactlyOneMatch(t *testing.T) {
	c, _ := fakeClient(t, "2.8.2")
	vaults, err := c.ListVaults(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if v, err := FindVault(vaults, "Operations"); err != nil || v.ShareID != "s1" {
		t.Fatalf("got %+v, %v", v, err)
	}
	if _, err := FindVault(vaults, "Dup"); err == nil || !strings.Contains(err.Error(), "use share_id") {
		t.Fatalf("duplicate names must be refused, got %v", err)
	}
	if _, err := FindVault(vaults, "Missing"); err == nil {
		t.Fatal("missing vault must be refused")
	}
}

func TestSecretsTravelOnStdinAndNeverReachDiagnostics(t *testing.T) {
	c, logPath := fakeClient(t, "2.8.2")
	payload, _ := json.Marshal(map[string]any{"title": "T", "fields": []any{map[string]string{"value": canary}}})
	_, err := c.Run(context.Background(), payload, "echo-stdin", "--from-template", "-")
	if err == nil {
		t.Fatal("expected the fake to fail")
	}
	if strings.Contains(err.Error(), canary) {
		t.Fatalf("diagnostic leaked the secret: %v", err)
	}
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	var call struct {
		Args  []string `json:"args"`
		Stdin string   `json:"stdin"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(raw))), &call); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(call.Args, " "), canary) {
		t.Fatal("secret reached argv")
	}
	if !strings.Contains(call.Stdin, canary) {
		t.Fatal("secret did not reach stdin")
	}
}
