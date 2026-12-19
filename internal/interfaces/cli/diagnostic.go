package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yy003x/sn-cli/internal/infrastructure/envref"

	"github.com/yy003x/sn-cli/internal/infrastructure/command"
	"github.com/yy003x/sn-cli/internal/infrastructure/launcher"
	"github.com/yy003x/sn-cli/internal/infrastructure/profile"
)

type readiness struct {
	ID               string            `json:"id"`
	Source           string            `json:"source"`
	OK               bool              `json:"ok"`
	Executable       string            `json:"executable,omitempty"`
	CWD              string            `json:"cwd,omitempty"`
	SupportsExec     bool              `json:"supportsExec"`
	Environment      map[string]string `json:"environment,omitempty"`
	MissingVariables []string          `json:"missingVariables,omitempty"`
	Error            string            `json:"error,omitempty"`
}

var reference = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func inspect(dir, id string) (readiness, launcher.Profile) {
	r := readiness{ID: id, Source: filepath.Join(dir, id+".json")}
	entry, err := profile.ReadEntry(dir, id)
	if err != nil {
		r.Error = err.Error()
		return r, launcher.Profile{}
	}
	if entry.Launcher == nil {
		if entry.Command != nil {
			r.CWD, err = os.Getwd()
			if err == nil {
				r.Executable, err = command.ResolveExecutable(*entry.Command, r.CWD, os.Environ())
			}
			r.SupportsExec = true
		} else {
			for _, v := range entry.Model.Headers {
				for _, key := range envref.References(v) {
					if os.Getenv(key) == "" {
						r.MissingVariables = append(r.MissingVariables, key)
					}
				}
			}
			sort.Strings(r.MissingVariables)
			if len(r.MissingVariables) > 0 {
				err = fmt.Errorf("missing environment: %s", strings.Join(r.MissingVariables, ", "))
			}
		}
		r.OK = err == nil
		if err != nil {
			r.Error = err.Error()
		}
		return r, launcher.Profile{}
	}
	p := *entry.Launcher
	if err == nil {
		r.SupportsExec = p.ExecArgs != nil
		r.Environment = map[string]string{}
		missing := map[string]bool{}
		for key, value := range p.Env {
			refs := reference.FindAllString(value, -1)
			if len(refs) > 0 {
				r.Environment[key] = strings.Join(refs, ", ")
			} else {
				r.Environment[key] = "[literal hidden]"
			}
			for _, ref := range refs {
				name := ref[2 : len(ref)-1]
				if _, ok := os.LookupEnv(name); !ok {
					missing[name] = true
				}
			}
		}
		for name := range missing {
			r.MissingVariables = append(r.MissingVariables, name)
		}
		sort.Strings(r.MissingVariables)
		r.Executable, r.CWD, _, err = launcher.Prepare(p)
	}
	r.OK = err == nil
	if err != nil {
		r.Error = err.Error()
	}
	return r, p
}

func doctor(dir, id string, jsonOutput bool, stdout io.Writer) error {
	ids := []string{id}
	if id == "" {
		var err error
		ids, err = launcher.IDs(dir)
		if err != nil {
			return err
		}
	}
	if len(ids) == 0 {
		return fmt.Errorf("no profiles in %s", dir)
	}
	results := []readiness{}
	failures := 0
	for _, id := range ids {
		r, _ := inspect(dir, id)
		results = append(results, r)
		if !r.OK {
			failures++
		}
	}
	if jsonOutput {
		if err := json.NewEncoder(stdout).Encode(struct {
			SchemaVersion int         `json:"schemaVersion"`
			OK            bool        `json:"ok"`
			Profiles      []readiness `json:"profiles"`
		}{1, failures == 0, results}); err != nil {
			return err
		}
	} else {
		for _, r := range results {
			if !r.OK {
				fmt.Fprintf(stdout, "%s: error: %s\n", r.ID, r.Error)
				continue
			}
			fmt.Fprintf(stdout, "%s: ok\n  source: %s\n  executable: %s\n  cwd: %s\n  exec supported: %t\n", r.ID, r.Source, r.Executable, r.CWD, r.SupportsExec)
		}
	}
	if failures > 0 {
		return fmt.Errorf("%d profiles failed readiness checks", failures)
	}
	return nil
}

func dryRun(dir string, call invocation, stdout io.Writer) error {
	r, p := inspect(dir, call.id)
	if !r.OK {
		return fmt.Errorf("%s", r.Error)
	}
	var argv []string
	var err error
	if p.Command != "" {
		argv, err = p.Argv(call.noninteractive, call.arguments)
	} else {
		entry, readErr := profile.ReadEntry(dir, call.id)
		if readErr != nil {
			return readErr
		}
		if entry.Command == nil {
			return fmt.Errorf("profile %s requires sn-cli call", call.id)
		}
		inv, buildErr := previewCommand(*entry.Command, call.arguments, call.noninteractive)
		if buildErr != nil {
			return buildErr
		}
		argv = inv.Argv
		r.CWD = inv.CWD
		r.Executable = inv.Path
	}
	if err != nil {
		return err
	}
	if !call.showArgs {
		for i := range argv {
			argv[i] = "[argument hidden]"
		}
	}
	mode := "interactive"
	if call.noninteractive {
		mode = "exec"
	}
	return json.NewEncoder(stdout).Encode(struct {
		SchemaVersion    int       `json:"schemaVersion"`
		Profile          readiness `json:"profile"`
		Mode             string    `json:"mode"`
		Args             []string  `json:"args"`
		ArgumentsVisible bool      `json:"argumentsVisible"`
	}{1, r, mode, argv, call.showArgs})
}
