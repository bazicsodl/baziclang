package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"baziclang/internal/cli"
	"baziclang/internal/pkgm"
)

const axiomVersion = "v0.3.0"

func main() {
	os.Exit(runAxiom(os.Args))
}

func runAxiom(args []string) int {
	if len(args) < 2 {
		usage()
		return 1
	}
	cmd := args[1]
	rest := args[2:]

	switch cmd {
	case "init":
		return cmdInit(rest)
	case "add":
		return cmdAdd(rest)
	case "remove", "rm":
		return cmdRemove(rest)
	case "install", "sync":
		return cmdInstall(rest)
	case "update":
		return cmdUpdate(rest)
	case "publish":
		return cmdPublish(rest)
	case "audit":
		return cmdAudit(rest)
	case "tree":
		return cmdTree(rest)
	case "verify":
		return cmdVerify(rest)
	case "clean":
		return cmdClean(rest)
	case "build", "run", "test", "fmt", "lint", "check", "doc":
		return delegateCompiler(cmd, rest)
	case "version", "-v", "--version":
		fmt.Printf("axiom-pm %s\n", axiomVersion)
		return 0
	case "help", "-h", "--help":
		usage()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "axiom-pm: unknown command '%s'\n", cmd)
		usage()
		return 1
	}
}

func usage() {
	fmt.Print(`axiom-pm — Official Package Manager for Bazic-Lang

Usage:
  axiom-pm init [name]                         Initialize a new Bazic-Lang project (axiom.toml)
  axiom-pm add <pkg> [ver] [--path|--git ...]  Add a dependency and install it
  axiom-pm remove <pkg>                        Remove a dependency
  axiom-pm install | sync                      Resolve, cache, verify, and lock dependencies
  axiom-pm update                              Re-solve dependencies to latest compatible versions
  axiom-pm publish [--registry URL] [--token]  Package and publish to an Axiom registry
  axiom-pm audit                               Verify integrity and check security advisories
  axiom-pm tree                                Display resolved dependency graph
  axiom-pm verify                              Verify installed packages against axiom.lock
  axiom-pm clean [--cache]                     Clean local .bazic/ build artifacts (or global cache)
  axiom-pm build|run|test|fmt|lint|check ...   Run compiler/tooling commands on the project
  axiom-pm version                             Print axiom-pm version
`)
}

func cwdRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if root, err := pkgm.FindProjectRoot(cwd); err == nil {
		return root, nil
	}
	return cwd, nil
}

func die(msg string) int {
	fmt.Fprintf(os.Stderr, "axiom-pm error: %s\n", msg)
	return 1
}

func cmdInit(args []string) int {
	cwd, err := os.Getwd()
	if err != nil {
		return die(err.Error())
	}
	name := ""
	targetDir := cwd
	if len(args) > 0 {
		name = strings.TrimSpace(args[0])
		if name != "." && name != "" {
			targetDir = filepath.Join(cwd, name)
		} else {
			name = filepath.Base(cwd)
		}
	}
	if err := pkgm.AxiomInit(targetDir, name); err != nil {
		return die(err.Error())
	}
	fmt.Printf("Initialized axiom-pm project in %s\n", targetDir)
	return 0
}

func cmdAdd(args []string) int {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	pathFlag := fs.String("path", "", "local directory path")
	gitFlag := fs.String("git", "", "git repository URL")
	tagFlag := fs.String("tag", "", "git tag")
	branchFlag := fs.String("branch", "", "git branch")
	revFlag := fs.String("rev", "", "git commit hash")
	noInstall := fs.Bool("no-install", false, "only update axiom.toml without installing")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if fs.NArg() < 1 {
		return die("usage: axiom-pm add <name> [version] [--path dir | --git url]")
	}
	name := fs.Arg(0)
	spec := pkgm.AxiomDepSpec{
		Path:   *pathFlag,
		Git:    *gitFlag,
		Tag:    *tagFlag,
		Branch: *branchFlag,
		Rev:    *revFlag,
	}
	if spec.Path == "" && spec.Git == "" {
		if fs.NArg() >= 2 {
			spec.Version = fs.Arg(1)
		} else {
			spec.Version = "*"
		}
	}
	root, err := cwdRoot()
	if err != nil {
		return die(err.Error())
	}
	if err := pkgm.AxiomAdd(root, name, spec); err != nil {
		return die(err.Error())
	}
	fmt.Printf("Added '%s' to %s\n", name, pkgm.AxiomManifestFile)
	if !*noInstall {
		if _, err := pkgm.AxiomInstall(root); err != nil {
			return die(err.Error())
		}
		fmt.Printf("Installed and locked dependencies in %s\n", pkgm.AxiomLockFile)
	}
	return 0
}

