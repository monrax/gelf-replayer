package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Server struct {
	port    int
	storage *Storage
	udpConn *net.UDPConn
	tcpLn   net.Listener
}

type GELFMessageNoMetadata struct {
	Version      string                 `json:"version"`
	Host         string                 `json:"host"`
	ShortMessage string                 `json:"short_message"`
	FullMessage  string                 `json:"full_message,omitempty"`
	Timestamp    float64                `json:"timestamp"`
	Level        int                    `json:"level"`
	Facility     string                 `json:"facility,omitempty"`
	Line         int                    `json:"line,omitempty"`
	File         string                 `json:"file,omitempty"`
	Additional   map[string]interface{} `json:"-"`
}

type GELFMessage struct {
	GELFMessageNoMetadata
	ReceivedAt    time.Time `json:"received_at"`
	SourceAddress string    `json:"source_address"`
}

func NewServer() *Server {
	return &Server{
		port:    12201,
		storage: NewStorage(),
	}
}

func (s *Server) Start(tcp, udp bool) error {
	// If neither TCP nor UDP is specified, enable both
	if !tcp && !udp {
		tcp = true
		udp = true
	}

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Create a context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start a goroutine to wait for shutdown signal
	go func() {
		<-sigChan
		log.Println("Received shutdown signal, shutting down gracefully...")
		cancel()
	}()

	// Start UDP listener if requested
	if udp {
		if err := s.startUDPListener(ctx); err != nil {
			return fmt.Errorf("failed to start UDP listener: %v", err)
		}
	}

	// Start TCP listener if requested
	if tcp {
		if err := s.startTCPListener(ctx); err != nil {
			return fmt.Errorf("failed to start TCP listener: %v", err)
		}
	}

	// Wait for shutdown signal
	<-ctx.Done()

	// Close listeners gracefully
	if s.udpConn != nil {
		s.udpConn.Close()
	}
	if s.tcpLn != nil {
		s.tcpLn.Close()
	}

	log.Println("Stopping message handling...")
	return nil
}

func (s *Server) startUDPListener(ctx context.Context) error {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{
		Port: s.port,
		IP:   net.ParseIP("0.0.0.0"),
	})
	if err != nil {
		return fmt.Errorf("failed to listen on UDP port %d: %v", s.port, err)
	}
	s.udpConn = conn

	log.Printf("GELF UDP server listening on port %d", s.port)

	// Start UDP message handling in a goroutine
	go func() {
		buffer := make([]byte, 8192)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// Set a timeout for reading to allow checking context
				conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
				n, remoteAddr, err := conn.ReadFromUDP(buffer)
				if err != nil {
					if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
						// Timeout is expected, continue to check context
						continue
					}
					log.Printf("Error reading from UDP: %v", err)
					continue
				}

				go s.handleMessage(buffer[:n], remoteAddr)
			}
		}
	}()

	return nil
}

func (s *Server) startTCPListener(ctx context.Context) error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("failed to listen on TCP port %d: %v", s.port, err)
	}
	s.tcpLn = ln

	log.Printf("GELF TCP server listening on port %d", s.port)

	// Start TCP connection handling in a goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// Accept connections without setting a deadline on the listener
				conn, err := ln.Accept()
				if err != nil {
					// Check if the error is due to the listener being closed
					if ctx.Err() != nil {
						// Context was cancelled, stop accepting connections
						return
					}
					log.Printf("Error accepting TCP connection: %v", err)
					continue
				}

				go s.handleTCPConnection(conn, ctx)
			}
		}
	}()

	return nil
}

func (s *Server) handleTCPConnection(conn net.Conn, ctx context.Context) {
	defer conn.Close()

	messageCount := 0

	// Create a scanner to read newline-separated messages
	scanner := bufio.NewScanner(conn)

	// Set a larger buffer for the scanner to handle larger messages
	const maxScanTokenSize = 64 * 1024 // 64KB
	buf := make([]byte, 0, maxScanTokenSize)
	scanner.Buffer(buf, maxScanTokenSize)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Set a timeout for reading
			conn.SetReadDeadline(time.Now().Add(30 * time.Second))

			if scanner.Scan() {
				line := scanner.Text()
				if line == "" {
					continue
				}

				// Create a UDPAddr-like structure for consistency
				remoteAddr := &net.UDPAddr{
					IP:   conn.RemoteAddr().(*net.TCPAddr).IP,
					Port: conn.RemoteAddr().(*net.TCPAddr).Port,
				}

				s.handleMessage([]byte(line), remoteAddr)
				messageCount++
			} else {
				// Check for scanner errors
				if err := scanner.Err(); err != nil {
					if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
						// Timeout is expected, continue to check context
						continue
					}
					log.Printf("Error reading from TCP connection from %s: %v", conn.RemoteAddr(), err)
					return
				}

				// EOF means client closed the connection
				if messageCount == 0 {
					log.Printf("TCP connection closed by client %s without sending any data", conn.RemoteAddr())
				} else {
					log.Printf("TCP connection closed by client %s after %d messages", conn.RemoteAddr(), messageCount)
				}
				return
			}
		}
	}
}

func (s *Server) handleMessage(data []byte, remoteAddr *net.UDPAddr) {
	var gelfMsg GELFMessage
	if err := json.Unmarshal(data, &gelfMsg); err != nil {
		log.Printf("Error parsing GELF message from %s: %v", remoteAddr.String(), err)
		return
	}

	// Add metadata
	gelfMsg.ReceivedAt = time.Now()
	gelfMsg.SourceAddress = remoteAddr.String()

	// Store the message
	if err := s.storage.Store(&gelfMsg); err != nil {
		log.Printf("Error storing GELF message: %v", err)
		return
	}

	log.Printf("Received GELF message from %s: %s", remoteAddr.String(), gelfMsg.ShortMessage)
}
