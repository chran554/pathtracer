# Pathtracer

This Go project builds a path tracer and a collection of scene generators. Run build and render commands from the repository root so the programs can resolve scene and asset paths.

## Working on the renderer

- Start in `cmd/pathtracer/` for ray intersections, light transport, and shading. The renderer tests live alongside the implementation.
- Use `internal/pkg/scene/` for the in-memory scene model and `internal/pkg/renderfile/` for its on-disk representation. When a change needs to survive a save and reload, check the serialization tests in `internal/pkg/renderfile/`.
- Look in `cmd/scene/` for scene generators and `cmd/scene/test/` for examples that exercise individual features.
- Rendering notes and reference images live in `documentation/functionality/`. They are referenced from `README.md` mainly used for publishing on github project page.

## Coding conventions

The community-maintained layout guide groups executable entry points under `cmd/` and project-private packages under `internal/`. Follow that pattern here by placing renderer and scene-generator commands under `cmd/` and shared project code under `internal/pkg/`. See [Standard Go Project Layout](https://github.com/golang-standards/project-layout).

### Code readability

- Choose variable names that convey what each value represents.
- Use inline comments to describe the purpose of distinct sections of code and explain complex logic.
- Use blank lines between logical sections within a function.

### Go doc comments

- Write a brief Go doc comment for every new exported function or method. Also document unexported functions and methods that are complex or have non-obvious parameters or return values.
- Place the comment directly above the declaration. Start with the function or method name and describe what it does in one sentence. Omit references to callers and implementation details.
- Describe each parameter by name on its own comment line. Include units or valid ranges when they clarify its meaning.
- If the function is part of or implements a specific algorithm or formulae then include references to the appropriate information.  
- Describe each return value on its own comment line. You may omit an ordinary `error` result. If a specific sentinel error requires handling, name it and state when it is returned.

### Structs and fields

- Document what each struct represents. For an exported struct, place a brief Go doc comment directly above its declaration and start it with the type name.
- In both exported and unexported structs, document fields with a trailing `//` comment on the declaration line. Start with the field name. State valid ranges, units, technical constraints, or other non-obvious behavior where applicable. A trivial field whose name and type fully explain it may omit the comment.

### Tests

- Give each test function a brief Go doc comment describing what it exercises and the outcome it verifies.
- If a test is temporary, say so in its Go doc comment. If it guards against a specific regression, describe the original failure in that comment.
- Where practical, organize each test into setup, the operation under test, and verification of the result. Label those sections with the line comments `// Arrange`, `// Act`, and `// Assert`.
- Tests should be parametrized when applicable.

## Build and verification

- Use the Go version declared in `go.mod`. On a fresh checkout, use `git lfs pull` to fetch the large assets used by scenes and asset-dependent tests.
- Run `make build` to produce `bin/pathtracer`. For a focused renderer change, run `go test ./cmd/pathtracer`. Run `make test` for the full suite, or `make all` for tests, formatting checks, vet, and a build.
- Format edited Go files with `gofmt -w`. The Makefile's `fmt` target checks formatting.
- To check a visual change on macOS, run `./build_and_render.sh cornellbox`, substituting the name of a scene that exercises the change. The script generates `scene/<name>.render.zip` and replaces `rendered/<name>/` before rendering. Save any comparison images you need from that directory first.

## Glossary

Use and update the `GLOSSARY.md` with explanations of concepts and words that are used to communicate features and concepts developing and maintaining the pathtracer application.
Make sure the explanations are concise, crisp and to the point, using plain language.

## Project skill

The [run-workflow skill](.agents/skills/run-workflow/SKILL.md) describes how to orchestrate multi-agent tasks in clients that provide the `run_workflow` tool.