func cmdRemove(args []string) int {
	if len(args) < 1 {
		return die("usage: axiom-pm remove <name>")
	}
	root, err := cwdRoot()
	if err != nil {
		return die(err.Error())
	}
	if err := pkgm.AxiomRemove(root, args[0]); err != nil {
		return die(err.Error())
	}
	if _, err := pkgm.AxiomInstall(root); err != nil {
		return die(err.Error())
	}
	fmt.Printf("Removed '%s'\n", args[0])
	return 0
}

func cmdInstall(args []string) int {
	root, err := cwdRoot()
	if err != nil {
		return die(err.Error())
	}
	if pkgm.HasAxiomManifest(root) {
		lock, err := pkgm.AxiomInstall(root)
		if err != nil {
			return die(err.Error())
		}
		fmt.Printf("Installed %d package(s) and updated %s\n", len(lock.Packages), pkgm.AxiomLockFile)
		return 0
	}
	if err := pkgm.Sync(root); err != nil {
		return die(err.Error())
	}
	fmt.Println("Synced legacy bazic.mod.json dependencies")
	return 0
}

func cmdUpdate(args []string) int {
	return cmdInstall(args)
}

func cmdPublish(args []string) int {
	fs := flag.NewFlagSet("publish", flag.ContinueOnError)
	reg := fs.String("registry", "", "registry base URL")
	tok := fs.String("token", os.Getenv("AXIOM_TOKEN"), "registry auth token")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	root, err := cwdRoot()
	if err != nil {
		return die(err.Error())
	}
	sum, err := pkgm.AxiomPublish(root, *reg, *tok)
	if err != nil {
		return die(err.Error())
	}
	fmt.Printf("Published package (sha256:%s)\n", sum)
	return 0
}

func cmdAudit(args []string) int {
	root, err := cwdRoot()
	if err != nil {
		return die(err.Error())
	}
	rep, err := pkgm.AxiomAudit(root)
	if err != nil {
		return die(err.Error())
	}
	fmt.Printf("Audited %d package(s): %d integrity error(s), %d advisory(ies)\n",
		rep.PackagesChecked, len(rep.IntegrityErrors), len(rep.Advisories))
	for _, ie := range rep.IntegrityErrors {
		fmt.Fprintf(os.Stderr, "  [INTEGRITY] %s\n", ie)
	}
	for _, adv := range rep.Advisories {
		fmt.Fprintf(os.Stderr, "  [%s] %s: %s\n", strings.ToUpper(adv.Severity), adv.ID, adv.Title)
	}
	if len(rep.IntegrityErrors) > 0 || len(rep.Advisories) > 0 {
		return 1
	}
	return 0
}

func cmdTree(args []string) int {
	root, err := cwdRoot()
	if err != nil {
		return die(err.Error())
	}
	out, err := pkgm.AxiomTree(root)
	if err != nil {
		return die(err.Error())
	}
	fmt.Print(out)
	return 0
}

func cmdVerify(args []string) int {
	root, err := cwdRoot()
	if err != nil {
		return die(err.Error())
	}
	if err := pkgm.Verify(root); err != nil {
		return die(err.Error())
	}
	fmt.Println("All packages verified successfully.")
	return 0
}

func cmdClean(args []string) int {
	fs := flag.NewFlagSet("clean", flag.ContinueOnError)
	cacheFlag := fs.Bool("cache", false, "also clean global ~/.axiom/cache")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	root, err := cwdRoot()
	if err != nil {
		return die(err.Error())
	}
	_ = os.RemoveAll(filepath.Join(root, ".bazic"))
	fmt.Printf("Cleaned %s\n", filepath.Join(root, ".bazic"))
	if *cacheFlag {
		if dir, err := pkgm.AxiomCacheDir(); err == nil {
			_ = os.RemoveAll(dir)
			fmt.Printf("Cleaned global cache %s\n", dir)
		}
	}
	return 0
}

func delegateCompiler(subcmd string, rest []string) int {
	// If running build/run on an axiom.toml project without explicit input file, resolve [package].entry.
	if (subcmd == "build" || subcmd == "run") && !hasPositionalArg(rest) {
		if root, err := cwdRoot(); err == nil && pkgm.HasAxiomManifest(root) {
			if m, err := pkgm.LoadAxiomManifest(root); err == nil && m.Entry != "" {
				rest = append(rest, filepath.Join(root, filepath.FromSlash(m.Entry)))
			}
		}
	}
	cliArgs := append([]string{"axiom-pm", subcmd}, rest...)
	return cli.Run(cliArgs, cli.Options{
		BinaryName:     "axiom-pm",
		DefaultBackend: "llvm",
		Version:        axiomVersion,
	})
}

func hasPositionalArg(args []string) bool {
	skipNext := false
	for _, a := range args {
		if a == "--" {
			return false
		}
		if skipNext {
			skipNext = false
			continue
		}
		if a == "-o" || a == "--backend" || a == "--target" {
			skipNext = true
			continue
		}
		if strings.HasPrefix(a, "-") {
			continue
		}
		return true
	}
	return false
}
