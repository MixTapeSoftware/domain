package main

// Tests for bin/domain-index, the script the hooks run: it downloads the program
// for this machine once, checks it against the committed checksums, and runs it.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/MixTapeSoftware/domain/internal/mocknotion"
)

type plugin struct {
	t                       *testing.T
	launcher, cache, cached string
	releases                string
}

// installPlugin copies the launcher into a plugin folder of its own, with a
// release to download that is the program under test.
func installPlugin(t *testing.T, checksum func(real string) string) *plugin {
	t.Helper()
	root := t.TempDir()
	p := &plugin{t: t, launcher: filepath.Join(root, "plugin", "bin", "domain-index"), cache: filepath.Join(root, "cache"), releases: filepath.Join(root, "releases")}
	name := fmt.Sprintf("domain-index-%s-%s", runtime.GOOS, runtime.GOARCH)
	program, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(program)
	want := checksum(hex.EncodeToString(sum[:]))
	script, err := os.ReadFile(filepath.Join(repoRoot, "bin", "domain-index"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		p.launcher: script,
		filepath.Join(root, "plugin", "bin", "VERSION"):       []byte("9.9.9\n"),
		filepath.Join(root, "plugin", "bin", "checksums.txt"): []byte("0000  domain-index-other-os\n" + want + "  " + name + "\n"),
		filepath.Join(p.releases, "v9.9.9", name):             program,
	}
	for file, data := range files {
		os.MkdirAll(filepath.Dir(file), 0o755)
		if err := os.WriteFile(file, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p.cached = filepath.Join(p.cache, "bin", name+"-"+want)
	return p
}

func (p *plugin) run(cwd string, env []string, args ...string) string {
	p.t.Helper()
	cmd := exec.Command("sh", append([]string{p.launcher}, args...)...)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "DOMAIN_CACHE_DIR="+p.cache, "DOMAIN_INDEX_RELEASES=file://"+p.releases, "DOMAIN_NOTION_API_BASE="+base, "NOTION_TOKEN="+mocknotion.Token)
	cmd.Env = append(cmd.Env, env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		p.t.Fatalf("the launcher must exit 0: %s\n%s", err, stderr.String())
	}
	if stderr.Len() > 0 {
		p.t.Errorf("the launcher wrote to stderr: %s", stderr.String())
	}
	return stdout.String()
}

func same(real string) string { return real }

func TestTheLauncherDownloadsTheProgramOnceChecksItAndRunsIt(t *testing.T) {
	p := installPlugin(t, same)
	dir := makeProject(t, project{})

	// A prompt never waits for a download, and has nothing to say without one.
	equal(t, p.run(dir, nil, "delta"), "")
	if exists(p.cached) {
		t.Fatal("delta downloaded the program")
	}

	out := p.run(dir, nil, "full")
	match(t, out, `^# Domain index: Online Orders`)
	match(t, out, `Titles for a bounded context: sh "`+p.launcher+`" context "<bounded context>"`)
	equal(t, mode(t, p.cached), os.FileMode(0o755))

	// From then on it runs the copy it has.
	os.RemoveAll(p.releases)
	match(t, p.run(dir, nil, "context", "shipping"), `^# Domain index: titles for Shipping`)
	match(t, p.run(filepath.Join(dir, "src", "ordering"), nil, "full"), `^# Domain index: Online Orders`)
}

func TestTheLauncherRefusesADownloadThatDoesntMatchTheCommittedChecksum(t *testing.T) {
	p := installPlugin(t, func(real string) string { return strings.Repeat("0", 64) })
	dir := makeProject(t, project{})
	out := p.run(dir, nil, "full")
	match(t, out, `^Domain index unavailable: the domain-index program downloaded from file://.* doesn't match the plugin's bin/checksums\.txt\. Use the Notion MCP`)
	equal(t, lineCount(out), 1)
	left, _ := os.ReadDir(filepath.Join(p.cache, "bin"))
	equal(t, len(left), 0)
}

func TestTheLauncherSaysWhenTheProgramCantBeDownloaded(t *testing.T) {
	p := installPlugin(t, same)
	os.RemoveAll(p.releases)
	dir := makeProject(t, project{})
	match(t, p.run(dir, nil, "full"), `^Domain index unavailable: the domain-index program couldn't be downloaded from file://`)
	match(t, p.run(dir, nil, "search", "cart"), `^Domain index unavailable: the domain-index program couldn't be downloaded`)
	equal(t, p.run(dir, nil, "delta"), "")
}

func TestInAProjectThatIsntSetUpTheLauncherDownloadsNothingForAHook(t *testing.T) {
	p := installPlugin(t, same)
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	os.Mkdir(filepath.Join(dir, "sub"), 0o755)
	for _, cwd := range []string{dir, filepath.Join(dir, "sub")} {
		equal(t, p.run(cwd, nil, "full"), "")
		equal(t, p.run(cwd, nil, "delta"), "")
	}
	if exists(filepath.Join(p.cache, "bin")) {
		t.Error("a hook downloaded the program in a project that isn't set up")
	}
	// A command an agent ran always answers.
	match(t, p.run(dir, nil, "search", "cart"), `^No \.domain/config\.json here`)
}

func TestDomainIndexBinRunsAProgramBuiltLocally(t *testing.T) {
	p := installPlugin(t, func(string) string { return "unused" })
	os.RemoveAll(p.releases)
	dir := makeProject(t, project{})
	match(t, p.run(dir, []string{"DOMAIN_INDEX_BIN=" + binary}, "full"), `^# Domain index: Online Orders`)
}

func TestHookConfigurationsRunTheLauncherForBothTools(t *testing.T) {
	type hooks struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Command                string  `json:"command"`
				Timeout                float64 `json:"timeout"`
				AdditionalContextLimit float64 `json:"additionalContextLimit"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	read := func(into any, path ...string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(append([]string{repoRoot}, path...)...))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, into); err != nil {
			t.Fatal(err)
		}
	}
	var claude, codex hooks
	read(&claude, "hooks", "hooks.json")
	read(&codex, "hooks", "codex-hooks.json")
	for root, cfg := range map[string]hooks{"${CLAUDE_PLUGIN_ROOT}": claude, "${PLUGIN_ROOT}": codex} {
		start := cfg.Hooks["SessionStart"][0]
		equal(t, start.Matcher, "startup|resume|clear|compact")
		equal(t, start.Hooks[0].Command, `sh "`+root+`/bin/domain-index" full`)
		equal(t, cfg.Hooks["UserPromptSubmit"][0].Hooks[0].Command, `sh "`+root+`/bin/domain-index" delta`)
		// The first session start may download the program (15 s at most) before the index's own 3 s.
		if start.Hooks[0].Timeout < 20 {
			t.Errorf("%s: SessionStart times out after %v s", root, start.Hooks[0].Timeout)
		}
	}
	// Codex spills hook output above ~2,500 tokens by default; the index can reach about 2,700.
	if limit := codex.Hooks["SessionStart"][0].Hooks[0].AdditionalContextLimit; limit < 9500/3.5 {
		t.Errorf("Codex additionalContextLimit is %v", limit)
	}
	var manifest struct {
		Hooks   string `json:"hooks"`
		Version string `json:"version"`
	}
	read(&manifest, ".codex-plugin", "plugin.json")
	equal(t, manifest.Hooks, "./hooks/codex-hooks.json")

	// The launcher downloads the release named in bin/VERSION, so it moves with the plugin's version.
	version, err := os.ReadFile(filepath.Join(repoRoot, "bin", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	equal(t, manifest.Version, strings.TrimSpace(string(version)))
	read(&manifest, ".claude-plugin", "plugin.json")
	equal(t, manifest.Version, strings.TrimSpace(string(version)))
}

func TestTheLauncherRunsTheProgramForAConfigInTheHomeFolder(t *testing.T) {
	p := installPlugin(t, same)
	dir := makeProject(t, project{})
	moveConfigHome(t, dir)
	match(t, p.run(filepath.Join(dir, "src", "ordering"), nil, "full"), `^# Domain index: Online Orders`)

	outside, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(outside, "parcel")
	gitIn(t, dir, "worktree", "add", "-q", "-b", "feature/parcel-tracking", worktree)
	match(t, p.run(worktree, nil, "full"), `^# Domain index: Online Orders`)

	// Under another user's home the project isn't set up, so a hook downloads nothing.
	q := installPlugin(t, same)
	equal(t, q.run(dir, []string{"HOME=" + outside}, "full"), "")
	if exists(filepath.Join(q.cache, "bin")) {
		t.Error("a hook downloaded the program for a config in someone else's home folder")
	}
}
