package main

import (
	"os"

	"github.com/gocelery/gocelery"
	"github.com/joho/godotenv"
	"github.com/rotationalio/endeavor/pkg"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/store"
	"github.com/rotationalio/endeavor/pkg/tasks"
	"github.com/rotationalio/endeavor/pkg/web"
	"github.com/urfave/cli/v2"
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

	var db store.Store
	if db, err = store.Open(conf.DatabaseURL); err != nil {
		return cli.Exit(err, 1)
	}
	defer db.Close()

	var cc *gocelery.CeleryClient
	if conf.Tasks.Enabled {
		if cc, err = tasks.New(conf.Tasks); err != nil {
			return cli.Exit(err, 1)
		}
		cc.StartWorker()
		defer cc.StopWorker()
	}

	srv, err := web.New(conf, db, cc)
	if err != nil {
		return cli.Exit(err, 1)
	}

	shutdown := make(chan error, 1)
	if err = srv.Serve(shutdown); err != nil {
		return cli.Exit(err, 1)
	}
	defer srv.Shutdown()

	// Wait for shutdown signal
	err = <-shutdown
	if err != nil {
		return cli.Exit(err, 1)
	}

	return nil
}
