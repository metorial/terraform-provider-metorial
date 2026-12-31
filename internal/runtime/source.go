package runtime

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const (
	maxSourceFiles = 5000
	maxSourceBytes = 50 << 20
)

type sourceFile struct {
	name    string
	content []byte
}

func isLeftOut(name string) bool {
	return name == "node_modules" || name == ".git" || name == ".DS_Store" ||
		strings.HasPrefix(name, ".env") || strings.HasPrefix(name, ".metorial")
}

// readSource reads a folder, sorted by name, without what nobody wants to upload.
func readSource(folder string) ([]sourceFile, error) {
	info, err := os.Stat(folder)
	if err != nil {
		return nil, fmt.Errorf("the folder can't be read: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s isn't a folder", folder)
	}
	root, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return nil, err
	}

	files, size := []sourceFile{}, 0
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != root && isLeftOut(entry.Name()) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}

		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s is a link or a special file. Only normal files can be uploaded", name)
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		size += len(content)
		if len(files) == maxSourceFiles || size > maxSourceBytes {
			return fmt.Errorf("the folder is too large. At most %d files with %d MB together can be uploaded",
				maxSourceFiles, maxSourceBytes>>20)
		}

		files = append(files, sourceFile{name: filepath.ToSlash(name), content: content})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s has no files", folder)
	}
	return files, nil
}

func hashSource(files []sourceFile) string {
	hash := sha256.New()
	for _, file := range files {
		content := sha256.Sum256(file.content)
		fmt.Fprintf(hash, "%d:%s:%x\n", len(file.name), file.name, content)
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func sourceBody(files []sourceFile) []any {
	result := make([]any, len(files))
	for i, file := range files {
		if utf8.Valid(file.content) {
			result[i] = object{"filename": file.name, "content": string(file.content), "encoding": "utf-8"}
		} else {
			result[i] = object{
				"filename": file.name,
				"content":  base64.StdEncoding.EncodeToString(file.content),
				"encoding": "base64",
			}
		}
	}
	return result
}
