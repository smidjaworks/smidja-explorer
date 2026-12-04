package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// nsisName is the installer's list of the files, beside the portable
// folder.
const nsisName = "installer-files.nsh"

// nsisFiles is an NSIS include with two macros: reflib.installFiles puts
// the portable folder's files, those this run wrote, into $INSTDIR, and
// reflib.removeFiles deletes exactly those names, then the licences'
// folder when it is left empty. Nothing else the folder holds, such as a
// models folder, is in either.
func nsisFiles(dir string, written []string) string {
	files := slices.Clone(written)
	slices.Sort(files)
	var in, out strings.Builder
	in.WriteString("!macro reflib.installFiles\n")
	out.WriteString("!macro reflib.removeFiles\n")
	at := ""
	for _, rel := range files {
		if sub := filepath.Dir(rel); sub != at {
			target := `$INSTDIR`
			if sub != "." {
				target += `\` + sub
			}
			fmt.Fprintf(&in, "    SetOutPath \"%s\"\n", target)
			at = sub
		}
		fmt.Fprintf(&in, "    File \"/oname=%s\" \"%s\"\n", filepath.Base(rel), filepath.Join(dir, rel))
		fmt.Fprintf(&out, "    Delete \"%s\"\n", `$INSTDIR\`+rel)
	}
	in.WriteString("    SetOutPath \"$INSTDIR\"\n!macroend\n")
	out.WriteString("    RMDir \"" + `$INSTDIR\licenses` + "\"\n!macroend\n")
	return "; Written by cmd/portable: the files of the portable folder, for the installer. Do not edit.\n" +
		in.String() + "\n" + out.String()
}
