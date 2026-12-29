package cli

import (
	"regexp"
	"strings"

	"github.com/mrkhme/myresume/internal/server"
)

const generalTip = "Run myresume --help for more options."

// Only quote characters that remain literal in sh, PowerShell and cmd.
var tipArgument = regexp.MustCompile("^[a-zA-Z0-9_./:\\\\ -]+$")

func safeArgument(value string) string {
	if !tipArgument.MatchString(value) || strings.HasSuffix(value, "\\") || server.Redact(value) != value {
		return ""
	}
	if strings.ContainsAny(value, " \\") {
		return "\"" + value + "\""
	}
	return value
}

func (f *feedback) commandTip(prefix, command string, values ...string) string {
	if f.configFile != "" {
		command += " -c %s"
		values = append(values, f.configFile)
	}
	for _, value := range values {
		arg := safeArgument(value)
		if arg == "" {
			return generalTip
		}
		command = strings.Replace(command, "%s", arg, 1)
	}
	return prefix + "myresume " + command
}

func (f *feedback) sourceTip(prefix, command string, args []string) string {
	tip := f.commandTip(prefix, command)
	if len(args) == 0 || tip == generalTip {
		return tip
	}
	source := safeArgument(args[0])
	if source == "" {
		return generalTip
	}
	return tip + " -- " + source
}
