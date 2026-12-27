// Package passcli runs the official Proton Pass CLI.
//
// Rule 1 of docs/design.md: secret values reach pass-cli on stdin only. Every
// method takes secrets as a stdin payload, never as an argument, and every
// error is redacted against that payload before it leaves this package.
package passcli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Supported pass-cli versions: [MinVersion, MaxVersionExclusive).
var (
	MinVersion          = Version{2, 8, 0}
	MaxVersionExclusive = Version{3, 0, 0}
)

// Version is a pass-cli semantic version.
type Version struct{ Major, Minor, Patch int }

func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }

// Less reports whether v sorts before o.
func (v Version) Less(o Version) bool {
	if v.Major != o.Major {
		return v.Major < o.Major
	}
	if v.Minor != o.Minor {
		return v.Minor < o.Minor
	}
	return v.Patch < o.Patch
}

var versionPattern = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)`)

// ParseVersion extracts the first x.y.z from pass-cli --version output.
func ParseVersion(out string) (Version, error) {
	m := versionPattern.FindStringSubmatch(out)
	if m == nil {
		return Version{}, errors.New("no version in pass-cli --version output")
	}
	var parts [3]int
	for i := range parts {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return Version{}, err
		}
		parts[i] = n
	}
	return Version{parts[0], parts[1], parts[2]}, nil
}

// Client runs pass-cli as a child process.
type Client struct {
	// Path is the pass-cli executable; "pass-cli" resolves through PATH.
	Path string
}

// Run executes pass-cli with args, feeding stdin when it is not nil. args
// must never contain a secret; stdin carries them instead.
func (c *Client) Run(ctx context.Context, stdin []byte, args ...string) ([]byte, error) {
	path := c.Path
	if path == "" {
		path = "pass-cli"
	}
	cmd := exec.CommandContext(ctx, path, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		code := -1
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		}
		return nil, &CommandError{
			Command:  commandName(args),
			ExitCode: code,
			Stderr:   redact(firstLine(stderr.String()), stdin),
		}
	}
	return stdout.Bytes(), nil
}

// CommandError describes a failed pass-cli call without secret values.
type CommandError struct {
	Command  string
	ExitCode int
	Stderr   string
}

func (e *CommandError) Error() string {
	return fmt.Sprintf("pass-cli %s failed (exit %d): %s", e.Command, e.ExitCode, e.Stderr)
}

// CheckVersion refuses pass-cli versions outside the tested range.
func (c *Client) CheckVersion(ctx context.Context) (Version, error) {
	out, err := c.Run(ctx, nil, "--version")
	if err != nil {
		return Version{}, err
	}
	v, err := ParseVersion(string(out))
	if err != nil {
		return Version{}, err
	}
	if v.Less(MinVersion) || !v.Less(MaxVersionExclusive) {
		return v, fmt.Errorf("pass-cli %s is outside the tested range [%s, %s)", v, MinVersion, MaxVersionExclusive)
	}
	return v, nil
}

// Vault is one entry of pass-cli vault list.
type Vault struct {
	Name    string `json:"name"`
	VaultID string `json:"vault_id"`
	ShareID string `json:"share_id"`
}

// ListVaults returns the vaults the session can see.
func (c *Client) ListVaults(ctx context.Context) ([]Vault, error) {
	out, err := c.Run(ctx, nil, "vault", "list", "--output", "json")
	if err != nil {
		return nil, err
	}
	var body struct {
		Vaults []Vault `json:"vaults"`
	}
	if err := json.Unmarshal(out, &body); err != nil {
		return nil, errors.New("pass-cli vault list returned malformed JSON")
	}
	return body.Vaults, nil
}

// FindVault returns the single vault with the given name.
func FindVault(vaults []Vault, name string) (Vault, error) {
	var found []Vault
	for _, v := range vaults {
		if v.Name == name {
			found = append(found, v)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return Vault{}, fmt.Errorf("no vault named %q", name)
	default:
		return Vault{}, fmt.Errorf("%d vaults are named %q; use share_id", len(found), name)
	}
}

func commandName(args []string) string {
	var words []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") || len(words) == 3 {
			break
		}
		words = append(words, a)
	}
	return strings.Join(words, " ")
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}

// redact removes every string value of a JSON stdin payload from msg, so a
// CLI that echoes its input cannot leak a secret through a diagnostic.
func redact(msg string, stdin []byte) string {
	if len(stdin) == 0 {
		return msg
	}
	var payload any
	if json.Unmarshal(stdin, &payload) != nil {
		return "[redacted: non-JSON input]"
	}
	for _, s := range stringsIn(payload) {
		if len(s) >= 4 {
			msg = strings.ReplaceAll(msg, s, "[redacted]")
		}
	}
	return msg
}

func stringsIn(v any) []string {
	switch t := v.(type) {
	case string:
		return []string{t}
	case []any:
		var out []string
		for _, e := range t {
			out = append(out, stringsIn(e)...)
		}
		return out
	case map[string]any:
		var out []string
		for _, e := range t {
			out = append(out, stringsIn(e)...)
		}
		return out
	}
	return nil
}
