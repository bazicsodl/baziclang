package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"baziclang/internal/bindgen"
)

func bindgenCmd(binName string, args []string) int {
	fs := flag.NewFlagSet("bindgen", flag.ContinueOnError)
	outPath := fs.String("o", "", "output .bz file path (defaults to stdout)")
	pubFlag := fs.Bool("pub", false, "emit pub extern \"C\" fn declarations")
	prefix := fs.String("prefix", "", "only emit C functions matching this prefix")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() != 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s bindgen [-o bindings.bz] [--pub] [--prefix <sym_>] <header.h>\n", binName)
		return 1
	}
	headerPath := fs.Arg(0)
	raw, err := os.ReadFile(headerPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bindgen error: read %s: %v\n", headerPath, err)
		return 1
	}
	res, err := bindgen.Generate(string(raw), bindgen.Options{
		HeaderName: filepath.Base(headerPath),
		Public:     *pubFlag,
		Prefix:     strings.TrimSpace(*prefix),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "bindgen error: %v\n", err)
		return 1
	}
	if strings.TrimSpace(*outPath) == "" {
		fmt.Print(res.Code)
		return 0
	}
	if err := os.MkdirAll(filepath.Dir(*outPath), 0755); err != nil {
		fmt.Fprintf(os.Stderr, "bindgen error: mkdir: %v\n", err)
		return 1
	}
	if err := os.WriteFile(*outPath, []byte(res.Code), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "bindgen error: write %s: %v\n", *outPath, err)
		return 1
	}
	fmt.Printf("Generated %d extern \"C\" bindings in %s", len(res.Functions), *outPath)
	if len(res.Skipped) > 0 {
		fmt.Printf(" (%d skipped)", len(res.Skipped))
	}
	fmt.Println()
	return 0
}
