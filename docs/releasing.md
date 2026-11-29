# Releasing hush

hush ships from source: the Homebrew formula in
[Kyu-seok/homebrew-tap](https://github.com/Kyu-seok/homebrew-tap)
(`Formula/hush.rb`) builds a tagged tarball, and `go install` builds a tagged
module version. A release is a tag plus a formula bump.

1. **Tag** a commit that is on `main` (the gate passes there: `gofmt -l .`
   prints nothing, `go vet ./...` and `go test ./...` pass). Use an annotated
   tag:

   ```sh
   git tag -a v0.0.2 -m "hush v0.0.2"
   git push origin v0.0.2
   ```

2. **Compute the sha256** of the tarball GitHub serves for the tag:

   ```sh
   curl -fsSL https://github.com/Kyu-seok/hush/archive/refs/tags/v0.0.2.tar.gz | shasum -a 256
   ```

3. **Bump the formula** in the tap: set `url` to the new tag's tarball and
   `sha256` to the value from step 2, then commit and push to `master`.

   ```sh
   cd "$(brew --repository)/Library/Taps/kyu-seok/homebrew-tap"
   $EDITOR Formula/hush.rb
   git commit -am "hush 0.0.2" && git push
   ```

4. **Check** it:

   ```sh
   brew update && brew upgrade Kyu-seok/tap/hush   # or brew install
   hush version                                    # hush v0.0.2
   brew test Kyu-seok/tap/hush
   brew audit --strict --online Kyu-seok/tap/hush
   brew developer off                              # audit turns developer mode on
   GOBIN=/tmp/hush-check go install github.com/Kyu-seok/hush@v0.0.2
   /tmp/hush-check/hush version                    # hush v0.0.2
   ```

   `brew audit` refuses a formula from a tap you haven't trusted: run
   `brew trust --formula kyu-seok/tap/hush` once per machine. A new tag can
   take a few minutes to reach proxy.golang.org; `GOPROXY=direct` skips it.
   `GOBIN` keeps that binary from shadowing the Homebrew one.

## How the version gets in

`hush version` prints `internal/version.Version`. The formula injects the tag
with `-ldflags "-X github.com/Kyu-seok/hush/internal/version.Version=v#{version}"`.
`go install github.com/Kyu-seok/hush@v0.0.2` needs no flags: hush falls back to
the module version Go records in the binary. Any other build (untagged commit,
dirty checkout) prints `dev`.

Never move or delete a pushed tag: the formula's sha256 pins its tarball.
