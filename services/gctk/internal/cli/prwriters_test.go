package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
)

// permissions answers each login's permission on a repository as GitHub states
// it, "" for a login that names no account, and records each one asked. err
// fails every read.
type permissions struct {
	of    map[string]string
	err   error
	asked []string
}

func (p *permissions) Permission(repo, login string) (string, error) {
	p.asked = append(p.asked, repo+" "+login)
	if p.err != nil {
		return "", p.err
	}
	return p.of[login], nil
}

// writersWith runs gctk pr writers with args over p, on the host it names.
func writersWith(t *testing.T, p *permissions, args ...string) (string, string, int, string) {
	t.Helper()
	host := ""
	was := prWritersGitHub
	prWritersGitHub = func(h string) pr.Permissions { host = h; return p }
	t.Cleanup(func() { prWritersGitHub = was })
	var out, errb bytes.Buffer
	code := Run(append([]string{"pr", "writers"}, args...), "", &out, &errb)
	return out.String(), errb.String(), code, host
}

// The logins that can write, admin or write, print as one array in the order
// given, each once and each asked once; read, none and a login that names no
// account cannot write.
func TestPRWritersPrintsTheLoginsThatCanWrite(t *testing.T) {
	p := &permissions{of: map[string]string{"operator": "admin", "zook-bot": "write", "octocat": "read",
		"vercel[bot]": "none"}}
	out, errs, code, host := writersWith(t, p, "--repo", "github.com/acme/widgets",
		"octocat", "zook-bot", "operator", "zook-bot", "vercel[bot]", "gone")
	if code != 0 || out != `["zook-bot","operator"]`+"\n" || errs != "" {
		t.Fatalf("exit %d, out %q, err %q", code, out, errs)
	}
	if host != "github.com" || len(p.asked) != 5 || p.asked[0] != "acme/widgets octocat" {
		t.Fatalf("asked %q of %q, want each of the five logins once of acme/widgets", p.asked, host)
	}
}

// A permission that does not read prints nothing and exits 2, since a login
// left out would read as one that cannot write.
func TestPRWritersPrintsNothingWhenAPermissionDoesNotRead(t *testing.T) {
	p := &permissions{err: errors.New("gh: error connecting to api.github.com")}
	out, errs, code, _ := writersWith(t, p, "--repo", "github.com/acme/widgets", "operator")
	if code != 2 || out != "" || !strings.Contains(errs, "whether operator can write to acme/widgets did not read") {
		t.Fatalf("exit %d, out %q, err %q", code, out, errs)
	}
}

func TestPRWritersRefusesAUsage(t *testing.T) {
	for _, args := range [][]string{
		{"--repo", "acme/widgets", "operator"},
		{"--repo", "github.com/acme", "operator"},
		{"--repo", "github.com/acme/widgets/more", "operator"},
		{"--repo", "github.com/acme/widgets"},
		{"--repo", "github.com/acme/widgets", " "},
	} {
		p := &permissions{}
		if out, _, code, _ := writersWith(t, p, args...); code != 1 || out != "" || len(p.asked) != 0 {
			t.Errorf("%q: exit %d, out %q, asked %q, want a usage refusal that asks nothing", args, code, out, p.asked)
		}
	}
}
