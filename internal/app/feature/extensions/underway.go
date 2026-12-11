package extensions

// The calls under way (docs/design/extensions.md §21, step 2.4): while a
// hook call runs, its ID names the extension, so smidja run by the tool during
// it with SMIDJA_CALL makes the extension's writes, not the owner's.

// underway notes the call callID to the extension id as under way; done
// ends it.
func (x *Extensions) underway(callID, id string) (done func()) {
	x.open.Store(callID, id)
	return func() { x.open.Delete(callID) }
}

// CallOf is the extension whose hook call callID is under way; false when
// none is: the call ended, or the app never made it.
func (x *Extensions) CallOf(callID string) (string, bool) {
	if callID == "" {
		return "", false
	}
	id, ok := x.open.Load(callID)
	if !ok {
		return "", false
	}
	s, ok := id.(string)
	return s, ok
}
