package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	wordspb "yadro.com/course/proto/words"
	"yadro.com/course/words/config"
	"yadro.com/course/words/words"
)

const maxPhraseLen = 20000

type normalizer interface {
	Norm(phrase string) []string
}

type server struct {
	wordspb.UnimplementedWordsServer
	normalizer normalizer
}

func (s *server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *server) Norm(_ context.Context, in *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	if len(in.Phrase) > maxPhraseLen {
		return nil, status.Error(codes.ResourceExhausted, "phrase size")
	}

	list := s.normalizer.Norm(in.Phrase)

	return &wordspb.WordsReply{
		Words: list,
	}, nil
}

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "", "server configuration file")
	flag.Parse()
	if err := run(configPath); err != nil {
		log.Fatal(err)
	}
}

func run(configPath string) error {

	cfg, err := config.MustLoad(configPath)

	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve(ctx, listener)
}

func serve(ctx context.Context, listener net.Listener) error {
	s := grpc.NewServer()
	wordspb.RegisterWordsServer(s, &server{normalizer: words.New()})
	reflection.Register(s)

	go func() {
		<-ctx.Done()
		s.GracefulStop()
	}()
	return s.Serve(listener)
}
