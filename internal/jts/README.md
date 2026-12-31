# JTS Port

Package `jtsgen` is a Go translation of
[JTS](https://github.com/locationtech/jts), generated from the Java sources.
This file covers how to regenerate and test it. [DESIGN.md](DESIGN.md) describes
how the translation works.

Run all commands from the repository root.

## Prerequisites

Regenerating the port, running the oracle tests, and recording JDK vectors need:

- JDK 21, with `java` and `javac` on the `PATH`. CI uses Temurin 21.0.9.
- Go, with `gofmt` on the `PATH`.
- `bash`, `curl`, and `sha1sum`.
- Network access on the first run, to download JTS from GitHub and the JUnit
  jars from Maven Central. They are kept in `tools/.cache`, which git ignores.

The oracle tests can also run in Docker, which only needs network access.

## Regenerating the Port

```
internal/jts/tools/translate.sh
```

This replaces the generated files in `jtsgen/`, along with
`tools/translator/REPORT.md` and `tools/translator/runtime-api.txt`. The output
is deterministic, so if nothing has changed, `git diff` is empty afterwards.

Never edit the generated files by hand. To fix a wrong result:

1. Change the translator (`tools/translator/src`) or the runtime
   (`javaruntime/`).
2. Run `translate.sh`. This is needed after adding a member to the runtime too,
   because the translator emits a stub for any runtime member that doesn't
   exist.
3. Review the diff of `jtsgen/`, and check `REPORT.md` for new stubs.
4. Run the tests below.

To port a later JTS commit, set `JTS_COMMIT` in `tools/setup.sh` and follow the
same steps from step 2. `translate.sh` runs `setup.sh`, which downloads the new
commit.

## Running the Tests

The runtime's tests and the translated JTS JUnit tests don't need a JDK:

```
go test ./internal/jts/javaruntime ./internal/jts/jtsgen
```

The oracle tests compare the port with JTS running on the JVM. To run them in
Docker, as CI does:

```
make jtsoracle
```

To run them directly:

```
go test -timeout=30m ./internal/jts/oracle
```

The tests run `setup.sh` and compile the Java driver themselves. Add `-short` to
run `TestCorpus` on fewer geometries, and `-v` to print the number of matches,
mismatches, and skips for each operation.

## Recording JDK Vectors

The programs in `tools/jdkvectors` write the expected results in
`javaruntime/testdata`, and the tables in `javaruntime/text_chardata.go` and
`javaruntime/text_localedata.go`. The comment at the top of each program gives
the command to run it. Run a program again after changing the cases it records.
