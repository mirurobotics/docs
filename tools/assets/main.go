package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const usage = `usage:
  assets check <base> [images]
  assets preview <images>
  assets publish <base> <head> [images]`

type env struct {
	repo   repo
	getenv func(string) string
}

func main() {
	ctx := context.Background() //nolint:bgctx
	deps := env{repo: repo{dir: "."}, getenv: os.Getenv}
	os.Exit(run(ctx, deps, os.Args[1:], os.Stdout))
}

func run(ctx context.Context, deps env, args []string, out io.Writer) int {
	cmd, ok := commands()[first(args)]
	if !ok || len(args)-1 < cmd.minArgs || len(args)-1 > cmd.maxArgs {
		_, _ = fmt.Fprintln(out, usage)
		return 2
	}
	results, err := cmd.run(ctx, deps, args[1:])
	if err != nil {
		_, _ = fmt.Fprintf(out, "::error::assets %s: %v\n", args[0], err)
		return 2
	}
	return report(results, out)
}

type command struct {
	minArgs, maxArgs int
	run              func(context.Context, env, []string) ([]result, error)
}

func commands() map[string]command {
	return map[string]command{
		"check":   {minArgs: 1, maxArgs: 2, run: runCheck},
		"preview": {minArgs: 1, maxArgs: 1, run: runPreview},
		"publish": {minArgs: 2, maxArgs: 3, run: runPublish},
	}
}

func runCheck(ctx context.Context, deps env, args []string) ([]result, error) {
	lookup := site{client: &http.Client{Timeout: 30 * time.Second}, base: assetsURL}
	return check(ctx, deps.repo, lookup, args[0], optional(args, 1))
}

func runPreview(_ context.Context, deps env, args []string) ([]result, error) {
	return nil, preview(deps.repo, args[0])
}

func runPublish(ctx context.Context, deps env, args []string) ([]result, error) {
	endpoint, name := deps.getenv("R2_ENDPOINT"), deps.getenv("R2_BUCKET")
	if endpoint == "" || name == "" {
		return nil, errors.New("missing R2_ENDPOINT or R2_BUCKET")
	}
	store, err := newR2(ctx, endpoint, name)
	if err != nil {
		return nil, err
	}
	images := optional(args, 2)
	staged, err := deps.repo.images(images)
	if err != nil {
		return nil, err
	}
	pub := publisher{
		repo: deps.repo, bucket: store, images: images, staged: setOf(staged),
	}
	return publish(ctx, pub, args[0], args[1])
}

func optional(args []string, index int) string {
	if len(args) <= index {
		return ""
	}
	return args[index]
}

func first(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func report(results []result, out io.Writer) int {
	code := 0
	for _, res := range results {
		switch {
		case res.failed():
			_, _ = fmt.Fprintf(out, "::error::%s\n", res.message())
			code = 1
		case res.status == uploaded:
			_, _ = fmt.Fprintln(out, res.message())
		}
	}
	return code
}
