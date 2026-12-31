package runtime

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/metorial/terraform-provider-metorial/internal/client"
	"github.com/metorial/terraform-provider-metorial/internal/spec"
)

const (
	maxFileChanges = 100
	maxChangeBytes = 8 << 20
	maxTextBytes   = 5 << 20
	maxNamedFiles  = 20
)

// fileMemory is what Terraform knows about the files of a resource that come from a folder.
type fileMemory struct {
	// Hash is the hash of the folder, once all of it is there.
	Hash string `json:"hash,omitempty"`
	// Known has the files that Terraform wrote.
	Known map[string]knownFile `json:"known,omitempty"`
	// Seen has the etags at the last refresh, which is what a plan is made from.
	Seen map[string]string `json:"seen,omitempty"`
}

type knownFile struct {
	Etag string `json:"etag"`
	Hash string `json:"hash"`
}

// foreign lists what others did to the files since Terraform wrote them.
func (m *fileMemory) foreign() []string {
	result := []string{}
	for _, name := range spec.SortedKeys(m.Seen) {
		if known, ok := m.Known[name]; !ok {
			result = append(result, name+" was added")
		} else if known.Etag != m.Seen[name] {
			result = append(result, name+" was edited")
		}
	}
	for _, name := range spec.SortedKeys(m.Known) {
		if _, ok := m.Seen[name]; !ok {
			result = append(result, name+" was deleted")
		}
	}
	return result
}

func (o *operation) fileEtags(files *spec.Files) (map[string]string, error) {
	response, err := o.request(&files.List, nil)
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	for _, item := range asList(resolve(response, "items")) {
		name, _ := resolve(item, "path").(string)
		etag, _ := resolve(item, "etag").(string)
		if name != "" {
			result[name] = etag
		}
	}
	return result, nil
}

func isDocument(name string) bool {
	extension := strings.ToLower(path.Ext(name))
	return extension == ".md" || extension == ".markdown"
}

func isText(content []byte) bool {
	return len(content) <= maxTextBytes && utf8.Valid(content) && !bytes.Contains(content, []byte{0})
}

// checkFiles finds what the API would refuse, before a part of the folder is there already.
func checkFiles(files *spec.Files, folder string) error {
	found, err := readSource(folder)
	if err != nil {
		return err
	}
	hasRequired := false
	for _, file := range found {
		hasRequired = hasRequired || file.name == files.Required
		if !isDocument(file.name) || isText(file.content) {
			continue
		}
		if len(file.content) > maxTextBytes {
			return fmt.Errorf("%s is too large. A Markdown file can have %d MB", file.name, maxTextBytes>>20)
		}
		return fmt.Errorf("%s isn't text in UTF-8, which a Markdown file has to be", file.name)
	}
	if !hasRequired {
		return fmt.Errorf("%s has no %s", folder, files.Required)
	}
	return nil
}

func bullets(lines []string) string {
	if len(lines) > maxNamedFiles {
		rest := fmt.Sprintf("and %d more", len(lines)-maxNamedFiles)
		lines = append(lines[:maxNamedFiles:maxNamedFiles], rest)
	}
	return "- " + strings.Join(lines, "\n- ")
}

// refreshFiles looks for changes by others. The hash in the state is then empty, so that the next plan
// has something to do.
func (r *genericResource) refreshFiles(op *operation, state, result object, memory *remembered) error {
	files := r.spec.Files
	if files == nil || !isSet(state[files.Attribute]) {
		return nil
	}
	hash := sourceHashOf(r.spec.Attributes)
	if memory.Files == nil {
		result[hash] = nil
		return nil
	}

	seen, err := op.fileEtags(files)
	if err != nil {
		return err
	}
	memory.Files.Seen = seen
	result[hash] = nil
	if memory.Files.Hash != "" && len(memory.Files.foreign()) == 0 {
		result[hash] = memory.Files.Hash
	}
	return nil
}

// planFiles says which work of others an apply would replace.
func (r *genericResource) planFiles(
	ctx context.Context, planned, state object, replacing bool, memory *remembered,
	private privateWriter, diagnostics *diag.Diagnostics,
) {
	files := r.spec.Files
	if files == nil {
		return
	}
	at := diagnosticPath(r.spec.Attributes, files.Attribute)
	folder, isKnown := planned[files.Attribute].(string)

	if isKnown {
		if err := checkFiles(files, folder); err != nil {
			diagnostics.AddAttributeError(at, "Unusable Folder", err.Error())
			return
		}
	}
	if state == nil || replacing || r.client == nil {
		return
	}
	if planned[files.Attribute] == nil {
		if state[files.Attribute] != nil {
			diagnostics.AddAttributeWarning(at, fmt.Sprintf("`%s` Is No Longer Managed", files.Attribute),
				fmt.Sprintf("`%s` was removed from the config. The files stay as they are and can be edited in the dashboard.", files.Attribute))
		}
		return
	}

	if memory.Files != nil {
		if foreign := memory.Files.foreign(); len(foreign) > 0 {
			diagnostics.AddAttributeWarning(at, "Files Changed Outside of Terraform", fmt.Sprintf(
				"Since Terraform wrote the files of this metorial_%s, somebody else changed them, or an apply stopped halfway:\n\n%s\n\n"+
					"Applying makes them the same as in the folder again. To keep something, copy it into the folder first.",
				r.name, bullets(foreign)))
		}
		return
	}

	op := r.operation(ctx, "Planning", planned, state, diagnostics)
	seen, err := op.fileEtags(files)
	if err != nil {
		op.report(err, nil)
		return
	}
	memory.Files = &fileMemory{Seen: seen}
	if len(seen) > 0 {
		diagnostics.AddAttributeWarning(at, "Files Will Be Replaced", fmt.Sprintf(
			"This metorial_%s has files that Terraform didn't write. Applying replaces them with those in the folder, and deletes "+
				"what isn't in it:\n\n%s", r.name, bullets(spec.SortedKeys(seen))))
	}
	diagnostics.Append(private.SetKey(ctx, privateKey, memory.bytes())...)
}

