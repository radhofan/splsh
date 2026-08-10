package cli

import (
	"fmt"
)

const Version = "0.1.0"

type CLI struct{}

func New() *CLI {
	return &CLI{}
}

func (c *CLI) Execute(args []string) int {
	if len(args) == 0 {
		c.printHelp()
		return 0
	}

	subCmd := args[0]
	cmdArgs := args[1:]

	switch subCmd {
	case "init":
		return c.runInit(cmdArgs)
	case "install":
		return c.runInstall(cmdArgs)
	case "list":
		return c.runList(cmdArgs)
	case "env":
		return c.runEnv(cmdArgs)
	case "remove":
		return c.runRemove(cmdArgs)
	case "version", "--version", "-v":
		fmt.Printf("splsh version %s\n", Version)
		return 0
	case "help", "--help", "-h":
		c.printHelp()
		return 0
	default:
		// Treat subCmd as tool execution e.g. splsh node --version
		return c.runTool(subCmd, cmdArgs)
	}
}

func (c *CLI) printHelp() {
	fmt.Println(`splsh - Project-local development environment manager

Usage:
  splsh <command> [arguments]
  splsh <tool> [arguments]

Commands:
  init        Initialize a new splsh.yaml manifest in the current directory
  install     Provision project-local tools declared in splsh.yaml
  list        List tools declared in splsh.yaml and their installation status
  env         Display environment variables provided by splsh
  remove      Remove all splsh configuration and .splsh environment from project
  version     Display splsh version
  help        Show this help message

Examples:
  splsh init
  splsh install
  splsh list
  splsh env
  splsh remove
  splsh node --version
  splsh npm run dev
  splsh java App.java
  splsh dotnet run`)
}
