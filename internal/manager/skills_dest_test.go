package manager

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// A folder without SKILL.md is not listed as a skill, but it is still the
// person's: adding a skill with its name must neither fill nor delete it.
func TestAddCustomSkillKeepsAnExistingFolder(t *testing.T) {
	home := t.TempDir()
	mine := filepath.Join(home, "skills", "notas", "borrador.md")
	if err := os.MkdirAll(filepath.Dir(mine), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mine, []byte("mío"), 0o600); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "notas")
	if err := os.MkdirAll(src, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: notas\ndescription: Toma notas\n---\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (Manager{Home: home, Target: "claude"}).AddCustomSkill(src); err == nil {
		t.Fatal("se aceptó una carpeta que ya existe")
	}
	if got, err := os.ReadFile(mine); err != nil || string(got) != "mío" {
		t.Fatalf("se perdió el archivo: %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(home, "skills", "notas", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("se escribió dentro de la carpeta: %v", err)
	}
}

// Copying the profile's own skills folder would copy the copy without end.
func TestAddCustomSkillRejectsAFolderThatContainsTheProfile(t *testing.T) {
	home := filepath.Join(t.TempDir(), "perfil")
	for _, dir := range []string{filepath.Join(home, "skills"), home} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		skill := "---\nname: " + filepath.Base(dir) + "\ndescription: Prueba\n---\n"
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skill), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := (Manager{Home: home, Target: "claude"}).AddCustomSkill(dir); err == nil {
			t.Fatalf("se aceptó %s", dir)
		}
		if _, err := os.Stat(filepath.Join(home, "skills", filepath.Base(dir))); !os.IsNotExist(err) {
			t.Fatal("se empezó a copiar")
		}
	}
}

// The skills folder may be a link into the chosen one.
func TestAddCustomSkillStopsAtALinkedDestination(t *testing.T) {
	root := t.TempDir()
	home, src := filepath.Join(root, "perfil"), filepath.Join(root, "dot")
	real, link := filepath.Join(src, "claude", "skills"), filepath.Join(home, "skills")
	for _, dir := range []string{home, real} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: dot\ndescription: Prueba\n---\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, real).CombinedOutput(); err != nil {
			t.Skipf("sin junction: %v %s", err, out)
		}
	} else if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	if _, err := (Manager{Home: home, Target: "claude"}).AddCustomSkill(src); err == nil {
		t.Fatal("se copió la carpeta dentro de sí misma")
	}
	if _, err := os.Stat(filepath.Join(real, "dot")); !os.IsNotExist(err) {
		t.Fatal("quedaron restos de la copia")
	}
}
