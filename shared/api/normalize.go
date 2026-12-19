package api

import (
	"regexp"
	"strings"

	"go.laravel.com/web"

	"app/shared/publicid"
)

// NormalizeInput normalizes input by naming convention before route binding and validation, the same way in every
// project:
//   - Public ids are lowercase ULIDs that clients may send in upper case: ULID-shaped route parameters and
//     `id`/`*_id` fields are lowercased, so lookups compare exactly.
//   - Query strings and form posts carry booleans as text: `is_*`/`has_*` fields with "true"/"false"/"1"/"0" (or
//     1/0) become real booleans, so they validate and filter like JSON booleans.
//
// Other values pass unchanged.
type NormalizeInput struct{}

var routeParameter = regexp.MustCompile(`\{([a-z_]+)[^}]*\}`)

func (NormalizeInput) Handle(r *web.Request, next web.Next) *web.Response {
	for _, match := range routeParameter.FindAllStringSubmatch(r.Route().URI, -1) {
		name := match[1]
		r.SetPathValue(name, publicid.Normalize(r.PathValue(name)))
	}

	r.Transform(normalizeField)

	return next(r)
}

func normalizeField(key string, value any) any {
	name := key[strings.LastIndexByte(key, '.')+1:]

	switch {
	case name == "id" || strings.HasSuffix(name, "_id"):
		if text, ok := value.(string); ok {
			return publicid.Normalize(text)
		}
	case strings.HasPrefix(name, "is_") || strings.HasPrefix(name, "has_"):
		return boolean(value)
	}

	return value
}

func boolean(value any) any {
	switch v := value.(type) {
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true":
			return true
		case "0", "false":
			return false
		}
	case float64:
		switch v {
		case 1:
			return true
		case 0:
			return false
		}
	}

	return value
}
