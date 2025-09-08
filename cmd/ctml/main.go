package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mntcloud/ctml/internal/parser"
	"github.com/urfave/cli/v2"
)

var template = `<html>
	<head>	
	</head>
	%s
</html>`

func main() {
	app := &cli.App{
		Name:  "ctml",
		Usage: "build html pages in a convenient way",
		Action: func(*cli.Context) error {
			fmt.Println("I don't know this command. Refer to help command for the full list of commands")
			return nil
		},
		Commands: []*cli.Command{
			{
				Name:  "publish",
				Usage: "p",
				Action: func(ctx *cli.Context) error {
					f, err := os.Open("root.ctml")

					if err != nil {
						return fmt.Errorf("open root file: %s", err)
					}

					if err := os.Mkdir("_output", 0660); err != nil {
						if os.IsExist(err) {
							os.Remove("_output")
							os.Mkdir("_output", 0660)
						} else {
							return fmt.Errorf("make output dir: %s", err)
						}
					}

					p := parser.New(f)
					if err := p.Do(); err != nil {
						return fmt.Errorf("parser error: %s", err)
					}

					writeFile, _ := os.Create("./_output/index.html")

					fmt.Fprintf(writeFile, template, p.AST.Print(0))

					writeFile.Close()

					return nil
				},
			},
			{
				Name: "test",
				Action: func(ctx *cli.Context) error {
					p, _ := os.Executable()

					fmt.Printf("path: %s", p)

					return nil
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
