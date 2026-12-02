// Package a holds the fixtures of rule G14. The test files of the
// package carry the assertions, and this file carries the helpers they
// call. The rule reads test files only, so no line of this file
// reports, and the assertion at the end of the file pins that.
//
// Each helper that the rejected cases call acts: it changes a
// package-level variable. A helper that only reads may later stay
// inside an assertion, so these helpers must not read only.
package a

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Item is the value the fixtures assert on.
type Item struct {
	Name  string
	Count int
}

// routes holds the items that createRoute stores, by name.
var routes = map[string]Item{}

// rowCount holds the number of rows that the insert helpers added.
var rowCount int

// failures holds the messages that recordFailure recorded.
var failures []string

// createRoute is the helper the rule rejects inline. It takes the
// testing value, so it stops the test from inside an expression, and it
// stores the item it returns.
func createRoute(t *testing.T, name string) Item {
	t.Helper()
	if name == "" {
		t.Fatal("no name")
	}

	item := Item{Name: name, Count: 3}
	routes[name] = item

	return item
}

// insertRows takes the interface form of the testing value. The rule
// reads testing.TB beside the three pointer types.
func insertRows(tb testing.TB) int {
	tb.Helper()
	rowCount++

	return 3
}

// insertBenchRows takes the benchmark form of the testing value.
func insertBenchRows(b *testing.B) int {
	b.Helper()
	rowCount++

	return 3
}

// insertFuzzRows takes the fuzz form of the testing value.
func insertFuzzRows(f *testing.F) int {
	f.Helper()
	rowCount++

	return 3
}

// subTest returns a testing value. A test writes it in the first
// argument of an assertion, where the rule reads nothing.
func subTest(t *testing.T) *testing.T {
	return t
}

// recordFailure records and returns the failure message of an
// assertion. It takes the testing value, so it can stop the test from
// inside the message arguments of the assertion.
func recordFailure(t *testing.T) string {
	t.Helper()
	message := "the store holds another item"
	failures = append(failures, message)

	return message
}

// wrap takes the result of another call and no testing value. The rule
// reports the call that receives the testing value, and never the call
// around it.
func wrap(item Item) Item { return item }

// buildItem is a pure builder. It takes no testing value, so it cannot
// end the test, and it stays legal inside an assertion.
func buildItem(name string) Item { return Item{Name: name, Count: 3} }

// AssertItem holds the rejected form in production code. The rule reads
// test files only, so this line carries no want comment and must stay
// clean.
func AssertItem(t *testing.T, name string) {
	require.Equal(t, buildItem(name), createRoute(t, name))
}
