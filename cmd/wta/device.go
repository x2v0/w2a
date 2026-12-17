package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func cmdLogs(args []string) {
	fs := flag.NewFlagSet("logs", flag.ExitOnError)
	pkg := fs.String("pkg", "", "filter by package name (or PID)")
	errorsOnly := fs.Bool("errors", false, "show only FATAL/ANR/Errors")
	limit := fs.Int("n", 200, "number of lines to show")
	clear := fs.Bool("c", false, "clear logcat buffer before reading")
	fs.Parse(args)

	if *clear {
		exec.Command("logcat", "-c").Run()
	}

	cmdArgs := []string{"-d"}
	if *errorsOnly {
		cmdArgs = append(cmdArgs, "*:E")
	}

	cmd := exec.Command("logcat", cmdArgs...)
	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "logcat error: %v\n", err)
		os.Exit(1)
	}

	lines := strings.Split(string(out), "\n")
	var filtered []string

	targetPid := ""
	if *pkg != "" {
		pidOut, err := exec.Command("pidof", *pkg).Output()
		if err == nil {
			targetPid = strings.TrimSpace(string(pidOut))
		}
	}

	for _, line := range lines {
		if line == "" { continue }
		if *pkg != "" {
			if !strings.Contains(line, *pkg) && (targetPid == "" || !strings.Contains(line, targetPid)) {
				continue
			}
		}
		if *errorsOnly {
			upper := strings.ToUpper(line)
			if !strings.Contains(upper, "FATAL") && !strings.Contains(upper, "ANR") && !strings.Contains(upper, "ERROR") {
				continue
			}
		}
		filtered = append(filtered, line)
	}

	start := 0
	if len(filtered) > *limit {
		start = len(filtered) - *limit
	}
	for _, line := range filtered[start:] {
		fmt.Println(line)
	}
}
