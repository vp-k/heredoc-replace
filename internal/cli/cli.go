package cli

import (
	"encoding/hex"
	"strings"
	"time"

	"myedit/internal/codes"
)

type Invocation struct {
	Command        string
	Path           string
	Input          string
	Root           string
	Overwrite      bool
	JSON           bool
	Agent          bool
	ExpectedSHA256 string
	InputTimeout   time.Duration
}

type Problem struct {
	Code   codes.Code
	Arg    *string
	Detail string
}

type option struct {
	name  string
	raw   string
	value string
}

func Parse(args []string) (Invocation, *Problem) {
	agent := wantsOption(args, "--agent")
	inv := Invocation{JSON: agent || wantsOption(args, "--json"), Agent: agent}
	var options []option
	var positions []string
	seen := make(map[string]bool, 7)

	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--" {
			positions = append(positions, args[index+1:]...)
			break
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			positions = append(positions, arg)
			continue
		}
		name, value, assigned := strings.Cut(arg, "=")
		var requiresValue bool
		switch name {
		case "--input", "--root", "--expect-sha256", "--input-timeout":
			requiresValue = true
		case "--json", "--agent", "--overwrite":
		default:
			return inv, &Problem{Code: codes.UnknownOption, Arg: &arg}
		}
		if seen[name] {
			return inv, &Problem{Code: codes.OptionRepeated, Arg: &arg}
		}
		seen[name] = true
		if requiresValue {
			if !assigned {
				if index+1 == len(args) || strings.HasPrefix(args[index+1], "--") {
					return inv, &Problem{Code: codes.MissingValue, Arg: &arg}
				}
				index++
				value = args[index]
			}
			if value == "" {
				return inv, &Problem{Code: codes.MissingValue, Arg: &arg}
			}
		} else if assigned {
			return inv, &Problem{Code: codes.UnexpectedValue, Arg: &arg}
		}
		options = append(options, option{name, arg, value})
	}

	if len(positions) == 0 {
		return inv, &Problem{Code: codes.BadCommand}
	}
	command := positions[0]
	switch command {
	case "write", "patch", "replace", "undo":
		inv.Command = command
	default:
		return inv, &Problem{Code: codes.BadCommand, Arg: &command}
	}
	for _, opt := range options {
		switch opt.name {
		case "--input":
			if command == "undo" {
				return inv, &Problem{Code: codes.OptionNotAllowed, Arg: &opt.raw}
			}
			inv.Input = opt.value
		case "--overwrite":
			if command != "write" {
				return inv, &Problem{Code: codes.OptionNotAllowed, Arg: &opt.raw}
			}
			inv.Overwrite = true
		case "--root":
			inv.Root = opt.value
		case "--expect-sha256":
			if command == "undo" {
				return inv, &Problem{Code: codes.OptionNotAllowed, Arg: &opt.raw}
			}
			if len(opt.value) != 64 {
				return inv, &Problem{Code: codes.InvalidValue, Arg: &opt.raw, Detail: "--expect-sha256 requires exactly 64 hexadecimal digits"}
			}
			if _, err := hex.DecodeString(opt.value); err != nil {
				return inv, &Problem{Code: codes.InvalidValue, Arg: &opt.raw, Detail: "--expect-sha256 requires exactly 64 hexadecimal digits"}
			}
			inv.ExpectedSHA256 = strings.ToLower(opt.value)
		case "--input-timeout":
			if command == "undo" {
				return inv, &Problem{Code: codes.OptionNotAllowed, Arg: &opt.raw}
			}
			duration, err := time.ParseDuration(opt.value)
			if err != nil || duration <= 0 {
				return inv, &Problem{Code: codes.InvalidValue, Arg: &opt.raw, Detail: "--input-timeout requires a positive duration, such as 500ms or 30s"}
			}
			inv.InputTimeout = duration
		}
	}
	for _, opt := range options {
		if opt.name == "--expect-sha256" && command == "write" && !inv.Overwrite {
			return inv, &Problem{Code: codes.OptionNotAllowed, Arg: &opt.raw, Detail: "--expect-sha256 requires patch or write --overwrite"}
		}
		if opt.name == "--input-timeout" && inv.Input != "" {
			return inv, &Problem{Code: codes.OptionNotAllowed, Arg: &opt.raw, Detail: "--input-timeout applies only to stdin; omit it when using --input"}
		}
	}
	switch {
	case len(positions) < 2:
		return inv, &Problem{Code: codes.BadArguments}
	case positions[1] == "":
		return inv, &Problem{Code: codes.BadArguments, Arg: &positions[1]}
	case len(positions) > 2:
		return inv, &Problem{Code: codes.BadArguments, Arg: &positions[2]}
	}
	inv.Path = positions[1]
	return inv, nil
}

func wantsOption(args []string, name string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == name {
			return true
		}
	}
	return false
}
