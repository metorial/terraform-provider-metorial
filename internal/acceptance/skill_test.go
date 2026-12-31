package acceptance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
)

const skillConfig = `
resource "metorial_skill" "a" {
  name       = "Files ${var.run}"
  source_dir = var.folder
}
`

func (s *scenario) skillFiles(id string) map[string]map[string]any {
	s.t.Helper()
	result := map[string]map[string]any{}
	for _, item := range s.call("GET", "/skills/"+id+"/files", nil, nil)["items"].([]any) {
		file := item.(map[string]any)
		result[file["path"].(string)] = file
	}
	return result
}

func (s *scenario) editSkill(id, path, content string) {
	s.t.Helper()
	s.call("PUT", "/skills/"+id+"/files", nil, map[string]any{"path": path, "content": content})
}

func (s *scenario) hasSkillFiles(id, wanted string) {
	s.t.Helper()
	paths := []string{}
	for path := range s.skillFiles(id) {
		paths = append(paths, path)
	}
	for _, path := range strings.Fields(wanted) {
		if s.skillFiles(id)[path] == nil {
			s.t.Errorf("%s is missing in %v", path, paths)
		}
	}
	if len(paths) != len(strings.Fields(wanted)) {
		s.t.Errorf("the skill has %v instead of %s", paths, wanted)
	}
}

// The folder decides about the files, but never without showing what of somebody else's work it replaces.
func TestAccScenarioSkillFiles(t *testing.T) {
	s := newScenario(t, "")
	folder := t.TempDir()
	s.variables["folder"] = config.StringVariable(folder)
	write := func(name, content string) {
		file := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("SKILL.md", "# One\n\n\n")
	write("docs/a.md", "A")
	write("run.sh", "echo one\n")
	write("logo.png", "\x89PNG\x00\xff")

	id, kept := "", ""
	step := func(checks ...func()) func() {
		return func() {
			id = s.ids["metorial_skill.a"]
			for _, check := range checks {
				check()
			}
		}
	}

	s.run(
		s.step(skillConfig, step(func() {
			s.hasSkillFiles(id, "/SKILL.md /docs/a.md /run.sh /logo.png")
			kept = s.skillFiles(id)["/logo.png"]["etag"].(string)
		})),
		before(updates(s.step(skillConfig, step(func() {
			s.hasSkillFiles(id, "/SKILL.md /docs/b.md /run.sh /logo.png")
			s.same("the etag of the file that wasn't changed", &kept, s.skillFiles(id)["/logo.png"]["etag"].(string))
		})), "metorial_skill.a"), func() {
			write("SKILL.md", "# Two\n")
			write("run.sh", "echo two\n")
			write("docs/b.md", "B")
			if err := os.Remove(filepath.Join(folder, "docs/a.md")); err != nil {
				t.Fatal(err)
			}
		}),
		// Somebody edits, adds and deletes files. The plan has something to do, and the apply restores the folder.
		before(updates(s.step(skillConfig, step(func() {
			s.hasSkillFiles(id, "/SKILL.md /docs/b.md /run.sh /logo.png")
		})), "metorial_skill.a"), func() {
			s.editSkill(id, "/SKILL.md", "# Edited\n")
			s.editSkill(id, "/extra.md", "Extra")
			s.call("POST", "/skills/"+id+"/files/batch", nil, map[string]any{
				"changes": []any{map[string]any{"type": "delete", "path": "/logo.png"}},
			})
		}),
		// A file may become a folder.
		before(updates(s.step(skillConfig, step(func() {
			s.hasSkillFiles(id, "/SKILL.md /docs/b.md /run.sh/start.sh /logo.png")
		})), "metorial_skill.a"), func() {
			if err := os.Remove(filepath.Join(folder, "run.sh")); err != nil {
				t.Fatal(err)
			}
			write("run.sh/start.sh", "echo three\n")
		}),
	)
}