var appliedChanges = regexp.MustCompile(`\((\d+) earlier changes? (?:was|were) applied\)`)

// syncFiles makes the files the same as in the folder. It always returns what is known now, also if
// it stopped halfway.
func (r *genericResource) syncFiles(op *operation, before *fileMemory) (after *fileMemory, ok bool) {
	files := r.spec.Files
	at := diagnosticPath(r.spec.Attributes, files.Attribute)
	folder, _ := op.wanted[files.Attribute].(string)

	if before == nil {
		seen, err := op.fileEtags(files)
		if err != nil {
			op.report(err, nil)
			return nil, false
		}
		before = &fileMemory{Seen: seen}
	}
	after = &fileMemory{Known: maps.Clone(before.Known), Seen: maps.Clone(before.Seen)}
	if after.Known == nil {
		after.Known = map[string]knownFile{}
	}

	found, err := readSource(folder)
	if err != nil {
		op.diagnostics.AddAttributeError(at, "Unreadable Folder", err.Error())
		return after, false
	}
	hash := hashSource(found)
	if hash != op.wanted[sourceHashOf(r.spec.Attributes)] {
		op.diagnostics.AddAttributeError(at, "The Folder Changed",
			"The files in the folder aren't those from the plan any more. Nothing was uploaded. Run it again.")
		return after, false
	}

	type change struct {
		name    string
		file    *sourceFile
		content string
	}
	changes, wanted := []change{}, map[string]bool{}
	puts := []change{}
	for i := range found {
		file := &found[i]
		name := "/" + file.name
		wanted[name] = true
		content := hashSource([]sourceFile{*file})
		if known, ok := before.Known[name]; ok && known.Hash == content && known.Etag == before.Seen[name] {
			continue
		}
		puts = append(puts, change{name: name, file: file, content: content})
	}
	for _, name := range spec.SortedKeys(before.Seen) {
		if !wanted[name] {
			changes = append(changes, change{name: name})
		}
	}
	for name := range after.Known {
		if _, exists := before.Seen[name]; !exists {
			delete(after.Known, name)
		}
	}
	// Deleted first, because a file may now be a folder.
	changes = append(changes, puts...)

	for len(changes) > 0 {
		batch, body, size := 0, []any{}, 0
		for ; batch < len(changes) && batch < maxFileChanges; batch++ {
			next := changes[batch]
			item := object{"type": "delete", "path": next.name}
			if etag, exists := before.Seen[next.name]; exists {
				item["if_match"] = etag
			} else {
				item["if_match"] = nil
			}
			if next.file != nil {
				item["type"] = "put"
				if isText(next.file.content) {
					if size += len(next.file.content); size > maxChangeBytes && batch > 0 {
						break
					}
					item["content"] = string(next.file.content)
				} else {
					id, err := op.client.Upload(path.Base(next.name), next.file.content)
					if err != nil {
						op.diagnostics.AddAttributeError(at, op.title, fmt.Sprintf("%s can't be uploaded: %s", next.file.name, err))
						return after, false
					}
					item["file_id"] = id
				}
			}
			body = append(body, item)
		}

		request, err := op.builder.request(&files.Change, nil)
		if err != nil {
			op.report(err, nil)
			return after, false
		}
		request.Body = object{"changes": body}
		response, err := op.client.Do(op.ctx, request)

		etags, done := map[string]string{}, batch
		if err != nil {
			done = 0
			if match := appliedChanges.FindStringSubmatch(err.Error()); match != nil {
				done, _ = strconv.Atoi(match[1])
			}
			if done > 0 {
				current, listError := op.fileEtags(files)
				if listError != nil {
					done = 0
				}
				etags = current
			}
		} else {
			for _, item := range asList(resolve(response, "items")) {
				name, _ := resolve(item, "path").(string)
				etags[name], _ = resolve(item, "file.etag").(string)
			}
		}

		for _, applied := range changes[:min(done, batch)] {
			delete(after.Known, applied.name)
			delete(after.Seen, applied.name)
			if applied.file != nil {
				after.Known[applied.name] = knownFile{Etag: etags[applied.name], Hash: applied.content}
				after.Seen[applied.name] = etags[applied.name]
			}
		}

		if err != nil {
			var apiError *client.Error
			if errors.As(err, &apiError) && apiError.Status == http.StatusPreconditionFailed {
				op.diagnostics.AddAttributeError(at, "Changed After the Plan",
					"Somebody changed a file after the plan was made. It wasn't replaced. The next plan shows it.\n\n"+err.Error())
			} else {
				op.report(err, nil)
			}
			return after, false
		}
		changes = changes[batch:]
	}

	after.Hash = hash
	return after, true
}

// filesRun says whether the files have to be brought in step.
func (r *genericResource) filesRun(op *operation) bool {
	return r.spec.Files != nil && isSet(op.wanted[r.spec.Files.Attribute]) && op.changed(r.spec.Files.Attribute)
}
