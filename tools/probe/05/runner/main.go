// probe runner for doc 05: runs one check tool the way myedit would and prints one TSV row.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, " ") }
func (m *multi) Set(s string) error { *m = append(*m, s); return nil }

var scrub = []string{"NODE_OPTIONS", "BASH_ENV", "ENV", "FORCE_COLOR", "LC_ALL", "LANG", "LANGUAGE"}

func snapshot(dirs ...string) map[string]string {
	m := map[string]string{}
	for _, d := range dirs {
		if d == "" {
			continue
		}
		filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || p == d {
				return nil
			}
			info, err := e.Info()
			if err != nil {
				return nil
			}
			if e.IsDir() {
				m[p] = "dir" // NTFS parent index caches dir mtime lazily; track existence only
				return nil
			}
			m[p] = fmt.Sprintf("%d|%d", info.Size(), info.ModTime().UnixNano())
			return nil
		})
	}
	return m
}

func diff(a, b map[string]string) string {
	var out []string
	for k, v := range b {
		if av, ok := a[k]; !ok {
			out = append(out, "+"+k)
		} else if av != v {
			out = append(out, "~"+k)
		}
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			out = append(out, "-"+k)
		}
	}
	sort.Strings(out)
	if len(out) == 0 {
		return "nodiff"
	}
	return strings.Join(out, ";")
}

func firstLine(b []byte) string {
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.TrimSpace(l) != "" {
			return l
		}
	}
	return ""
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "alive" {
		aliveCmd(os.Args[2:])
		return
	}
	label := flag.String("label", "", "")
	tool := flag.String("tool", "", "name resolved via PATH, or absolute path")
	in := flag.String("in", "", "input sample file; empty means no input")
	mode := flag.String("mode", "stdin", "stdin | file:<basename>")
	tmo := flag.Duration("timeout", 10*time.Second, "")
	wt := flag.String("wt", "", "fake work tree to snapshot")
	tmpRoot := flag.String("tmp", "", "child TEMP root; private dir is created under it")
	outDir := flag.String("out", "", "dump dir for full stdout and stderr")
	killMode := flag.String("kill", "job", "job | direct | taskkill")
	privTemp := flag.Bool("privtemp", false, "point TEMP, TMP and TMPDIR at the private dir")
	envAllow := flag.String("envallow", "", "comma list of env keys; when set, only these pass")
	rawCmdline := flag.String("cmdline", "", "raw Windows command line; overrides args")
	var setenv multi
	flag.Var(&setenv, "setenv", "K=V added to child env, repeatable")
	var args, copies multi
	flag.Var(&args, "a", "tool arg, repeatable")
	flag.Var(&copies, "copy", "file copied into the private dir, repeatable")
	flag.Parse()

	resolved := *tool
	if !filepath.IsAbs(resolved) {
		p, err := exec.LookPath(*tool)
		if err != nil {
			fmt.Printf("%s\tNOTFOUND\t%v\n", *label, err)
			return
		}
		resolved = p
	}
	var input []byte
	if *in != "" {
		b, err := os.ReadFile(*in)
		if err != nil {
			fmt.Printf("%s\tBADINPUT\t%v\n", *label, err)
			return
		}
		input = b
	}
	priv, err := os.MkdirTemp(*tmpRoot, "myedit-check-")
	if err != nil {
		fmt.Printf("%s\tMKTEMP\t%v\n", *label, err)
		return
	}
	for _, c := range copies {
		b, _ := os.ReadFile(c)
		os.WriteFile(filepath.Join(priv, filepath.Base(c)), b, 0o600)
	}
	if strings.HasPrefix(*mode, "file:") {
		os.WriteFile(filepath.Join(priv, strings.TrimPrefix(*mode, "file:")), input, 0o600)
	}
	before := snapshot(*wt, *tmpRoot)

	cmd := exec.Command(resolved, args...)
	cmd.Dir = priv
	env := []string{}
	for _, kv := range os.Environ() {
		k := strings.ToUpper(strings.SplitN(kv, "=", 2)[0])
		drop := false
		for _, s := range scrub {
			if k == s {
				drop = true
			}
		}
		if k == "TEMP" || k == "TMP" || k == "TMPDIR" {
			drop = true
		}
		if *envAllow != "" {
			keep := false
			for _, a := range strings.Split(*envAllow, ",") {
				if strings.EqualFold(a, k) {
					keep = true
				}
			}
			if !keep {
				drop = true
			}
		}
		if !drop {
			env = append(env, kv)
		}
	}
	tdir := *tmpRoot
	if *privTemp {
		tdir = priv
	}
	env = append(env, "LC_ALL=C", "TEMP="+tdir, "TMP="+tdir, "TMPDIR="+tdir)
	env = append(env, setenv...)
	cmd.Env = env
	if *rawCmdline != "" {
		setCmdline(cmd, *rawCmdline)
	}
	if *mode == "stdin" {
		cmd.Stdin = bytes.NewReader(input)
	}
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	cmd.WaitDelay = 2 * time.Second

	start := time.Now()
	var job syscall.Handle
	if *killMode == "job" {
		job, err = startInJob(cmd)
	} else {
		err = cmd.Start()
	}
	if err != nil {
		fmt.Printf("%s\tSTARTFAIL\t%s\t%v\n", *label, resolved, err)
		os.RemoveAll(priv)
		return
	}
	timedOut := false
	killErr := ""
	t := time.AfterFunc(*tmo, func() {
		timedOut = true
		switch *killMode {
		case "job":
			if e := terminateJob(job); e != nil {
				killErr = e.Error()
			}
		case "direct":
			if e := cmd.Process.Kill(); e != nil {
				killErr = e.Error()
			}
		case "taskkill":
			o, e := exec.Command("taskkill", "/PID", fmt.Sprint(cmd.Process.Pid), "/T", "/F").CombinedOutput()
			if e != nil {
				killErr = e.Error() + " " + strings.TrimSpace(string(o))
			}
		}
	})
	werr := cmd.Wait()
	elapsed := time.Since(start)
	t.Stop()
	if job != 0 {
		closeJob(job)
	}
	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	time.Sleep(200 * time.Millisecond)
	after := snapshot(*wt, *tmpRoot)
	rmErr := ""
	if e := os.RemoveAll(priv); e != nil {
		rmErr = e.Error()
	}
	if *outDir != "" {
		os.WriteFile(filepath.Join(*outDir, strings.ReplaceAll(*label, ":", "_")+".out"), so.Bytes(), 0o644)
		os.WriteFile(filepath.Join(*outDir, strings.ReplaceAll(*label, ":", "_")+".err"), se.Bytes(), 0o644)
	}
	werrS := ""
	if werr != nil {
		werrS = werr.Error()
	}
	fmt.Printf("%s\t%s\texit=%d\tout=%dB\terr=%dB\tms=%d\ttimedout=%v\tkillerr=%q\twaiterr=%q\tdiff=%s\trm=%q\terr1=%q\tout1=%q\n",
		*label, resolved, code, so.Len(), se.Len(), elapsed.Milliseconds(), timedOut, killErr, werrS,
		diff(before, after), rmErr, firstLine(se.Bytes()), firstLine(so.Bytes()))
}
