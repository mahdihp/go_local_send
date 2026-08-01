package main

import (
	"context"
	"fmt"
	"go_local_send/internal/discovery"
	"go_local_send/internal/peer"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/google/uuid"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	id := uuid.NewString()

	manager := peer.NewManager()

	pkt := discovery.HelloPacket{
		ID:      id,
		Name:    hostname(),
		Port:    8080,
		OS:      runtime.GOOS,
		Version: "0.1.0",
	}
	fmt.Println(pkt)
	go discovery.StartSender(ctx, pkt)
	go discovery.StartReceiver(ctx, id, manager)

	fmt.Println("golocalsendd started")
	<-ctx.Done()
}

func hostname() string {
	h, _ := os.Hostname()
	return h
}
