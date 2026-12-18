package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}
func hasFlag(args []string, f string) bool {
	for _, a := range args {
		if a == f {
			return true
		}
	}
	return false
}
func titles() map[string]string {
	return map[string]string{
		"en": "ARA 1844 — Night Train Planner (demo, 2026-12-18)",
		"pt": "ARA 1844 — Planejador de Trem Noturno (demo, 2026-12-18)",
		"es": "ARA 1844 — Planificador de Tren Nocturno (demo, 2026-12-18)",
	}
}
func emit(r Report, args []string) {
	if hasFlag(args, "--json") {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
		return
	}
	printReport(r, titles()[langArg(args)])
}
func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1844", version)
	case "help", "--help", "-h":
		fmt.Println("commands: demo [--json] [--lang en|pt|es] | plan <file.json> [--json] | grafico [out.svg] | serve | --version")
	case "demo":
		r, err := DemoReport()
		if err != nil {
			fail(err)
		}
		emit(r, args)
	case "plan", "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1844 plan exemplo/routes.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		r, err := ParseInput(raw)
		if err != nil {
			fail(err)
		}
		emit(r, args)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		r, err := DemoReport()
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(r)), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
