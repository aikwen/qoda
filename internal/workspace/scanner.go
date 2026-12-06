package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	stylesDirName = "styles"
	styleFileName = "index.css"
	sortFileName  = "sort"
)

var excludedCardDirs = map[string]struct{}{
	stylesDirName: {},
}

// scanCards 扫描 workspace 的一级目录。
// dot 开头目录和 Qoda 保留目录不会作为 Card。
func scanCards(
	root string,
) ([]CardSummary, error) {
	if root == "" {
		return []CardSummary{}, nil
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf(
			"read workspace: %w",
			err,
		)
	}

	cards := make(
		[]CardSummary,
		0,
		len(entries),
	)

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()

		if strings.HasPrefix(name, ".") {
			continue
		}

		if _, excluded := excludedCardDirs[name]; excluded {
			continue
		}

		cardPath := filepath.Join(
			root,
			name,
		)

		noteCount, err := countNotes(cardPath)
		if err != nil {
			return nil, err
		}

		cards = append(
			cards,
			CardSummary{
				ID:        name,
				Title:     name,
				NoteCount: noteCount,
			},
		)
	}

	// 文件系统顺序不稳定，Card 统一按名称排序。
	slices.SortFunc(
		cards,
		func(a, b CardSummary) int {
			return strings.Compare(
				strings.ToLower(a.Title),
				strings.ToLower(b.Title),
			)
		},
	)

	return cards, nil
}

// countNotes 只统计 Card 根目录直属的 .adoc 文件。
func countNotes(
	cardPath string,
) (int, error) {
	entries, err := os.ReadDir(cardPath)
	if err != nil {
		return 0, fmt.Errorf(
			"read card %q: %w",
			cardPath,
			err,
		)
	}

	count := 0

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if strings.EqualFold(
			filepath.Ext(entry.Name()),
			".adoc",
		) {
			count++
		}
	}

	return count, nil
}

// scanNotes 扫描 Card 根目录直属的 Note，并应用可选的 sort 顺序。
func scanNotes(
	cardPath string,
) ([]NoteSummary, error) {
	entries, err := os.ReadDir(cardPath)
	if err != nil {
		return nil, fmt.Errorf(
			"read card %q: %w",
			cardPath,
			err,
		)
	}

	notes := make(
		[]NoteSummary,
		0,
		len(entries),
	)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := filepath.Ext(entry.Name())
		if !strings.EqualFold(ext, ".adoc") {
			continue
		}

		id := strings.TrimSuffix(
			entry.Name(),
			ext,
		)

		notes = append(
			notes,
			NoteSummary{
				ID:    id,
				Title: id,
			},
		)
	}

	// sort 未声明的 Note 保持确定的名称顺序。
	slices.SortFunc(
		notes,
		func(a, b NoteSummary) int {
			return strings.Compare(
				strings.ToLower(a.Title),
				strings.ToLower(b.Title),
			)
		},
	)

	order, err := readNoteOrder(cardPath)
	if err != nil {
		return nil, err
	}

	if len(order) == 0 {
		return notes, nil
	}

	return applyNoteOrder(
		notes,
		order,
	), nil
}

// readNoteOrder 读取 Card 下的 sort 文件。
// 每一行对应一个 Note ID，不包含 .adoc 扩展名。
func readNoteOrder(
	cardPath string,
) ([]string, error) {
	path := filepath.Join(
		cardPath,
		sortFileName,
	)

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}

		return nil, fmt.Errorf(
			"read note order %q: %w",
			path,
			err,
		)
	}

	lines := strings.Split(
		string(data),
		"\n",
	)

	order := make(
		[]string,
		0,
		len(lines),
	)

	seen := make(map[string]struct{})

	for _, line := range lines {
		id := strings.TrimSpace(line)
		if id == "" {
			continue
		}

		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}

		order = append(
			order,
			id,
		)
	}

	return order, nil
}

// applyNoteOrder 只调整 sort 中实际存在的 Note。
// 未声明的 Note 按原有名称顺序追加在末尾。
func applyNoteOrder(
	notes []NoteSummary,
	order []string,
) []NoteSummary {
	byID := make(
		map[string]NoteSummary,
		len(notes),
	)

	for _, note := range notes {
		byID[note.ID] = note
	}

	result := make(
		[]NoteSummary,
		0,
		len(notes),
	)

	used := make(
		map[string]struct{},
		len(order),
	)

	for _, id := range order {
		note, exists := byID[id]
		if !exists {
			continue
		}

		result = append(
			result,
			note,
		)

		used[id] = struct{}{}
	}

	for _, note := range notes {
		if _, exists := used[note.ID]; exists {
			continue
		}

		result = append(
			result,
			note,
		)
	}

	return result
}

// readNoteSource 读取指定 Note 的 AsciiDoc 源文。
func readNoteSource(
	cardPath string,
	noteID string,
) (string, error) {
	path := filepath.Join(
		cardPath,
		noteID+".adoc",
	)

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf(
			"read note %q: %w",
			noteID,
			err,
		)
	}

	return string(data), nil
}

// readStyles 读取 workspace 约定的样式文件。
// 样式文件是可选项，不存在时返回空样式。
func readStyles(
	root string,
) (string, error) {
	path := filepath.Join(
		root,
		stylesDirName,
		styleFileName,
	)

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}

		return "", fmt.Errorf(
			"read stylesheet %q: %w",
			path,
			err,
		)
	}

	return string(data), nil
}
