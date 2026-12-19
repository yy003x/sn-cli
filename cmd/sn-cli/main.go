package main

import (
	"fmt"
	"os"

	"github.com/yy003x/sn-cli/internal/interfaces/cli"

	"github.com/yy003x/sn-cli/internal/application/nativesession"
)

func main() {
	var err error
	if len(os.Args) == 5 && os.Args[1] == "__session-worker" {
		err = nativesession.RunWorker(os.Args[2], os.Args[3], os.Args[4])
	} else if handled, code := cli.Dispatch(os.Args[1:], os.Stdout, os.Stderr); handled {
		os.Exit(code)
	} else {
		err = cli.Run(os.Args[1:], os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sn-cli:", err)
		os.Exit(1)
	}
}
