package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net"
	"strings"
	"sync"
	"time"
)

type Scale struct {
	mu       sync.Mutex
	weight   float64
	tare     float64
	stable   bool
	lastMove time.Time
}

func NewScale() *Scale {
	return &Scale{
		weight:   125.0,
		stable:   true,
		lastMove: time.Now(),
	}
}

func (s *Scale) GetWeight() (float64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Symulacja zmian wskazania.
	if rand.Intn(4) == 0 {
		s.weight += rand.Float64()*0.4 - 0.2
		s.weight = math.Max(0, s.weight)
		s.stable = false
		s.lastMove = time.Now()
	}

	// Stabilizacja po 2 sekundach bez zmiany.
	if time.Since(s.lastMove) >= 2*time.Second {
		s.stable = true
	}

	return s.weight - s.tare, s.stable
}

func (s *Scale) Tare() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tare = s.weight
}

func (s *Scale) Zero() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.weight = 0
	s.tare = 0
	s.stable = true
	s.lastMove = time.Now()
}

func formatWeight(weight float64, stable bool) string {
	status := "US"
	if stable {
		status = "ST"
	}

	return fmt.Sprintf("%s  %10.3f g\r\n", status, weight)
}

func handleClient(conn net.Conn, scale *Scale) {
	defer conn.Close()

	log.Printf("Połączono: %s", conn.RemoteAddr())

	reader := bufio.NewScanner(conn)
	writer := bufio.NewWriter(conn)
	continuous := false
	continuousStable := false

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		if continuous {
			select {
			case <-ticker.C:
				weight, stable := scale.GetWeight()

				if continuousStable && !stable {
					continue
				}

				if _, err := fmt.Fprint(writer, formatWeight(weight, stable)); err != nil {
					return
				}
				if err := writer.Flush(); err != nil {
					return
				}

			default:
			}
		}

		if !reader.Scan() {
			return
		}

		cmd := strings.ToUpper(strings.TrimSpace(reader.Text()))
		log.Printf("Komenda %q od %s", cmd, conn.RemoteAddr())

		switch cmd {
		case "SI":
			weight, stable := scale.GetWeight()
			fmt.Fprint(writer, formatWeight(weight, stable))

		case "S":
			deadline := time.Now().Add(10 * time.Second)

			for {
				weight, stable := scale.GetWeight()
				if stable {
					fmt.Fprint(writer, formatWeight(weight, true))
					break
				}

				if time.Now().After(deadline) {
					fmt.Fprint(writer, formatWeight(weight, false))
					break
				}

				time.Sleep(100 * time.Millisecond)
			}

		case "C":
			continuous = true
			continuousStable = true

		case "CU":
			continuous = true
			continuousStable = false

		case "Q":
			continuous = false

		case "T":
			scale.Tare()
			fmt.Fprint(writer, "T\r\n")

		case "Z":
			scale.Zero()
			fmt.Fprint(writer, "Z\r\n")

		default:
			fmt.Fprint(writer, "?\r\n")
		}

		if err := writer.Flush(); err != nil {
			return
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	scale := NewScale()

	listener, err := net.Listen("tcp", "127.0.0.1:4001")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("Emulator RADWAG TCP/IP: 127.0.0.1:4001")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Błąd połączenia:", err)
			continue
		}

		go handleClient(conn, scale)
	}
}