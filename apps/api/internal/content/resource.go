// Package content is the descriptor-driven engine behind the generic public
// and admin content endpoints. Every table/column name used in SQL comes from
// the descriptors in registry.go, never from request input.
package content

import "encoding/json"

// Kind is the editor/storage type of a field.
type Kind string

const (
	KindText     Kind = "text"
	KindTextarea Kind = "textarea"
	KindHTML     Kind = "html"
	KindInt      Kind = "int"
	KindBool     Kind = "bool"
	KindList     Kind = "list" // JSON array of strings
	KindFile     Kind = "file" // media URL/path
	KindURL      Kind = "url"  // absolute http(s) URL
	KindEmail    Kind = "email"
	KindDate     Kind = "date"     // "2006-01-02"
	KindDatetime Kind = "datetime" // RFC3339, stored UTC
	KindEnum     Kind = "enum"     // one of Options
	KindRef      Kind = "ref"      // BIGINT FK to resource Ref
	KindRefs     Kind = "refs"     // many-to-many to Ref via JoinTable
)

// Field describes one editable column (or, for refs, one join relation).
// Translatable fields have a nullable English twin column "<Name>_en".
type Field struct {
	Name         string `json:"name"`
	Label        string `json:"label"`
	Kind         Kind   `json:"kind"`
	Translatable bool   `json:"translatable"`
	Required     bool   `json:"required"`
	Filterable   bool   `json:"filterable"`
	Searchable   bool   `json:"searchable"`
	// DetailOnly omits the field from public LIST responses (kept on detail and in admin).
	DetailOnly bool `json:"-"`
	// Private omits the field from every public response (admin only).
	Private bool     `json:"-"`
	Options []string `json:"options,omitempty"`
	Ref     string   `json:"ref,omitempty"`
	// Default is used on create when the field is absent from the body.
	Default any `json:"default,omitempty"`
	// MaxLen caps string length in characters (0 = kind default).
	MaxLen int `json:"max_len,omitempty"`

	JoinTable string `json:"-"`
	JoinFK    string `json:"-"` // join column pointing at this resource
	JoinRefFK string `json:"-"` // join column pointing at Ref
}

// HasColumn reports whether the field is stored in the resource's own table.
func (f Field) HasColumn() bool { return f.Kind != KindRefs }

// maxLen returns the effective string length limit (0 = unlimited).
func (f Field) maxLen() int {
	if f.MaxLen > 0 {
		return f.MaxLen
	}
	switch f.Kind {
	case KindText, KindEmail, KindEnum:
		return 255
	case KindURL, KindFile:
		return 512
	case KindTextarea:
		return 65535
	}
	return 0
}

// Visibility decides which rows the public endpoints may return.
type Visibility int

const (
	VisActiveFlag Visibility = iota // is_active = 1
	VisPublished                    // status='published' AND published_at <= now (UTC)
	VisAlways
)

func (v Visibility) String() string {
	switch v {
	case VisActiveFlag:
		return "active_flag"
	case VisPublished:
		return "published"
	default:
		return "always"
	}
}

// MarshalJSON encodes the visibility as its string name.
func (v Visibility) MarshalJSON() ([]byte, error) { return json.Marshal(v.String()) }

// Resource describes one content table.
type Resource struct {
	Name       string     `json:"name"`
	Table      string     `json:"-"`
	Label      string     `json:"label"`
	Fields     []Field    `json:"fields"`
	HasSlug    bool       `json:"has_slug"`
	SlugFrom   string     `json:"slug_from,omitempty"`
	Visibility Visibility `json:"visibility"`
	// AdminOnly resources are not served by the generic public routes.
	AdminOnly    bool   `json:"admin_only"`
	DefaultOrder string `json:"-"`
	// SlugFilters are public list filters that match by the slug of a
	// related row (e.g. ?category=<slug>).
	SlugFilters []SlugFilter `json:"-"`
	// FilterAliases maps an extra public query param to a Filterable field.
	FilterAliases map[string]string `json:"-"`
	// RelatedBy names a ref field; public detail adds "related": up to
	// RelatedLimit other visible rows sharing that ref.
	RelatedBy    string `json:"-"`
	RelatedLimit int    `json:"-"`
}

// SlugFilter describes a query param matched against another table's slug.
// With JoinTable empty, Column on the resource's table is compared to the id
// of the RefTable row with that slug. Otherwise the match goes through the
// join table (JoinFK -> this table's id, JoinRefFK -> RefTable id).
type SlugFilter struct {
	Param     string
	RefTable  string
	Column    string
	JoinTable string
	JoinFK    string
	JoinRefFK string
}

// Field returns the field with the given name.
func (r Resource) Field(name string) (Field, bool) {
	for _, f := range r.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// displayField is the column shown when this resource is referenced.
func (r Resource) displayField() (Field, bool) {
	for _, n := range []string{"name", "title", "label", "question"} {
		if f, ok := r.Field(n); ok {
			return f, true
		}
	}
	return Field{}, false
}

// refKey is the public JSON key for a ref field: "author_id" → "author".
func refKey(f Field) string {
	if len(f.Name) > 3 && f.Name[len(f.Name)-3:] == "_id" {
		return f.Name[:len(f.Name)-3]
	}
	return f.Name
}
