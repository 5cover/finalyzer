package clangdriver

import (
	"fmt"
	"path/filepath"

	"github.com/5cover/finalyzer/internal/compiledb"
	"github.com/5cover/finalyzer/internal/model"

	"github.com/go-clang/clang-v14/clang"
)

// Session owns a libclang index instance used to parse translation units.
type Session struct {
	index clang.Index
}

// NewSession creates a new libclang session.
func NewSession() *Session {
	index := clang.NewIndex(0, 0)
	return &Session{index: index}
}

// Close releases the underlying libclang index.
func (s *Session) Close() {
	if s == nil {
		return
	}
	s.index.Dispose()
}

// ExtractEnums parses a translation unit and returns all enums discovered within.
func (s *Session) ExtractEnums(cmd compiledb.Command) ([]model.Enum, error) {
	if s == nil {
		return nil, fmt.Errorf("libclang session is not initialized")
	}

	absFile, err := cmd.AbsFile()
	if err != nil {
		return nil, fmt.Errorf("resolve translation unit path: %w", err)
	}

	args := cmd.ArgsWithoutCompiler()
	var root clang.TranslationUnit
	clangErr := s.index.ParseTranslationUnit2(absFile, args, nil, 0, &root)
	if clangErr != 0 {
		return nil, fmt.Errorf("clang parse failed: %s", clangErr.String())
	}
	defer root.Dispose()

	var enums []model.Enum
	root.TranslationUnitCursor().Visit(func(c, parent clang.Cursor) clang.ChildVisitResult {
		if c.Kind() == clang.Cursor_EnumDecl && c.IsCursorDefinition() {
			enum := s.buildEnum(c, parent)
			if enum != nil {
				enums = append(enums, *enum)
			}
			return clang.ChildVisit_Continue
		}
		return clang.ChildVisit_Recurse
	})
	return enums, nil
}

func (s *Session) buildEnum(cursor, parent clang.Cursor) *model.Enum {
	filePath, line, column := extractLocation(cursor)
	if filePath == "" {
		return nil
	}

	var enumerators []model.Enumerator
	cursor.Visit(func(c, _ clang.Cursor) clang.ChildVisitResult {
		if c.Kind() == clang.Cursor_EnumConstantDecl {
			enumerators = append(enumerators, model.Enumerator{
				Name:  c.Spelling(),
				Value: c.EnumConstantDeclValue(),
			})
		}
		return clang.ChildVisit_Continue
	})

	tagName := optionalString(cursor.Spelling())
	var typedefName *string
	if parent.Kind() == clang.Cursor_TypedefDecl {
		typedefName = optionalString(parent.Spelling())
	}

	return &model.Enum{
		File:        filePath,
		Line:        line,
		Column:      column,
		TagName:     tagName,
		TypedefName: typedefName,
		Enumerators: enumerators,
	}
}

func extractLocation(cursor clang.Cursor) (string, uint32, uint32) {
	loc := cursor.Location()
	file, line, column, _ := loc.ExpansionLocation()
	path := file.TryGetRealPathName()
	if path == "" {
		path = file.Name()
	}
	if !filepath.IsAbs(path) {
		abs, err := filepath.Abs(path)
		if err == nil {
			path = abs
		}
	}
	return filepath.Clean(path), line, column
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	copied := value
	return &copied
}
