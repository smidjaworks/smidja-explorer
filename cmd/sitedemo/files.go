package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"

	"reflib/internal/productsite"
)

func readCredits(name string) ([]productsite.Credit, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var c productsite.Credits
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return c.Pictures, nil
}

// readDemo reads the demo written before, for its samples; none yet is an empty demo.
func readDemo(name string) (productsite.Demo, error) {
	var d productsite.Demo
	data, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	return d, json.Unmarshal(data, &d)
}

func writeDemo(name string, d productsite.Demo) error {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(name, append(data, '\n'), 0o644)
}
