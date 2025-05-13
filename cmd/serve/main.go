package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/rotationalio/endeavor/pkg"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/store"
	"github.com/rotationalio/endeavor/pkg/web"
	"github.com/urfave/cli/v2"
)

var (
	db   store.Store
	conf config.Config
)

func main() {
	godotenv.Load()

	app := cli.NewApp()
	app.Name = "endeavor"
	app.Usage = "start and manage the endeavor server"
	app.Version = pkg.Version(false)
	app.Flags = []cli.Flag{}
	app.Commands = []*cli.Command{
		{
			Name:     "serve",
			Usage:    "start the endeavor server",
			Action:   serve,
			Category: "server",
		},
	}

	app.Run(os.Args)
}

func serve(c *cli.Context) (err error) {
	var conf config.Config
	if conf, err = config.New(); err != nil {
		return cli.Exit(err, 1)
	}

	if db, err = store.Open(conf.DatabaseURL); err != nil {
		return cli.Exit(err, 1)
	}
	defer db.Close()

	srv, err := web.New(conf, db)
	if err != nil {
		return cli.Exit(err, 1)
	}
	if err = srv.Serve(nil); err != nil {
		return cli.Exit(err, 1)
	}
	defer srv.Shutdown()

	return nil
}
