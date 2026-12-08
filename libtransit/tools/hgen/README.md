# H-files generator

Inspired by headscan
	https://cs.opensource.google/go/go/+/refs/tags/go1.17.1:src/go/doc/headscan.go

A simple tool that generates C header files for the C API.
It scans the Go packages under the given folders (non-test files that match the
build constraints of the current platform) and creates a `<packagename>.h` file
with a `#define` for each exported constant.

Each constant needs an explicit literal value that means the same in C, such as an
interpreted string, a decimal or hex number, or an ASCII character. Constants with
`iota`, expressions, other constants or implicit repetition as values are reported as
errors, and so are doc comments that contain `*/`. Any error
makes `hgen` exit with status 1 without writing the header of that package, so a
failed run does not leave a partial header behind for make.


## Usage

```
$ go run ./libtransit/tools/hgen/ --help
Usage of hgen:
      --folders strings     Folder pathes
      --no-prefix           Omit prefixing constant name
      --out-prefix string   Prefix for the output header file name and include guard (does not affect constant names)
      --verbose int8        Verbose level 0..3 (default 2)
```

The libtransit Makefile generates `sdktransit.h` this way, and merges it with the
cgo-generated `libtransit.h` into `libtransit_compat.h`:

```
$ cd libtransit && go run ./tools/hgen/ --folders ../sdk/transit --out-prefix sdk && head sdktransit.h
#ifndef SDKTRANSIT_H
#define SDKTRANSIT_H

/* CloudHub Compute Types */
#define TRANSIT_QUERY "Query"
#define TRANSIT_REGEX "Regex"
#define TRANSIT_SYNTHETIC "Synthetic"
#define TRANSIT_INFORMATIONAL "Informational"
#define TRANSIT_PERFORMANCE "Performance"
#define TRANSIT_HEALTH "Health"
```
