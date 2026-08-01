package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"

	"golang.org/x/net/ipv4"

	"go_local_send/internal/peer"
)

func StartReceiver(ctx context.Context, selfID string, manager *peer.Manager) error {

	// ساخت UDP socket
	conn, err := net.ListenPacket("udp4", ":53317")
	if err != nil {
		return err
	}
	defer conn.Close()

	// تبدیل به ipv4 PacketConn
	p := ipv4.NewPacketConn(conn)

	// پیدا کردن interface شبکه
	ifi, err := DefaultInterface()
	if err != nil {
		return err
	}

	log.Println("multicast interface:", ifi.Name)

	// Join شدن به گروه multicast
	if err := p.JoinGroup(ifi, MulticastAddr); err != nil {
		return err
	}

	defer func() {
		_ = p.LeaveGroup(ifi, MulticastAddr)
	}()

	// فعال کردن loopback
	if err := p.SetMulticastLoopback(true); err != nil {
		return err
	}

	buf := make([]byte, 2048)

	for {

		select {
		case <-ctx.Done():
			return nil

		default:
		}

		n, cm, src, err := p.ReadFrom(buf)
		if err != nil {
			continue
		}

		log.Printf("received %d bytes from %v via %+v", n, src, cm)

		var pkt HelloPacket

		if err := json.Unmarshal(buf[:n], &pkt); err != nil {
			continue
		}

		// خودش را نادیده بگیر
		if pkt.ID == selfID {
			continue
		}

		udpAddr, ok := src.(*net.UDPAddr)
		if !ok {
			continue
		}

		manager.Update(&peer.Peer{
			ID:      pkt.ID,
			Name:    pkt.Name,
			IP:      udpAddr.IP.String(),
			Port:    pkt.Port,
			OS:      pkt.OS,
			Version: pkt.Version,
		})
		fmt.Println(len(manager.Peers))
	}
}
