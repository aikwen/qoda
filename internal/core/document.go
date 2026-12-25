package core

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"
)

const sortFileName = ".sort"

type Document struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// listDocuments 查询 root 下 dir 指定的相对目录，返回直属的 AsciiDoc 文档。
// dir 为 "." 时查询根目录，不递归扫描。
// 优先应用 .sort 中的自定义顺序，剩余文档按名称顺序追加。
func listDocuments(root *os.Root, dir string) ([]Document, error) {
	entries, err := fs.ReadDir(root.FS(), dir)
	if err != nil {
		return nil, err
	}

	documents := make([]Document, 0, len(entries))

	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}

		name := entry.Name()

		if !strings.EqualFold(path.Ext(name), ".adoc") {
			continue
		}

		documents = append(documents, Document{
			Name: name,
			Path: path.Join(dir, name),
		})
	}

	order, err := readDocumentOrder(root, dir)
	if err != nil {
		return nil, err
	}

	return applyDocumentOrder(documents, order), nil
}

// readDocumentOrder 读取目录下的 .sort 文件。
// 忽略空行和重复项，以首次出现的位置为准。
func readDocumentOrder(root *os.Root, dir string) ([]string, error) {
	file, err := root.Open(path.Join(dir, sortFileName))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}

		return nil, err
	}
	defer file.Close()

	var order []string
	seen := make(map[string]struct{})

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())

		if name == "" {
			continue
		}

		if _, exists := seen[name]; exists {
			continue
		}

		seen[name] = struct{}{}
		order = append(order, name)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return order, nil
}

// applyDocumentOrder 应用自定义文档顺序。
// 忽略不存在的文档，未声明的文档保持原有顺序并追加到末尾。
func applyDocumentOrder(documents []Document, order []string) []Document {
	if len(order) == 0 {
		return documents
	}

	byName := make(map[string]Document, len(documents))

	for _, doc := range documents {
		name := strings.TrimSuffix(doc.Name, ".adoc")
		byName[name] = doc
	}

	result := make([]Document, 0, len(documents))

	for _, name := range order {
		if doc, exists := byName[name]; exists {
			result = append(result, doc)
			delete(byName, name)
		}
	}

	for _, doc := range documents {
		name := strings.TrimSuffix(doc.Name, ".adoc")

		if _, exists := byName[name]; exists {
			result = append(result, doc)
		}
	}

	return result
}
