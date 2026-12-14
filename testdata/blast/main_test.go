package main

import "testing"

type fakeStore struct{}

func (fakeStore) Get(key string) string { return "fake" }

func lookupWithFake(key string) string { return Service{store: fakeStore{}}.Lookup(key) }

func TestLookup(t *testing.T) {
	if lookupWithFake("k") != "fake" {
		t.Fail()
	}
}
