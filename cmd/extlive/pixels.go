package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
)

// pixelFiles are the files extlive pixels writes, of the made-up format the
// pixel-text sample of smidja-extensions draws: two pictures, one that
// holds none and one that is broken.
var pixelFiles = map[string]string{
	"harbour.pixels": "pixels 1\n#1f4e79 #1f4e79 #f2c14e\n#2e75b6 #f2c14e #2e75b6\n#14324a #14324a #14324a\n",
	"meadow.pixels":  "pixels 1\n#9fc5e8 #9fc5e8\n#6aa84f #38761d\n",
	"empty.pixels":   "pixels 1\n",
	"broken.pixels":  "pixels 1\n#1f4e79 #nonsense\n",
}

// pixels writes pixelFiles into -out.
func pixels(args []string) error {
	fs := flag.NewFlagSet("extlive pixels", flag.ContinueOnError)
	out := fs.String("out", "", "the folder to write the files into (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("-out is required")
	}
	for name, text := range pixelFiles {
		if err := writeFile(filepath.Join(*out, name), []byte(text)); err != nil {
			return err
		}
	}
	fmt.Printf("extlive: %d .pixels files in %s\n", len(pixelFiles), *out)
	return nil
}
