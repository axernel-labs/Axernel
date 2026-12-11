package axernel

import (
	"fmt"
	"iter"
	"strings"
)

// findByName returns the only item with this name. It fails when there is none, or more than one.
func findByName[Item any](
	items iter.Seq2[*Item, error], kind, name string, idAndName func(*Item) (string, string),
) (*Item, error) {
	var found *Item
	var ids []string
	for item, err := range items {
		if err != nil {
			return nil, err
		}
		if id, itemName := idAndName(item); itemName == name {
			found = item
			ids = append(ids, id)
		}
	}

	switch len(ids) {
	case 0:
		return nil, fmt.Errorf("no %s named %q: %w", kind, name, ErrNotFound)
	case 1:
		return found, nil
	default:
		return nil, fmt.Errorf("more than one %s named %q, use an ID instead: %s", kind, name, strings.Join(ids, ", "))
	}
}
