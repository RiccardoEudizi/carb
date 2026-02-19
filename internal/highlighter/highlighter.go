package highlighter

import (
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

type Token struct {
	Type  chroma.TokenType
	Value string
}

type Highlighter struct {
	lexer chroma.Lexer
	style *chroma.Style
}

var extensionToLexer = map[string]string{
	".ts":     "typescript",
	".tsx":    "tsx",
	".js":     "javascript",
	".jsx":    "jsx",
	".go":     "go",
	".py":     "python",
	".rb":     "ruby",
	".rs":     "rust",
	".java":   "java",
	".c":      "c",
	".cpp":    "cpp",
	".h":      "c",
	".hpp":    "cpp",
	".cs":     "csharp",
	".swift":  "swift",
	".kt":     "kotlin",
	".scala":  "scala",
	".php":    "php",
	".html":   "html",
	".css":    "css",
	".scss":   "scss",
	".json":   "json",
	".yaml":   "yaml",
	".yml":    "yaml",
	".toml":   "toml",
	".xml":    "xml",
	".sh":     "bash",
	".bash":   "bash",
	".zsh":    "bash",
	".sql":    "sql",
	".md":     "markdown",
	".vue":    "vue",
	".svelte": "svelte",
}

func New(filePath string, themeName string) (*Highlighter, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	lexerName, ok := extensionToLexer[ext]
	if !ok {
		lexerName = "text"
	}

	lexer := lexers.Get(lexerName)
	if lexer == nil {
		lexer = lexers.Fallback
	}

	style := styles.Get(themeName)
	if style == nil {
		style = styles.Get("dracula")
	}

	return &Highlighter{
		lexer: lexer,
		style: style,
	}, nil
}

func (h *Highlighter) Tokenize(code string) ([]Token, error) {
	iterator, err := h.lexer.Tokenise(nil, code)
	if err != nil {
		return nil, err
	}

	tokens := iterator.Tokens()
	result := make([]Token, 0, len(tokens))
	for _, t := range tokens {
		result = append(result, Token{
			Type:  t.Type,
			Value: t.Value,
		})
	}

	return result, nil
}

func (h *Highlighter) GetColor(tokenType chroma.TokenType) string {
	entry := h.style.Get(tokenType)
	if entry.Colour.IsSet() {
		return entry.Colour.String()
	}
	return "#ffffff"
}

func (h *Highlighter) GetStyle() *chroma.Style {
	return h.style
}
