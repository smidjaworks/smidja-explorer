package modelmanager

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// scripts/check-system.ps1 tells a person what works on their computer
// before they have the app, so it repeats the app's numbers. These tests
// hold it to them: change the script when one fails.

func checkSystemScript(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile("../../../../scripts/check-system.ps1")
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestCheckSystemAsksForTheAppsCardAndDriver(t *testing.T) {
	script := checkSystemScript(t)
	for _, want := range []string{
		fmt.Sprintf("$MinDriver = %d\n", minDriver),
		fmt.Sprintf("$MinCompute = [version]'%d.%d'\n", minComputeMajor, minComputeMinor),
	} {
		if !strings.Contains(script, want) {
			t.Errorf("check-system.ps1 lacks %q", want)
		}
	}
}

func TestCheckSystemKnowsTheCataloguesMemory(t *testing.T) {
	script := checkSystemScript(t)
	roles := map[string]c.ModelRole{
		"Image": c.RoleEmbedderImage, "Art": c.RoleTaggerImage, "Photo": c.RoleTaggerImagePhoto,
		"Describe": c.RoleCaptionerImage, "Text": c.RoleEmbedderText, "Face": c.RoleRecogniserFace,
	}
	for name, role := range roles {
		usual, lightest := roleMemory(t, role)
		want := regexp.MustCompile(fmt.Sprintf(`(?m)^    %s\s+= @\{ Usual = %d; Lightest = %d \}$`, name, usual, lightest))
		if !want.MatchString(script) {
			t.Errorf("check-system.ps1: %s should be Usual = %d; Lightest = %d", name, usual, lightest)
		}
	}
}

// roleMemory is the card's memory the role's default model takes, and its
// lightest one, in MB.
func roleMemory(t *testing.T, role c.ModelRole) (usual, lightest int) {
	t.Helper()
	cat, err := models.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range cat.Entries {
		if !slices.Contains(e.Roles, role) {
			continue
		}
		if e.Default {
			usual = e.VRAMMB
		}
		if lightest == 0 || e.VRAMMB < lightest {
			lightest = e.VRAMMB
		}
	}
	return usual, lightest
}
