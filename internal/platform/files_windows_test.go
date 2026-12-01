//go:build windows

package platform

import "testing"

// linkForTest makes a junction, which needs no privilege.
func linkForTest(t *testing.T, link, target string) { junction(t, link, target) }
