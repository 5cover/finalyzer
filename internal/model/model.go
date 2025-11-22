package model

// PositionKey uniquely identifies an enum declaration location.
type PositionKey struct {
	File   string `json:"file"`
	Line   uint32 `json:"line"`
	Column uint32 `json:"column"`
}

// Enumerator represents a single enum constant with a resolved numeric value.
type Enumerator struct {
	Name  string `json:"name"`
	Value int64  `json:"value"`
}

// Enum holds metadata for a discovered enum declaration.
type Enum struct {
	File        string       `json:"file"`
	Line        uint32       `json:"line"`
	Column      uint32       `json:"column"`
	TagName     *string      `json:"tagName,omitempty"`
	TypedefName *string      `json:"typedefName,omitempty"`
	Enumerators []Enumerator `json:"enumerators"`
}

// EnumReport is the JSON payload emitted by `finalyzer analyze`.
type EnumReport struct {
	ConfigID string `json:"configId"`
	Enums    []Enum `json:"enums"`
}

// EnumInstance couples an enum definition with its originating configuration.
type EnumInstance struct {
	ConfigID string
	Enum     Enum
}
