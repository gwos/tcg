package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/pflag"
)

type Cfg struct {
	Folders   []string
	NoPrefix  bool
	OutPrefix string
	Verbose   int8
}

var (
	cfg     = new(Cfg)
	cfgOnce sync.Once

	// failed is set by logError, so that any error makes the run exit non-zero.
	failed bool

	logError, logWarn, logInfo, logDebug = func(flags int, calldepth int, level *int8) (
		func(format string, a ...any),
		func(format string, a ...any),
		func(format string, a ...any),
		func(format string, a ...any),
	) {
		loggerErr := log.New(log.Writer(), "ERR ", flags)
		loggerWrn := log.New(log.Writer(), "WRN ", flags)
		loggerInf := log.New(log.Writer(), "INF ", flags)
		loggerDbg := log.New(log.Writer(), "DBG ", flags)
		return func(format string, a ...any) {
				failed = true
				_ = loggerErr.Output(calldepth, fmt.Sprintf(format, a...))
			},
			func(format string, a ...any) {
				if *level > 0 {
					_ = loggerWrn.Output(calldepth, fmt.Sprintf(format, a...))
				}
			},
			func(format string, a ...any) {
				if *level > 1 {
					_ = loggerInf.Output(calldepth, fmt.Sprintf(format, a...))
				}
			},
			func(format string, a ...any) {
				if *level > 2 {
					_ = loggerDbg.Output(calldepth, fmt.Sprintf(format, a...))
				}
			}
	}(log.Lmsgprefix|log.Lshortfile|log.Ldate|log.Ltime|log.LUTC, 2, &(cfg.Verbose))
)

func getCfg() *Cfg {
	cfgOnce.Do(func() {
		flags := pflag.NewFlagSet(os.Args[0], pflag.ExitOnError)
		flags.SortFlags = false
		folders := flags.StringSlice("folders", nil, "Folder pathes")
		noPrefix := flags.Bool("no-prefix", false, "Omit prefixing constant name")
		outPrefix := flags.String("out-prefix", "", "Prefix for the output header file name and include guard (does not affect constant names)")
		verbose := flags.Int8("verbose", 2, "Verbose level 0..3")
		if err := flags.Parse(os.Args[1:]); err != nil {
			logError("could not parse options: %s", err)
		}
		cfg.Folders = *folders
		cfg.NoPrefix = *noPrefix
		cfg.OutPrefix = *outPrefix
		if *verbose < 0 {
			*verbose = 0
		}
		if *verbose > 3 {
			*verbose = 3
		}
		cfg.Verbose = *verbose
		logInfo("starting with options: %+v", *cfg)
	})
	return cfg
}

// parseDir parses the non-test Go files of dir that match the build constraints
// of the current platform, and groups them by package name.
func parseDir(fset *token.FileSet, dir string) (map[string][]*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	pkgs := make(map[string][]*ast.File)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if ok, err := build.Default.MatchFile(dir, name); err != nil {
			return nil, err
		} else if !ok {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		pkgs[f.Name.Name] = append(pkgs[f.Name.Name], f)
	}
	return pkgs, nil
}

// writeHFile writes the constants as #defines to the header file for the package.
// The file is written only when all constants could be converted, so that a failed
// run does not leave a partial header that make would consider up to date.
func writeHFile(fset *token.FileSet, name string, cc []*doc.Value) {
	name = formatConstName(name)
	// out-prefix renames the file and include guard (e.g. transit.h ->
	// sdktransit.h / SDKTRANSIT_H) without touching the constant-name prefix,
	// so callers can avoid header file-name collisions.
	outName := strings.ToUpper(getCfg().OutPrefix) + name
	fname := strings.ToLower(outName) + ".h"

	var b bytes.Buffer
	fmt.Fprintf(&b, "#ifndef %s_H\n#define %s_H\n", outName, outName)
	prefix := name + "_"
	if getCfg().NoPrefix {
		prefix = ""
	}
	for _, d := range cc {
		if err := writeConst(&b, fset, d, prefix); err != nil {
			logError("could not create file: %s: %s", fname, err)
			return
		}
	}
	fmt.Fprintf(&b, "\n#endif /* %s_H */\n", outName)

	if err := os.WriteFile(fname, b.Bytes(), 0o644); err != nil {
		logError("could not create file: %s: %s", fname, err)
		return
	}
	logInfo("create file: %s", fname)
}

