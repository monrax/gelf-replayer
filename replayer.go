package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"
)

type Replayer struct {
	storage *Storage
}

func NewReplayer() *Replayer {
	return &Replayer{
		storage: NewStorage(),
	}
}

func (r *Replayer) Replay(target, day, file string) error {
	var logs []*GELFMessage
	var err error

	if file != "" {
		// Replay from specific file
		logs, err = r.storage.GetFromFile(file)
		if err != nil {
			return fmt.Errorf("failed to get logs from file %s: %v", file, err)
		}
	} else if day != "" {
		// Replay from specific day
		logs, err = r.storage.GetFromDay(day)
		if err != nil {
			return fmt.Errorf("failed to get logs from day %s: %v", day, err)
		}
	} else {
		// Replay all logs (default behavior)
		logs, err = r.storage.GetAll()
		if err != nil {
			return fmt.Errorf("failed to get stored logs: %v", err)
		}
	}

	if len(logs) == 0 {
		fmt.Println("No logs to replay")
		return nil
	}

	// Resolve target address
	addr, err := net.ResolveUDPAddr("udp", target)
	if err != nil {
		return fmt.Errorf("failed to resolve target address %s: %v", target, err)
	}

	// Create UDP connection
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %v", target, err)
	}
	defer conn.Close()

	fmt.Printf("Replaying %d GELF messages to %s...\n", len(logs), target)

	successCount := 0
	for i, gelfMsg := range logs {
		// Remove metadata fields that shouldn't be sent
		msgToSend := gelfMsg.GELFMessageNoMetadata

		// Marshal the message
		data, err := json.Marshal(msgToSend)
		if err != nil {
			log.Printf("Error marshaling message %d: %v", i+1, err)
			continue
		}

		// Send the message
		if _, err := conn.Write(data); err != nil {
			log.Printf("Error sending message %d: %v", i+1, err)
			continue
		}

		successCount++

		// Add a small delay to avoid overwhelming the target
		time.Sleep(10 * time.Millisecond)

		// Progress indicator
		if (i+1)%100 == 0 {
			fmt.Printf("Sent %d/%d messages...\n", i+1, len(logs))
		}
	}

	fmt.Printf("Replay completed: %d/%d messages sent successfully\n", successCount, len(logs))
	return nil
}
