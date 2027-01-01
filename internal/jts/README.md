# JTS Port

Package `jtsgen` is a Go translation of
[JTS](https://github.com/locationtech/jts), generated from the Java sources.
This file covers how to regenerate and test it. [DESIGN.md](DESIGN.md) describes
how the translation works.

Run all commands from the repository root. They run in Docker, and CI runs the
same commands.

## Regenerating the Port

```
make jtsgenerate
```

This replaces:

- the port in `jtsgen/`, along with `tools/translator/REPORT.md` and
  `tools/translator/runtime-api.txt`
- the JDK results in `javaruntime/testdata`, which the runtime's tests replay
- the runtime's Unicode and locale tables, `javaruntime/text_chardata.go` and
  `javaruntime/text_localedata.go`

The output is deterministic, so if nothing has changed, `git diff` is empty
afterwards. CI fails if the committed files differ from the output.

The first run downloads JTS from GitHub and the JUnit jars from Maven Central.
They are kept in `tools/.cache`, which git ignores.

Never edit the generated files by hand. To fix a wrong result:

1. Change the translator (`tools/translator/src`) or the runtime
   (`javaruntime/`).
2. Run `make jtsgenerate`. This is needed after adding a member to the runtime
   too, because the translator emits a stub for any runtime member that doesn't
   exist.
3. Review the diff of `jtsgen/`, and check `REPORT.md` for new stubs.
4. Run the tests below.

To port a later JTS commit, set `JTS_COMMIT` in `tools/setup.sh` and follow the
same steps from step 2.

To change which JDK results the runtime is tested against, edit the programs in
`tools/jdkvectors` and run `make jtsgenerate`.

## Running the Tests

The runtime's tests and the translated JTS JUnit tests are part of the
repository's unit tests:

```
make unit
```

The oracle tests compare the port with JTS running on the JVM:

```
make jtsoracle
```
