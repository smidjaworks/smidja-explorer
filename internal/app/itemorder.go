package app

import (
	"context"
	"slices"

	"reflib/internal/api"
)

// keyItemOrders is the setting of how the rows of each list are ordered
// (board 123): one map by the list's name.
const keyItemOrders = "itemOrders"

// maxOrderKeys is the most keys one list keeps: far more than any of its
// rows, so a bad call cannot grow the setting without end.
const maxOrderKeys = 1000

// isItemOrder says whether a list's order is one the settings keep: a list
// ItemOrderLists names, with no sort or one it offers.
func isItemOrder(list string, o api.ItemOrder) bool {
	sorts, ok := api.ItemOrderLists[list]
	return ok && (o.Sort == "" || slices.Contains(sorts, o.Sort))
}

// itemOrderOf is an order as it is stored: each key once, in the order first
// given, at most maxOrderKeys of them.
func itemOrderOf(o api.ItemOrder) api.ItemOrder {
	keys := namesOf(o.Keys)
	if len(keys) > maxOrderKeys {
		keys = keys[:maxOrderKeys]
	}
	return api.ItemOrder{Sort: o.Sort, Keys: keys}
}

// isDefaultOrder says whether an order is the list's default: no sort and
// no keys of the owner's.
func isDefaultOrder(o api.ItemOrder) bool { return o.Sort == "" && len(o.Keys) == 0 }

// storedItemOrders are the orders kept, those of lists or sorts no longer
// offered left out; none when nothing is stored.
func storedItemOrders(ctx context.Context, k *Core) (map[string]api.ItemOrder, error) {
	stored, err := readSettingOr(ctx, k.Lib, keyItemOrders, map[string]api.ItemOrder{})
	out := map[string]api.ItemOrder{}
	for list, o := range stored {
		if isItemOrder(list, o) && !isDefaultOrder(o) {
			out[list] = itemOrderOf(o)
		}
	}
	return out, err
}

func errItemOrder(list, sort string) error {
	return fail(api.APIInvalid, api.ReasonItemOrder, "The settings do not keep this order of rows",
		map[string]string{"list": list, "sort": sort})
}

// SaveItemOrder stores how the rows of one list are ordered (board 123),
// with a call of its own like SaveList; the other lists are kept. An order
// with no sort and no keys takes the list back to its default.
func (s *SettingsService) SaveItemOrder(list string, order api.ItemOrder) error {
	if !isItemOrder(list, order) {
		return errItemOrder(list, order.Sort)
	}
	s.lists.Lock()
	defer s.lists.Unlock()
	ctx := context.Background()
	orders, err := storedItemOrders(ctx, s.core)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	if isDefaultOrder(order) {
		delete(orders, list)
	} else {
		orders[list] = itemOrderOf(order)
	}
	return s.core.Put(ctx, keyItemOrders, orders)
}
