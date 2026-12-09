package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
)

type Component struct {
	Name string `json:"name"`
	Version string `json:"version"`
	Status string `json:"status"`
	Update string `json:"update"`
	UpdateVersion string `json:"update_version,omitempty"`
}

type Report struct {
	Core string `json:"core_version"`
	Coverage []string `json:"coverage"`
	Plugins []Component `json:"plugins"`
	Themes []Component `json:"themes"`
}

func components(r io.Reader) ([]Component, error) {
	var list []Component
	d := json.NewDecoder(r)
	if err := d.Decode(&list); err != nil {
		return nil, err
	}
	if list == nil {
		return nil, errors.New("expected a JSON array")
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return nil, errors.New("unexpected trailing data")
	}
	seen := map[string]bool{}
	for i := range list {
		c := &list[i]
		c.Name = strings.TrimSpace(c.Name)
		if c.Name == "" || seen[c.Name] {
			return nil, fmt.Errorf("missing or duplicate component name: %q", c.Name)
		}
		seen[c.Name] = true
		if c.Version == "" { c.Version = "unknown" }
		if c.Status == "" { c.Status = "unknown" }
		if c.Update == "" { c.Update = "unknown" }
	}
	sort.Slice(list, func(i,j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

func readComponents(path string) ([]Component, error) {
	if path == "" { return []Component{}, nil }
	f, err := os.Open(path)
	if err != nil { return nil, err }
	defer f.Close()
	return components(f)
}

func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || (r >= 127 && r <= 159) { return ' ' }
		return r
	}, s)
}

func writeReport(w io.Writer, report Report, format string) error {
	switch format {
	case "json":
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(report)
	case "table":
		t := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintf(t, "WpMapper | Core: %s\n\n", safe(report.Core))
		fmt.Fprintf(t, "Coverage: %v\n", report.Coverage)
		fmt.Fprintln(t, "TYPE\tNAME\tVERSION\tSTATUS\tUPDATE\tNEW VERSION")
		for _, group := range []struct{ name string; items []Component }{{"plugin", report.Plugins},{"theme", report.Themes}} {
			for _, c := range group.items {
				fmt.Fprintf(t, "%s\t%s\t%s\t%s\t%s\t%s\n", group.name, safe(c.Name),safe(c.Version),safe(c.Status),safe(c.Update),safe(c.UpdateVersion))
			}
		}
		fmt.Fprintln(t, "\nUpdate availability is not proof of a vulnerability.")
		return t.Flush()
	default:
		return fmt.Errorf("unsupported format %q", format)
	}
}

func run(args []string, out, errOut io.Writer) error {
	if len(args)>0 && args[0]=="diff" { return runDiff(args[1:],out,errOut) }
	fs := flag.NewFlagSet("wpmapper", flag.ContinueOnError)
	fs.SetOutput(errOut)
	plugins := fs.String("plugins", "", "WP-CLI plugin JSON export")
	themes := fs.String("themes", "", "WP-CLI theme JSON export")
	core := fs.String("core", "", "WP-CLI core version text export")
	format := fs.String("format", "table", "table or json")
	if err := fs.Parse(args); err != nil { return err }
	if fs.NArg() != 0 { return errors.New("unexpected positional arguments") }
	if *plugins == "" && *themes == "" && *core == "" { return errors.New("provide at least one local inventory export") }
	if *format != "table" && *format != "json" { return errors.New("format must be table or json") }
	p, err := readComponents(*plugins)
	if err != nil { return fmt.Errorf("plugins: %w", err) }
	t, err := readComponents(*themes)
	if err != nil { return fmt.Errorf("themes: %w", err) }
	report := Report{Core:"unknown", Plugins:p, Themes:t, Coverage: []string{}}
	if *plugins != "" { report.Coverage = append(report.Coverage,"plugins") }
	if *themes != "" { report.Coverage = append(report.Coverage,"themes") }
	if *core != "" {
		b, err := os.ReadFile(*core)
		if err != nil { return fmt.Errorf("core: %w", err) }
		if v := strings.TrimSpace(string(b)); v != "" { report.Core = v; report.Coverage = append(report.Coverage,"core") }
	}
	return writeReport(out, report, *format)
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "wpmapper:", err)
		os.Exit(1)
	}
}
