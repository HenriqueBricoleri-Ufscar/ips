package engine

import (
	"net/url"
	"strings"
)

// Decodifica uma vez, sem limpar segmentos como ".." nem reordenar parâmetros.
// O sinal de mais representa espaço apenas na consulta.
func normalizeURI(uri string) string {
	path, query, hasQuery := strings.Cut(uri, "?")
	if decoded, err := url.PathUnescape(path); err == nil {
		path = decoded
	}
	if !hasQuery {
		return path
	}
	if decoded, err := url.QueryUnescape(query); err == nil {
		query = decoded
	}
	return path + "?" + query
}
