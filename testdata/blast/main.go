package main

import (
	"fmt"
	"io"
	"net/http"
)

type Store interface{ Get(key string) string }

type memStore struct{}

func (memStore) Get(key string) string { return key }

type Service struct{ store Store }

func (s Service) Lookup(key string) string { return s.store.Get(key) }

// unset is never assigned, so no value reaches the call in fromUnset.
var unset Store

func fromUnset() string { return unset.Get("unset") }

func handle(svc Service, w io.Writer) { io.WriteString(w, svc.Lookup("handled")) }

func unused() string { return "dead" }

func main() {
	svc := Service{store: memStore{}}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { handle(svc, w) })
	fmt.Println(svc.Lookup("direct"), fromUnset())
}
