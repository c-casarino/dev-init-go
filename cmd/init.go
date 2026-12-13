package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initializes a new project",
}

var goCmd = &cobra.Command{
	Use:     "go",
	Aliases: []string{"golang"},
	Args:    cobra.MaximumNArgs(1),
	Short:   "Initializes a new Golang project",
	RunE:    runGoInit,
}

const mainTemplate = `package main

func main() {}
`

func runGoInit(cmd *cobra.Command, args []string) error {
	var repoName, projectDir string

	if len(args) == 1 {
		repoName = args[0]
		projectDir = filepath.Join(".", repoName)

		if _, err := os.Stat(projectDir); err == nil {
			return fmt.Errorf("directory '%s' already exists", projectDir)
		}

		if err := os.MkdirAll(projectDir, 0755); err != nil {
			return fmt.Errorf("it was not possible to create the directory: %w", err)
		}

		fmt.Printf("Initialized empty go project in %s/\n", projectDir)
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}

		projectDir = cwd
		repoName = filepath.Base(cwd)
		fmt.Printf("Reinitialized existing Go project in %s/\n", projectDir)
	}

	goVersion, _ := getGoVersion()

	modulePath := fmt.Sprintf("github.com/c-casarino/%s", repoName)
	modCmd := exec.Command("go", "mod", "init", modulePath)
	modCmd.Dir = projectDir
	modCmd.Stdout = os.Stdout
	modCmd.Stderr = os.Stderr

	if err := modCmd.Run(); err != nil {
		return fmt.Errorf("failed to execute 'go mod init': %w", err)
	}

	if goVersion != "" {
		_ = ensureGoModVersion(filepath.Join(projectDir, "go.mod"), goVersion)
	}

	mainPath := filepath.Join(projectDir, "main.go")
	if err := os.WriteFile(mainPath, []byte(mainTemplate), 0644); err != nil {
		return fmt.Errorf("it was not possible to create main.go: %w", err)
	}

	return nil
}

func getGoVersion() (string, error) {
	out, err := exec.Command("go", "version").Output()
	if err != nil {
		return "", err
	}

	re := regexp.MustCompile(`go(\d+\.\d+(?:\.\d+)?)`)
	matches := re.FindStringSubmatch(string(out))
	if len(matches) < 2 {
		return "", fmt.Errorf("it was not possible to analyze go version: %s", string(out))
	}
	return matches[1], nil
}

func ensureGoModVersion(goModPath, desiredVersion string) error {
	content, err := os.ReadFile(goModPath)
	if err != nil {
		return err
	}
	re := regexp.MustCompile(`(?m)^go \S+`)
	current := re.FindString(string(content))
	if current == "" || strings.TrimPrefix(current, "go ") == desiredVersion {
		return nil
	}
	newContent := strings.Replace(string(content), current, "go "+desiredVersion, 1)
	return os.WriteFile(goModPath, []byte(newContent), 0644)
}

func init() {
	initCmd.AddCommand(goCmd)
	rootCmd.AddCommand(initCmd)
}
