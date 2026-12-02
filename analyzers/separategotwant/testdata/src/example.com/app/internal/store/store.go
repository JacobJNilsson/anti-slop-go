// Package store holds the same helper as the suite package beside it.
// No pattern of the setting names this package, so it stays production
// code and the rule reads no line of it.
package store

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Item is the value the helper stores.
type Item struct {
	Name  string
	Count int
}

// items holds the items that Create stores, by name.
var items = map[string]Item{}

// Create stores the value under test and returns it.
func Create(t *testing.T, name string) Item {
	t.Helper()
	item := Item{Name: name, Count: 3}
	items[name] = item

	return item
}

// AssertItem holds the rejected form in production code.
func AssertItem(t *testing.T, name string) {
	require.Equal(t, Item{Name: name, Count: 3}, Create(t, name))
}
