package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"myedit/internal/cli"
	"myedit/internal/op"
	"myedit/internal/result"
)

func main() {
	stopSigpipe()
	args := os.Args[1:]
	if cli.HelpRequested(args) {
		fmt.Fprint(os.Stdout, cli.Help)
		return
	}
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(os.Stdout, cli.Name, version())
		return
	}

	r, json, agent := evaluate(args)
	if agent {
		fmt.Fprint(os.Stdout, r.FormatAgent())
	} else {
		fmt.Fprint(os.Stdout, r.Format(json))
	}
	os.Exit(r.Exit())
}

func evaluate(args []string) (r result.Result, json, agent bool) {
	defer func() {
		if value := recover(); value != nil {
			r.Code = "internal-error"
			r.Detail = fmt.Sprint(value)
		}
	}()
	inv, problem := cli.Parse(args)
	json, agent = inv.JSON, inv.Agent
	r.Command, r.Path = inv.Command, inv.Path
	if problem != nil {
		r.Code, r.Arg = problem.Code, problem.Arg
		r.Detail = problem.Detail
		return r, json, agent
	}
	options := op.Options{ExpectedSHA256: inv.ExpectedSHA256, InputTimeout: inv.InputTimeout}
	operation := inv.Command
	if operation == "patch" {
		operation = "replace"
	}
	r = op.Run(operation, inv.Path, inv.Root, inv.Input, inv.Overwrite, os.Stdin, options)
	r.Command = inv.Command
	return r, json, agent
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
