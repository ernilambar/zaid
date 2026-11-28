package main

import (
	"bytes"
	"context"
	"testing"

	"github.com/ernilambar/zaid/internal/cli"
)

func TestVersionWiring(t *testing.T) {
	var stdout, stderr bytes.Buffer
	s := &cli.IO{Out: &stdout, Err: &stderr}

	code := cli.Execute(context.Background(), s, cli.NewRoot(s, version), []string{"--version"})

	if code != 0 || stdout.String() != version+"\n" || stderr.Len() != 0 {
		t.Errorf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}