// writeConst writes a #define for each exported constant of the declaration.
// Each constant needs an explicit literal value that is valid in C as well, such
// as an interpreted string, a decimal or hex number, or an ASCII character.
// Values computed by the compiler (iota, expressions, implicit repetition) are
// not supported.
func writeConst(w io.Writer, fset *token.FileSet, d *doc.Value, prefix string) error {
	if d.Decl.Tok != token.CONST {
		return nil
	}
	if len(d.Doc) > 0 {
		if err := writeComment(w, fset, d.Doc, d.Decl.Pos()); err != nil {
			return err
		}
	}
	for _, spec := range d.Decl.Specs {
		s := spec.(*ast.ValueSpec)
		if len(s.Values) != len(s.Names) {
			return fmt.Errorf("%s: constant without an explicit value for each name", fset.Position(s.Pos()))
		}
		if s.Doc != nil {
			if err := writeComment(w, fset, s.Doc.Text(), s.Doc.Pos()); err != nil {
				return err
			}
		}
		for i, n := range s.Names {
			if !n.IsExported() {
				continue
			}
			v, ok := s.Values[i].(*ast.BasicLit)
			if !ok || !isCLiteral(v) {
				return fmt.Errorf("%s: constant %s: value is not a literal that is valid in C", fset.Position(s.Values[i].Pos()), n.Name)
			}
			fmt.Fprintf(w, "#define %s%s %s\n", prefix, formatConstName(n.Name), v.Value)
		}
	}
	return nil
}

// writeComment writes a doc comment as a C comment, which cannot contain "*/".
func writeComment(w io.Writer, fset *token.FileSet, text string, pos token.Pos) error {
	if strings.Contains(text, "*/") {
		return fmt.Errorf(`%s: doc comment contains "*/", which would end the C comment`, fset.Position(pos))
	}
	fmt.Fprintf(w, "\n/* %s */\n", strings.Trim(text, "\n"))
	return nil
}

// isCLiteral reports whether a Go literal has the same meaning in C.
func isCLiteral(v *ast.BasicLit) bool {
	switch v.Kind {
	case token.STRING:
		return strings.HasPrefix(v.Value, `"`) // not a raw string
	case token.INT, token.FLOAT:
		lower := strings.ToLower(v.Value)
		return !strings.Contains(lower, "_") && !strings.HasPrefix(lower, "0o") && !strings.HasPrefix(lower, "0b")
	case token.CHAR:
		// A C character constant has type int and is a single byte only for ASCII,
		// e.g. 'é' and '\xff' have other values in C.
		r, _, tail, err := strconv.UnquoteChar(v.Value[1:len(v.Value)-1], '\'')
		return err == nil && tail == "" && r < utf8.RuneSelf
	}
	return false
}

func formatConstName(s string) string {
	if len(s) < 2 {
		return strings.ToUpper(s)
	}
	var b strings.Builder
	for i, c := range s {
		b.WriteRune(unicode.ToUpper(c))
		if i < len(s)-1 &&
			unicode.IsLetter(c) && unicode.IsLower(c) &&
			unicode.IsLetter(rune(s[i+1])) && unicode.IsUpper(rune(s[i+1])) {
			b.WriteRune('_')
		}
	}
	return b.String()
}

func main() {
	_ = getCfg()

	/* inspired by headscan
	https://cs.opensource.google/go/go/+/refs/tags/go1.16:src/go/doc/headscan.go */
	for _, root := range cfg.Folders {
		fset := token.NewFileSet()
		// The callback logs its errors and returns nil, so that the walk goes on
		// with the other directories; logError makes the run fail at the end.
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				logError("could not walk dir: %s: %s", path, e)
				return nil
			}
			if !d.IsDir() {
				return nil
			}
			pkgs, err := parseDir(fset, path)
			if err != nil {
				logError("could not parse dir: %s: %s", path, err)
				return nil
			}
			for _, name := range slices.Sorted(maps.Keys(pkgs)) {
				d, err := doc.NewFromFiles(fset, pkgs[name], path)
				if err != nil {
					logError("could not read package docs: %s: %s", path, err)
					continue
				}
				logDebug("package: %s; doc: %+v", name, d)

				var cc []*doc.Value
				cc = append(cc, d.Consts...)
				for _, d := range d.Types {
					cc = append(cc, d.Consts...)
				}
				if len(cc) > 0 {
					writeHFile(fset, name, cc)
				}
			}
			return nil
		})
	}
	if failed {
		os.Exit(1)
	}
}
