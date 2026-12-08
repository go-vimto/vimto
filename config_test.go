package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/go-quicktest/qt"
)

func TestParseConfigFromTOML(t *testing.T) {
	tmp := t.TempDir()

	want := &config{"A", "", nil, "B", "C", "", "", false, nil, nil}

	have := *want
	qt.Assert(t, qt.IsNil(parseConfigFromTOML(tmp, &have)))
	qt.Assert(t, qt.DeepEquals(&have, want),
		qt.Commentf("config shouldn't change if file doesn't exist"))

	toml := []byte(`
kernel = "foo"
memory = "bar"
`)

	err := os.WriteFile(filepath.Join(tmp, configFileName), toml, 0644)
	qt.Assert(t, qt.IsNil(err))

	qt.Assert(t, qt.IsNil(parseConfigFromTOML(tmp, &have)))
	qt.Assert(t, qt.DeepEquals(&have, &config{
		Kernel: "foo", Memory: "bar", SMP: want.SMP,
	}))
}

func TestConfigRelativePaths(t *testing.T) {
	tmp := t.TempDir()
	qt.Assert(t, qt.IsNil(os.Mkdir(filepath.Join(tmp, "kernel"), 0755)))

	mustWriteConfig(t, tmp, `
kernel = "kernel"
userland = "example.org/image:tag"
volumes = [{ host = "data", guest = "/data" }, { host = "/abs" }]
`)

	var cfg config
	qt.Assert(t, qt.IsNil(parseConfigFromTOML(tmp, &cfg)))
	qt.Assert(t, qt.Equals(cfg.Kernel, filepath.Join(tmp, "kernel")))
	qt.Assert(t, qt.Equals(cfg.Userland, "example.org/image:tag"))
	qt.Assert(t, qt.DeepEquals(cfg.Volumes, []volume{
		{filepath.Join(tmp, "data"), "/data"},
		{"/abs", "/abs"},
	}))
}

func TestRefuseExtraneousConfig(t *testing.T) {
	tmp := t.TempDir()

	mustWriteConfig(t, tmp, `bazbar = 1`)
	qt.Assert(t, qt.ErrorIs(parseConfigFromTOML(tmp, &config{}), errUnrecognisedKeys))
}

func TestFindGitRoot(t *testing.T) {
	root, err := findGitRoot(t.TempDir())
	qt.Assert(t, qt.IsNil(err))
	qt.Assert(t, qt.Equals(root, ""))

	wd, err := os.Getwd()
	qt.Assert(t, qt.IsNil(err))

	root, err = findGitRoot(".")
	qt.Assert(t, qt.IsNil(err))
	qt.Assert(t, qt.Equals(root, wd))
}

func TestFindConfigFile(t *testing.T) {
	root := t.TempDir()
	output, err := exec.Command("git", "-C", root, "init").CombinedOutput()
	qt.Assert(t, qt.IsNil(err), qt.Commentf("output: %s", string(output)))

	_, err = findConfigFile(root)
	qt.Assert(t, qt.ErrorIs(err, os.ErrNotExist))

	subdir := filepath.Join(root, "subdir")
	qt.Assert(t, qt.IsNil(os.Mkdir(subdir, 0755)))

	rootCfg := mustWriteConfig(t, root, `foo=1`)
	f, err := findConfigFile(subdir)
	qt.Assert(t, qt.IsNil(err))
	qt.Assert(t, qt.Equals(f.Name(), rootCfg))

	subdirCfg := mustWriteConfig(t, subdir, `foo=2`)
	f, err = findConfigFile(subdir)
	qt.Assert(t, qt.IsNil(err))
	f.Close()
	qt.Assert(t, qt.Equals(f.Name(), subdirCfg))

	f, err = findConfigFile(root)
	qt.Assert(t, qt.IsNil(err))
	f.Close()
	qt.Assert(t, qt.Equals(f.Name(), rootCfg))
}

func TestDefaultConfig(t *testing.T) {
	var have config
	md, err := toml.DecodeFile("testdata/default.toml", &have)
	qt.Assert(t, qt.IsNil(err))
	qt.Assert(t, qt.HasLen(md.Undecoded(), 0))
	qt.Assert(t, qt.DeepEquals(&have, defaultConfig))

	// Ensure every field in defaultConfig is present in testdata/default.toml.
	var buf bytes.Buffer
	qt.Assert(t, qt.IsNil(toml.NewEncoder(&buf).Encode(defaultConfig)))

	var unused config
	wantMD, err := toml.NewDecoder(&buf).Decode(&unused)
	qt.Assert(t, qt.IsNil(err))
	for _, key := range wantMD.Keys() {
		qt.Assert(t, qt.IsTrue(md.IsDefined(key...)), qt.Commentf("missing key %s", key))
	}
}

func TestConfigFlags(t *testing.T) {
	var cfg config
	fs := configFlags("test", &cfg)
	fs.SetOutput(io.Discard)

	err := fs.Parse([]string{"-kernel", ":foo"})
	qt.Assert(t, qt.IsNotNil(err))

	cfg.Kernel = "example.org/image:bar"
	err = fs.Parse([]string{"-kernel", ":foo"})
	qt.Assert(t, qt.IsNil(err))
	qt.Assert(t, qt.Equals(cfg.Kernel, "example.org/image:foo"))
}

func mustWriteConfig(tb testing.TB, dir, contents string) string {
	tb.Helper()
	filename := filepath.Join(dir, configFileName)
	qt.Assert(tb, qt.IsNil(os.WriteFile(filename, []byte(contents), 0644)))
	return filename
}
