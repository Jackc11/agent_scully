package cmd

import "os"

func ReadFile(filepath string) (string, error) {
	fileData, err := os.ReadFile(filepath)
	return string(fileData), err
}

func WriteFile(filepath, content string) error {
	err := os.WriteFile(filepath, []byte(content[:]), 0644)
	return err
}
