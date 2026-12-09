package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aikwen/qoda/internal/appstate"
	"github.com/aikwen/qoda/internal/render"
)

type Service struct {
	cache *renderCache
}

func NewService() *Service {
	return &Service{
		cache: newRenderCache(),
	}
}

func (s *Service) GetCards() (
	[]CardSummary,
	error,
) {
	root := appstate.GetWorkspace()

	return scanCards(root)
}

func (s *Service) SearchCards(
	query string,
) ([]CardSummary, error) {
	cards, err := s.GetCards()
	if err != nil {
		return nil, err
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return cards, nil
	}

	query = strings.ToLower(query)

	result := make(
		[]CardSummary,
		0,
	)

	for _, card := range cards {
		if strings.Contains(
			strings.ToLower(card.Title),
			query,
		) ||
			strings.Contains(
				strings.ToLower(card.ID),
				query,
			) {
			result = append(
				result,
				card,
			)
		}
	}

	return result, nil
}

func (s *Service) GetCard(
	cardID string,
) (*Card, error) {
	root := appstate.GetWorkspace()
	if root == "" {
		return nil, fmt.Errorf(
			"workspace is not configured",
		)
	}

	if !validID(cardID) {
		return nil, fmt.Errorf(
			"invalid card id: %s",
			cardID,
		)
	}

	cardPath := filepath.Join(
		root,
		cardID,
	)

	info, err := os.Stat(cardPath)
	if err != nil {
		return nil, fmt.Errorf(
			"get card %q: %w",
			cardID,
			err,
		)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf(
			"card is not a directory: %s",
			cardID,
		)
	}

	notes, err := scanNotes(cardPath)
	if err != nil {
		return nil, err
	}

	return &Card{
		ID:    cardID,
		Title: cardID,
		Notes: notes,
	}, nil
}

func (s *Service) GetNote(
	cardID string,
	noteID string,
	requestID int64,
) (*Note, error) {
	_ = requestID
	root := appstate.GetWorkspace()
	if root == "" {
		return nil, fmt.Errorf(
			"workspace is not configured",
		)
	}

	if !validID(cardID) {
		return nil, fmt.Errorf(
			"invalid card id: %s",
			cardID,
		)
	}

	if !validID(noteID) {
		return nil, fmt.Errorf(
			"invalid note id: %s",
			noteID,
		)
	}

	cardPath := filepath.Join(
		root,
		cardID,
	)

	notePath := filepath.Join(
		cardPath,
		noteID+".adoc",
	)

	info, err := os.Stat(notePath)
	if err != nil {
		return nil, fmt.Errorf(
			"get note %q: %w",
			noteID,
			err,
		)
	}

	if info.IsDir() {
		return nil, fmt.Errorf(
			"note is not a file: %s",
			noteID,
		)
	}

	html, cached := s.cache.get(
		notePath,
		info,
	)

	if !cached {
		source, err := readNoteSource(
			cardPath,
			noteID,
		)
		if err != nil {
			return nil, err
		}

		/*
		 * 渲染失败由 render 包降级为 fallback HTML。
		 * 只有源文件或 workspace 读取失败才作为 GetNote 错误返回。
		 */
		html = render.AsciiDoc(
			noteID,
			source,
			cardPath,
		)

		s.cache.put(
			notePath,
			info,
			html,
		)
	}

	// CSS 不缓存，修改样式后无需失效 Note HTML 缓存。
	css, err := readStyles(root)
	if err != nil {
		return nil, err
	}

	return &Note{
		ID:    noteID,
		Title: noteID,
		HTML:  html,
		CSS:   css,
	}, nil
}

// validID 限制 ID 只能表示当前层级中的单个名称，
// 避免通过路由参数逃逸 workspace。
func validID(id string) bool {
	if id == "" ||
		id == "." ||
		id == ".." {
		return false
	}

	return filepath.Base(id) == id
}
