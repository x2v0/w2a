package apk

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// StripMode selects which unsupported/debug data to remove from .so files.
type StripMode string

const (
	StripDebug   StripMode = "debug"   // .debug_*, .symtab (objcopy --strip-debug)
	StripAndroid StripMode = "android" // DT_RPATH/DT_RUNPATH/DT_VERNEED/.gnu.version* (termux-elf-cleaner)
	StripAll     StripMode = "all"     // both
)

// StripELF strips a single .so in memory. mode: debug|android|all.
// Pure Go is not used: objcopy (binutils) and termux-elf-cleaner are
// Termux packages; on other platforms --strip=debug/--strip=all returns
// an error with a hint (f < 1: wrapper is simpler than the core).
func StripELF(data []byte, mode StripMode) ([]byte, error) {
	if mode == "" {
		mode = StripDebug
	}
	if len(data) < 4 || string(data[:4]) != "\x7fELF" {
		return nil, fmt.Errorf("strip: not an ELF file")
	}
	dir, err := os.MkdirTemp("", "wta-strip-*")
	if err != nil {
		return nil, fmt.Errorf("strip: temp: %w", err)
	}
	defer os.RemoveAll(dir)

	in := filepath.Join(dir, "in.so")
	if err := os.WriteFile(in, data, 0o644); err != nil {
		return nil, fmt.Errorf("strip: write: %w", err)
	}
	cur := in

	if mode == StripDebug || mode == StripAll {
		hasObjcopy := true
		if _, err := exec.LookPath("objcopy"); err != nil {
			hasObjcopy = false
		}
		if !hasObjcopy {
			if _, err := exec.LookPath("strip"); err != nil {
				return nil, fmt.Errorf("strip: objcopy/strip not found (hint: pkg install binutils)")
			}
		}
		out := filepath.Join(dir, "debug.so")
		if err := runTool("objcopy", "--strip-debug", cur, out); err != nil {
			// fallback to GNU strip (in-place)
			if err2 := runTool("strip", "--strip-debug", cur); err2 != nil {
				return nil, fmt.Errorf("strip: debug: %w (hint: pkg install binutils)", err)
			}
			out = cur
		}
		cur = out
	}

	if mode == StripAndroid || mode == StripAll {
		if err := runTool("termux-elf-cleaner", "--api-level", "28", cur); err != nil {
			return nil, fmt.Errorf("strip: android: %w (hint: pkg install termux-elf-cleaner)", err)
		}
	}

	out, err := os.ReadFile(cur)
	if err != nil {
		return nil, fmt.Errorf("strip: read result: %w", err)
	}
	return out, nil
}
