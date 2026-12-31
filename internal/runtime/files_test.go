package runtime_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func book(name, folder string) string {
	source := ""
	if folder != "" {
		source = fmt.Sprintf("  source_dir = %q\n", folder)
	}
	return fmt.Sprintf("resource \"metorial_book\" \"a\" {\n  name = %q\n%s}\n", name, source)
}

// expectChanges compares the changes of files since the last check with `put /path`.
func expectChanges(api *fakeAPI, wanted ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := []string{}
		for _, request := range api.writes() {
			if !strings.HasSuffix(request.path, "/files/batch") {
				continue
			}
			for _, item := range request.body["changes"].([]any) {
				change := item.(fields)
				text := fmt.Sprint(change["type"], " ", change["path"])
				if change["content"] != nil {
					text += fmt.Sprint(" ", change["content"])
				}
				if change["file_id"] != nil {
					text += " uploaded"
				}
				got = append(got, text)
			}
		}
		if strings.Join(got, "\n") != strings.Join(wanted, "\n") {
			return fmt.Errorf("changes\n  got:\n%s\n  wanted:\n%s", strings.Join(got, "\n"), strings.Join(wanted, "\n"))
		}
		return nil
	}
}

func update(step resource.TestStep) resource.TestStep {
	step.ConfigPlanChecks = action("metorial_book.a", plancheck.ResourceActionUpdate)
	return step
}

func TestFiles(t *testing.T) {
	t.Parallel()
	api, folder := newFakeAPI(t), t.TempDir()
	write(t, folder, "BOOK.md", "one")
	write(t, folder, "scripts/run.sh", "echo")
	write(t, folder, "logo.png", "\x89PNG\x00\xff")
	write(t, folder, ".DS_Store", "no")
	write(t, folder, ".metorial/manifest.json", "no")
	config := api.config(book("One", folder))

	run(t,
		resource.TestStep{
			Config: config,
			Check:  expectChanges(api, "delete /template.md", "put /BOOK.md one", "put /logo.png uploaded", "put /scripts/run.sh echo"),
		},
		// Only what changed is sent.
		update(resource.TestStep{
			PreConfig: func() {
				write(t, folder, "BOOK.md", "two")
				write(t, folder, "scripts/more.sh", "more")
				if err := os.Remove(filepath.Join(folder, "scripts/run.sh")); err != nil {
					t.Fatal(err)
				}
			},
			Config: config,
			Check:  expectChanges(api, "delete /scripts/run.sh", "put /BOOK.md two", "put /scripts/more.sh more"),
		}),
		resource.TestStep{Config: api.config(book("Two", folder)), Check: expectChanges(api)},
		// Work of others shows up, and an apply brings the folder back.
		update(resource.TestStep{
			PreConfig: func() {
				api.editFile("bok_1", "/BOOK.md", "edited")
				api.editFile("bok_1", "/extra.md", "added")
				api.editFile("bok_1", "/logo.png", "")
			},
			Config: api.config(book("Two", folder)),
			Check:  expectChanges(api, "delete /extra.md", "put /BOOK.md two", "put /logo.png uploaded"),
		}),
		// Without the folder, nobody touches the files.
		resource.TestStep{
			Config: api.config(book("Two", "")),
			Check:  resource.ComposeAggregateTestCheckFunc(expectChanges(api), resource.TestCheckNoResourceAttr("metorial_book.a", "source_hash")),
		},
		resource.TestStep{
			PreConfig: func() { api.editFile("bok_1", "/BOOK.md", "edited") },
			Config:    api.config(book("Two", "")),
			PlanOnly:  true,
		},
		update(resource.TestStep{
			Config: api.config(book("Two", folder)),
			Check:  expectChanges(api, "put /BOOK.md two", "put /logo.png uploaded", "put /scripts/more.sh more"),
		}),
	)
}

// Somebody edits a file between the plan and the apply. It must survive, and the next plan has to show it.
func TestFileChangedAfterThePlan(t *testing.T) {
	t.Parallel()
	api, folder := newFakeAPI(t), t.TempDir()
	write(t, folder, "BOOK.md", "one")
	write(t, folder, "a.txt", "a")
	config := api.config(book("One", folder))

	run(t,
		resource.TestStep{Config: config},
		resource.TestStep{
			PreConfig: func() {
				api.writes()
				write(t, folder, "BOOK.md", "two")
				write(t, folder, "a.txt", "b")
				write(t, folder, "0.txt", "0")
				api.setIntercept(func(_ http.ResponseWriter, request sent) bool {
					if strings.HasSuffix(request.path, "/files/batch") {
						api.records["bok_1"]["$files"].(fields)["/BOOK.md"] = "edited"
					}
					return false
				})
			},
			Config:      config,
			ExpectError: regexp.MustCompile("Changed After the Plan"),
		},
		// What was applied before it stopped isn't sent again.
		update(resource.TestStep{
			PreConfig: func() {
				api.setIntercept(nil)
				if etag := api.records["bok_1"]["$files"].(fields)["/BOOK.md"]; etag != "edited" {
					t.Errorf("BOOK.md was replaced, its etag is %v", etag)
				}
				api.writes()
			},
			Config: config,
			Check:  expectChanges(api, "put /BOOK.md two", "put /a.txt b"),
		}),
	)
}

func TestManyFiles(t *testing.T) {
	t.Parallel()
	api, folder := newFakeAPI(t), t.TempDir()
	write(t, folder, "BOOK.md", "one")
	for i := range 150 {
		write(t, folder, fmt.Sprintf("files/%03d.txt", i), "x")
	}
	sizes := []int{}
	run(t, resource.TestStep{
		Config: api.config(book("One", folder)),
		Check: func(*terraform.State) error {
			for _, request := range api.writes() {
				if changes, ok := request.body["changes"].([]any); ok {
					sizes = append(sizes, len(changes))
				}
			}
			if fmt.Sprint(sizes) != "[100 52]" {
				return fmt.Errorf("batches of %v", sizes)
			}
			return nil
		},
	})
}

func TestUnusableFolders(t *testing.T) {
	t.Parallel()
	api := newFakeAPI(t)
	for name, test := range map[string]struct{ file, content, message string }{
		"without the required file": {"other.md", "x", "has no BOOK.md"},
		"binary markdown":           {"BOOK.md", "\xff\xfe", "isn't text in"},
		"large markdown":            {"BOOK.md", strings.Repeat("x", 5<<20+1), "is too large"},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			write(t, folder, test.file, test.content)
			// Terraform wraps long lines, and where depends on the length of the folder's path.
			message := strings.ReplaceAll(test.message, " ", `\s+`)
			run(t, resource.TestStep{
				Config: api.config(book("One", folder)), ExpectError: regexp.MustCompile(message),
			})
		})
	}
	if writes := api.writes(); len(writes) > 0 {
		t.Fatalf("%d requests were sent", len(writes))
	}
}
