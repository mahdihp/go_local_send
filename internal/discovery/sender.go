package discovery

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"time"

	"golang.org/x/net/ipv4"
)

func StartSender(ctx context.Context, pkt HelloPacket) error {
	// ساخت UDP socket
	conn, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		return err
	}
	defer conn.Close()

	// تبدیل به ipv4.PacketConn
	p := ipv4.NewPacketConn(conn)

	// پیدا کردن کارت شبکه
	ifi, err := DefaultInterface()
	if err != nil {
		return err
	}

	log.Println("multicast interface:", ifi.Name)

	// تعیین interface برای ارسال multicast
	if err := p.SetMulticastInterface(ifi); err != nil {
		return err
	}

	// اجازه دریافت packet توسط خود سیستم (برای تست لوکال)
	if err := p.SetMulticastLoopback(true); err != nil {
		return err
	}

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil

		case <-ticker.C:

			data, err := json.Marshal(pkt)
			if err != nil {
				continue
			}

			n, err := p.WriteTo(data, nil, MulticastAddr)

			if err != nil {
				log.Println("send error:", err)
				continue
			}

			log.Println("sent bytes:", n)
		}
	}
}
