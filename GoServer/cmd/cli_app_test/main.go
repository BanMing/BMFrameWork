// Package cli_app_test
// @Author:BanMing
// @Date  :7/2/20212:23 PM

package main

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
	"os"
)

func main() {
	app := &cli.App{
		Name:  "Cli App Test",
		Usage: "make an test entrance",
		Action: func(context *cli.Context) error {
			fmt.Println("boom I say!")
			return nil
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		logrus.Fatal(err)
	}
}
