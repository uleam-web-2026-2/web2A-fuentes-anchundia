package fidelizacion

import "net/http"

func origenesFront() []string { return OrigenesFront() }

func IPDeUsuario(r *http.Request) (string, error) {
	return ResolverIPDeUsuario(r.RemoteAddr, r.Header.Get("CF-Connecting-IP"))
}
