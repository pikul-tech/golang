package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"sync"
	"time"
)

const (
	Port = "127.0.0.1:1503"

	RegWeight   = 0
	RegStatus   = 2
	RegTare     = 3
	RegCommand  = 5
	RegDivision = 6

	StatusUnstable = 0
	StatusStable   = 1

	CmdNone  = 0
	CmdTare  = 1
	CmdZero  = 2
	CmdAdd   = 3
	CmdMinus = 4
)

type Scale struct {
	mu        sync.Mutex
	weight    uint32
	tare      uint32
	status    uint16
	division  uint16
	changedAt time.Time
}

func NewScale() *Scale {
	return &Scale{
		weight:    125,
		status:    StatusStable,
		division:  1,
		changedAt: time.Now(),
	}
}

func (s *Scale) Simulate() {
	weights := []uint32{0, 125, 540, 1250, 2350, 875, 0, 4250, 12500, 350}

	for {
		for _, weight := range weights {
			s.mu.Lock()
			s.weight = weight
			s.status = StatusUnstable
			s.changedAt = time.Now()
			s.mu.Unlock()

			log.Printf("Symulacja: %d g — niestabilna", weight)

			time.Sleep(2 * time.Second)

			s.mu.Lock()
			s.status = StatusStable
			s.mu.Unlock()

			log.Printf("Symulacja: %d g — stabilna", weight)

			time.Sleep(3 * time.Second)
		}
	}
}

func (s *Scale) Registers() [7]uint16 {
	s.mu.Lock()
	defer s.mu.Unlock()

	if time.Since(s.changedAt) >= 2*time.Second {
		s.status = StatusStable
	}

	var r [7]uint16
	r[0] = uint16(s.weight >> 16)
	r[1] = uint16(s.weight)
	r[2] = s.status
	r[3] = uint16(s.tare >> 16)
	r[4] = uint16(s.tare)
	r[5] = 0
	r[6] = s.division

	return r
}

func (s *Scale) WriteRegister(addr uint16, value uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch addr {
	case RegWeight:
		s.weight = (s.weight & 0xFFFF) | uint32(value)<<16
		s.status = StatusUnstable
		s.changedAt = time.Now()

	case RegWeight + 1:
		s.weight = (s.weight & 0xFFFF0000) | uint32(value)
		s.status = StatusUnstable
		s.changedAt = time.Now()

	case RegCommand:
		switch value {
		case CmdTare:
			s.tare = s.weight
		case CmdZero:
			s.weight = 0
			s.tare = 0
		case CmdAdd:
			s.weight += 100
			s.status = StatusUnstable
			s.changedAt = time.Now()
		case CmdMinus:
			if s.weight >= 100 {
				s.weight -= 100
			}
			s.status = StatusUnstable
			s.changedAt = time.Now()
		}
	}
}

func (s *Scale) WriteRegisters(addr uint16, values []uint16) {
	for i, v := range values {
		s.WriteRegister(addr+uint16(i), v)
	}
}

func exceptionResponse(req []byte, code byte) []byte {
	resp := make([]byte, 9)
	copy(resp[:4], req[:4])
	binary.BigEndian.PutUint16(resp[4:6], 3)
	resp[6] = req[6]
	resp[7] = req[7] | 0x80
	resp[8] = code
	return resp
}

func response(req []byte, pdu []byte) []byte {
	resp := make([]byte, 7+len(pdu))
	copy(resp[:4], req[:4])
	binary.BigEndian.PutUint16(resp[4:6], uint16(1+len(pdu)))
	resp[6] = req[6]
	copy(resp[7:], pdu)
	return resp
}

func handleRequest(req []byte, s *Scale) []byte {
	log.Printf("Odebrano zapytanie Modbus: % X", req)

	if len(req) < 8 {
		return nil
	}

	fc := req[7]
	switch fc {
	case 0x03:
		if len(req) < 12 {
			return exceptionResponse(req, 0x03)
		}

		addr := binary.BigEndian.Uint16(req[8:10])
		qty := binary.BigEndian.Uint16(req[10:12])

		if qty == 0 || qty > 125 || int(addr)+int(qty) > 7 {
			return exceptionResponse(req, 0x02)
		}

		regs := s.Registers()
		pdu := make([]byte, 2+int(qty)*2)
		pdu[0] = 0x03
		pdu[1] = byte(qty * 2)

		for i := 0; i < int(qty); i++ {
			binary.BigEndian.PutUint16(pdu[2+i*2:], regs[int(addr)+i])
		}
		return response(req, pdu)

	case 0x06:
		if len(req) < 12 {
			return exceptionResponse(req, 0x03)
		}

		addr := binary.BigEndian.Uint16(req[8:10])
		value := binary.BigEndian.Uint16(req[10:12])

		if addr >= 7 {
			return exceptionResponse(req, 0x02)
		}

		s.WriteRegister(addr, value)
		return response(req, req[7:12])

	case 0x10:
		if len(req) < 13 {
			return exceptionResponse(req, 0x03)
		}

		addr := binary.BigEndian.Uint16(req[8:10])
		qty := binary.BigEndian.Uint16(req[10:12])
		byteCount := int(req[12])

		if qty == 0 || qty > 123 || byteCount != int(qty)*2 ||
			len(req) < 13+byteCount || int(addr)+int(qty) > 7 {
			return exceptionResponse(req, 0x02)
		}

		values := make([]uint16, qty)
		for i := range values {
			values[i] = binary.BigEndian.Uint16(req[13+i*2 : 15+i*2])
		}
		s.WriteRegisters(addr, values)

		pdu := make([]byte, 5)
		pdu[0] = 0x10
		binary.BigEndian.PutUint16(pdu[1:3], addr)
		binary.BigEndian.PutUint16(pdu[3:5], qty)
		return response(req, pdu)

	default:
		return exceptionResponse(req, 0x01)
	}
}

func handleClient(conn net.Conn, scale *Scale) {
	defer conn.Close()
	log.Println("Połączono:", conn.RemoteAddr())

	for {
		header := make([]byte, 7)
		if _, err := io.ReadFull(conn, header); err != nil {
			log.Println("Błąd odczytu nagłówka:", err)
			return
		}

		length := binary.BigEndian.Uint16(header[4:6])
		if length < 2 || length > 254 {
			log.Printf("Nieprawidłowa długość ramki: %d", length)
			return
		}

		req := make([]byte, 6+int(length))
		copy(req, header)

		if _, err := io.ReadFull(conn, req[7:]); err != nil {
			log.Println("Błąd odczytu danych:", err)
			return
		}

		log.Printf("RX: % X", req)

		resp := handleRequest(req, scale)
		if len(resp) == 0 {
			log.Println("Brak odpowiedzi")
			continue
		}

		log.Printf("TX: % X", resp)

		if _, err := conn.Write(resp); err != nil {
			log.Println("Błąd wysyłania:", err)
			return
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())
	//scale := NewScale()

	scale := NewScale()
	go scale.Simulate()

	listener, err := net.Listen("tcp", Port)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("Emulator wagi Modbus TCP:", Port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Błąd połączenia:", err)
			continue
		}
		go handleClient(conn, scale)
	}
}
