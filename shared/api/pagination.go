package api

import (
	"net/http"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"
)

const (
	perPage    = 15
	maxPerPage = 100
)

// Paginated answers one page of query as {data, meta}, with present shaping the page's rows (use Each for a
// function of one row). The client picks the page with `page` and its size with `per_page` (1 to 100, default 15).
func Paginated[T any](r *web.Request, query *model.Builder[T], present func([]T) (any, error)) *web.Response {
	rows, err := query.Paginate(r, r.Page(pageSize(r.URL.Query().Get("per_page"))))
	if err != nil {
		return web.Fail(err)
	}

	data, err := present(rows.Items())
	if err != nil {
		return web.Fail(err)
	}

	meta := &PageMeta{CurrentPage: rows.CurrentPage(), LastPage: rows.LastPage(), PerPage: rows.PerPage(), Total: rows.Total()}

	return web.JSON(envelope(r, http.StatusOK, MessageOK, data, meta))
}

// Each presents every row with resource.
func Each[T, R any](resource func(T) R) func([]T) (any, error) {
	return func(rows []T) (any, error) {
		return Map(rows, resource), nil
	}
}

// Map turns each row into its resource; an empty list stays an empty JSON array, never null.
func Map[T, R any](rows []T, resource func(T) R) []R {
	data := make([]R, 0, len(rows))
	for _, row := range rows {
		data = append(data, resource(row))
	}

	return data
}

func pageSize(value string) int {
	size, err := strconv.Atoi(value)
	if err != nil {
		return perPage
	}

	return max(1, min(size, maxPerPage))
}
