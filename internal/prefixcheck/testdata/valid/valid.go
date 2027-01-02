package valid

import tid "github.com/sumup/typeid"

type empty struct{}

func (empty) Prefix() string { return "" }

type event struct{}

func (event) Prefix() string { return "event_destination" }

type dynamic string

func (d dynamic) Prefix() string { return string(d) }

type unused struct{}

func (unused) Prefix() string { return "NotATypeID" }

type A = tid.Sortable[empty]
type B = tid.Random[event]
type C = tid.Random[dynamic]
