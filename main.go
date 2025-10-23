package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Expected at least 1 command to execute")
		return
	}

	args := os.Args[1:]
	command := args[0]

	switch command {
	case "setup":
		user := getParamByIndex(args, slices.Index(args, "--user")+1)
		email := getParamByIndex(args, slices.Index(args, "--email")+1)
		origin := getParamByIndex(args, slices.Index(args, "--origin")+1)
		branch := getParamByIndex(args, slices.Index(args, "--branch")+1)

		err := setupRepo(RepoConfig{
			origin:     origin,
			branchName: branch,
			localUser:  user,
			localEmail: email,
		})
		if err != nil {
			fmt.Printf("%v", err)
			return
		}
	case "push":
		if len(args) < 2 {
			fmt.Println("Commit message is required")
			return
		}
		message := args[1]
		err := executePush(PushParams{message: message})
		if err != nil {
			fmt.Printf("%v", err)
			return
		}
	}
}

func getParamByIndex(arr []string, idx int) string {
	if idx <= 0 || idx >= len(arr) {
		return ""
	}

	return arr[idx]
}

type RepoConfig struct {
	origin     string
	branchName string
	localUser  string
	localEmail string
}

func setupRepo(cfg RepoConfig) error {
	err := exec.Command("git", "init").Run()
	if err != nil {
		return err
	}

	if cfg.branchName != "" {
		err := exec.Command("git", "branch", "-M", cfg.branchName).Run()
		if err != nil {
			return err
		}
	}

	if cfg.origin != "" {
		err := exec.Command("git", "remote", "add", "origin", cfg.origin).Run()
		if err != nil {
			return err
		}
	}

	if cfg.localUser != "" {
		err := exec.Command("git", "config", "--local", "user.name", cfg.localUser).Run()
		if err != nil {
			return err
		}
	}

	if cfg.localEmail != "" {
		err := exec.Command("git", "config", "--local", "user.email", cfg.localEmail).Run()
		if err != nil {
			return err
		}
	}

	return nil
}

type PushParams struct {
	message string
	mode    string
}

func executePush(params PushParams) error {
	branchOut, err := exec.Command("git", "branch").Output()
	if err != nil {
		return err
	}

	branch := string(branchOut[2 : len(branchOut)-1])
	println(len(branch))

	if params.mode == "" {
		params.mode = "-u"
	}

	bgCommands := [][]string{
		{"git", "add", "."},
		{"git", "commit", "-m", params.message},
		{"git", "push", params.mode, "origin", branch},
	}

	for _, bgCmd := range bgCommands {
		cmd := exec.Command(bgCmd[0], bgCmd[1:]...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		if err != nil {
			return err
		}
	}
	fmt.Printf("Push request executed successfully")
	return nil
}
