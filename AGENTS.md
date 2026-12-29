# Go Testing Rules

- Standard library `testing` only. Do NOT import `testify`, `gomock`, or external libraries.
- Table-driven tests with `t.Run` only when there are 2+ distinct cases; write a direct test function for single cases.
- Keep assertions concise: compare structs with `go-cmp` or direct field checks, and format failures as `got %v, want %v`.
- Never alter production code to make a test pass without asking first.
- Run `go test -race ./...` on the target package after every edit.
- Run `golangci-lint run` as well, according to the `.golangci.yml` config.
