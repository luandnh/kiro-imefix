// kiro-imefix runs a TUI program behind a pty and paces keyboard input.
//
// Vietnamese typing tools such as OpenKey rewrite a word by sending a U+202F
// placeholder, several backspaces and the replacement text. Some TUIs (kiro-cli
// v3) do not insert U+202F but still apply every backspace, which eats a real
// character ("chào" becomes "cào"). kiro-imefix drops the placeholder and its
// backspace, and splits key bursts into single keys.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/creack/pty"
	"github.com/luandnh/kiro-imefix/internal/input"
	"golang.org/x/term"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `kiro-imefix: run kiro-cli (or another TUI program) behind a pty and pace
keyboard input so Vietnamese IMEs such as OpenKey do not corrupt text.

Usage:
    kiro-imefix [args...]                same as: kiro-cli [args...]
    kiro-imefix --kiro-imefix-help       show this help
    kiro-imefix --kiro-imefix-version    show the kiro-imefix version

Every other argument is passed to the wrapped program unchanged, so
"kiro-imefix --help" prints kiro-cli's help. Configure kiro-imefix with
environment variables:

    KIRO_IMEFIX_COMMAND     program to run                          (default kiro-cli)
    KIRO_IMEFIX_MODE        split | coalesce | off                  (default split)
                              split:    one key per write, with a delay
                              coalesce: cancel "char + backspace" pairs in a burst
                              off:      pass input through unchanged
    KIRO_IMEFIX_DELAY_MS    min delay between writes in split mode  (default 2)
    KIRO_IMEFIX_KEEP_DUMMY  1/true: keep OpenKey's U+202F placeholder
    KIRO_IMEFIX_DEBUG       file that receives raw input events
                            (the log contains what you type)
`

func main() { os.Exit(run(os.Args[1:])) }

// resolve finds the program to run. It skips executables that are the same
// file as kiro-imefix itself, so a symlink or alias named kiro-cli cannot recurse.
func resolve(name string) (string, error) {
	self, _ := os.Executable()
	selfInfo, _ := os.Stat(self)
	if strings.ContainsRune(name, os.PathSeparator) {
		return exec.LookPath(name)
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			dir = "."
		}
		p := filepath.Join(dir, name)
		fi, err := os.Stat(p)
		if err != nil || fi.IsDir() || fi.Mode()&0o111 == 0 {
			continue
		}
		if selfInfo != nil && os.SameFile(fi, selfInfo) {
			continue
		}
		return p, nil
	}
	return "", fmt.Errorf("%q not found in PATH", name)
}

func run(args []string) int {
	if len(args) == 1 {
		switch args[0] {
		case "--kiro-imefix-help":
			fmt.Print(usage)
			return 0
		case "--kiro-imefix-version":
			fmt.Println("kiro-imefix", version)
			return 0
		}
	}
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "kiro-imefix: %v\n", err)
		return 2
	}
	mode, delay, debugPath, dropDummy := cfg.mode, cfg.delay, cfg.debugPath, cfg.dropDummy

	path, err := resolve(cfg.command)
	if err != nil {
		fmt.Fprintf(os.Stderr, "kiro-imefix: %v\n", err)
		return 127
	}
	argv := append([]string{cfg.command}, args...)

	// Without a terminal there is nothing to pace: hand over to the program.
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		fmt.Fprintf(os.Stderr, "kiro-imefix: %v\n", syscall.Exec(path, argv, os.Environ()))
		return 127
	}

	var dbg *os.File
	if debugPath != "" {
		f, err := os.OpenFile(debugPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err == nil {
			dbg = f
			defer func() { _ = dbg.Close() }()
		}
	}

	cmd := exec.Command(path, args...)
	ptmx, err := pty.Start(cmd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "kiro-imefix: cannot run %s: %v\n", cfg.command, err)
		return 127
	}
	defer func() { _ = ptmx.Close() }()

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	go func() {
		for range winch {
			_ = pty.InheritSize(os.Stdin, ptmx)
		}
	}()
	winch <- syscall.SIGWINCH

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		s := <-sig
		_ = cmd.Process.Signal(s)
	}()

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "kiro-imefix: %v\n", err)
		_ = cmd.Process.Kill()
		return 1
	}
	restore := func() { _ = term.Restore(int(os.Stdin.Fd()), oldState) }
	defer restore()

	// program output -> terminal
	outDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(os.Stdout, ptmx)
		close(outDone)
	}()

	// terminal input -> pacer -> program
	keys := make(chan []byte, 1024)
	go func() {
		var tok input.Tokenizer
		var dummy input.DummyFilter
		buf := make([]byte, 65536)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				data := append([]byte(nil), buf[:n]...)
				if dbg != nil {
					_, _ = fmt.Fprintf(dbg, "%.4f in  %q\n", float64(time.Now().UnixNano())/1e9, data)
				}
				if mode == "off" {
					keys <- data
					continue
				}
				toks := tok.Feed(data)
				if dropDummy {
					toks = dummy.Apply(toks)
				}
				if mode == "coalesce" {
					toks = input.Coalesce(toks)
				}
				for _, t := range toks {
					keys <- t
				}
			}
			if err != nil {
				return
			}
		}
	}()

	go func() {
		var last time.Time
		for k := range keys {
			if mode == "split" {
				if wait := delay - time.Since(last); wait > 0 {
					time.Sleep(wait)
				}
			}
			if _, err := ptmx.Write(k); err != nil {
				return
			}
			last = time.Now()
		}
	}()

	waitErr := cmd.Wait()
	select {
	case <-outDone:
	case <-time.After(200 * time.Millisecond):
	}
	restore()
	if waitErr != nil {
		if ee, ok := waitErr.(*exec.ExitError); ok {
			if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				return 128 + int(ws.Signal())
			}
			return ee.ExitCode()
		}
		return 1
	}
	return 0
}
