package invalid

import tid "github.com/sumup/typeid"

const bad = "User" + "-ID"

type user struct{}

func (user) Prefix() string { return bad }

type long struct{}

func (long) Prefix() string {
	return "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijkl"
}

type A = tid.Sortable[user]
type B = tid.Random[user]
type C = tid.Random[long]
