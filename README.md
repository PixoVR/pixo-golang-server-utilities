# pixo-golang-server-utilities
A collection of useful libraries for streamlining the development of golang servers

## Private Go modules

`pixo-golang-clients` and `pixo-golang-server-utilities` are private. Sign in with `gh auth login`, then run once:

```bash
go env -w GOPRIVATE="$(go env GOPRIVATE),github.com/PixoVR/pixo-golang-clients,github.com/PixoVR/pixo-golang-server-utilities"
gh auth setup-git
```

CI uses the `pixo-go-modules-read` GitHub App.
