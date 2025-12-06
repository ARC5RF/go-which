package which

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ARC5RF/go-blame"
)

func MustFirst(looking_for string) string {
	matches, err := All(looking_for)
	if err != nil {
		panic(err)
	}
	if len(matches) < 1 {
		fmt.Println("which.MustFirst could not find " + looking_for)
		os.Exit(1)
		return ""
	}
	return matches[0]
}

func All(looking_for string) ([]string, error) {
	output := []string{}

	if len(looking_for) < 1 {
		return nil, blame.O0(errors.New("first argument must have at least one character"))
	}

	env_path := os.Getenv("PATH")
	entries := strings.Split(env_path, ":")
	for _, entry := range entries {
		dir_entries, dir_err := os.ReadDir(entry)
		if dir_err != nil {
			if os.IsNotExist(dir_err) {
				continue
			}
			return nil, dir_err
		}
		for _, dir_entry := range dir_entries {
			info, info_err := dir_entry.Info()
			if info_err != nil {
				return nil, info_err
			}
			if info.IsDir() {
				continue
			}
			if info.Mode()&0111 != 0 {
				den := dir_entry.Name()
				if strings.HasPrefix(den, looking_for) {
					output = append(output, filepath.Join(entry, den))
				}
			}
		}
	}
	return output, nil
}
