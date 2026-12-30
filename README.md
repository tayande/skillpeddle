# SkillPeddle

SkillPeddle turns a skill and the time you have into a clear daily learning plan.

The project is at its first stage: the server, the home page and the automatic checks.

## Run it on your computer

You need Go 1.26 or newer. Go 1.21 to 1.25 can also work, because it downloads the right version by itself.

```bash
git clone https://github.com/tayande/skillpeddle.git
cd skillpeddle
go run .
```

Open http://localhost:3000.

To use a different port:

```bash
PORT=8080 go run .
```

## Run the checks

```bash
gofmt -l .
go vet ./...
go test ./...
```

`gofmt -l .` prints nothing when the formatting is correct.

## Project structure

| Path | What it holds |
| --- | --- |
| `main.go` | Starts the server |
| `internal/handlers` | Reads requests and returns pages |
| `templates` | HTML pages |
| `static` | CSS |
| `.github/workflows` | Checks that run on every pull request |

## How changes are made

Every change is made on its own branch and reaches `main` through a pull request.
