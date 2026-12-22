package builder

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"

	"github.com/Pak3n/order-service/internal/app/config"
	rhandler "github.com/Pak3n/order-service/internal/app/handler/http"
	rhealth "github.com/Pak3n/order-service/internal/app/handler/http/health"
	"github.com/Pak3n/order-service/internal/app/processor"
	rprocessor "github.com/Pak3n/order-service/internal/app/processor/http"
	rcpostgres "github.com/Pak3n/order-service/internal/app/repository/conn/postgres"
)

type Builder struct {
	cCtx *cli.Context
	ctx  context.Context
	wg   sync.WaitGroup
	err  error
	cfg  config.Config

	chErrors chan error

	connPostgres *rcpostgres.Client

	healthHandler rhandler.Health

	processors []processor.Processor
}

func NewBuilder(cCtx *cli.Context) *Builder {
	ctx, cancel := context.WithCancel(context.Background())

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-signalCh
		log.Info().Str("signal", sig.String()).Msg("Shutdown is requested")
		cancel()
	}()

	return &Builder{
		cCtx:       cCtx,
		ctx:        ctx,
		chErrors:   make(chan error, 1),
		processors: make([]processor.Processor, 0),
	}
}

func (b *Builder) BuildConfig() {
	b.exec(func(b *Builder) {
		b.buildConfig()
	})
}

func (b *Builder) buildConfig() {
	args := config.LoadArgs{
		Output:          b.cCtx.App.Writer,
		EnableSimpleLog: b.cCtx.Bool("no-json"),
	}
	config.Load(args)
	b.cfg = config.Root
}

func (b *Builder) BuildRepoConnPostgres() {
	b.exec(func(b *Builder) {
		conn, err := rcpostgres.NewClient(b.ctx, b.cfg.Repository.Postgres)
		if err != nil {
			b.err = err
			return
		}
		b.connPostgres = conn
	})
}

func (b *Builder) BuildHealthHandler() {
	b.exec(func(b *Builder) {
		b.healthHandler = rhealth.NewHandler()
	})
}

func (b *Builder) BuildProcHttp() {
	b.exec(func(b *Builder) {
		b.processors = append(b.processors, rprocessor.NewHTTP(b.healthHandler, b.cfg.Processor.WebServer))
	})
}

func (b *Builder) Run() {
	if b.err != nil {
		log.Fatal().Err(b.err).Msg("Failed to initialize application")
	}

	log.Info().Msg("Application initialized")
	defer log.Info().Msg("Application completed")

	go b.printErrors()
	go b.waitForSignal()

	for _, proc := range b.processors {
		proc.StartAsync(b.ctx, &b.wg)
	}

	b.wg.Wait()
}

func (b *Builder) waitForSignal() {
	<-b.ctx.Done()
	log.Info().Msg("Shutdown signal received")
}

func (b *Builder) printErrors() {
	for err := range b.chErrors {
		log.Error().Err(err).Msg("Processor error")
	}
}

func (b *Builder) exec(cb func(b *Builder)) {
	if b.err != nil {
		select {
		case b.chErrors <- b.err:
		default:
		}
		return
	}
	cb(b)
}
