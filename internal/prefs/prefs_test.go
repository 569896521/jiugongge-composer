package prefs

import (
	"path/filepath"
	"testing"
)

func TestDefaultOpenFolderIsOn(t *testing.T) {
	if !Default().OpenAfterExport {
		t.Fatal("default should open the folder")
	}
}

func TestLoadMissingIsDefault(t *testing.T) {
	p, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !p.OpenAfterExport || p.LastOutput != "" {
		t.Fatalf("%+v", p)
	}
}

func TestSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jiugongge", "settings.json")
	in := Prefs{OpenAfterExport: false, LastOutput: `C:\图片\拼图.png`}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("got %+v", out)
	}
}

func TestSelectCommandDoesNotLaunch(t *testing.T) {
	exe, args := SelectCommand(`C:\Users\a\拼图.png`)
	if exe != "explorer" || len(args) != 1 || args[0] != "/select,"+filepath.Clean(`C:\Users\a\拼图.png`) {
		t.Fatalf("%s %q", exe, args)
	}
}

func TestOpenFolderRejectsEmptyAndNonWindows(t *testing.T) {
	if err := OpenFolder(""); err == nil {
		t.Fatal("empty path")
	}
	err := OpenFolder(`C:\图片\拼图.png`)
	if err == nil {
		t.Fatal("expected an error off Windows or a start")
	}
}
