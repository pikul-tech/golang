package main

import (
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

func decodePrinterStatus(response []byte) string {
	if len(response) < 8 {
		return "Nieprawidłowa odpowiedź"
	}

	if response[0] != 0x02 || response[5] != 0x03 {
		return "Nieprawidłowa ramka statusowa"
	}

	message := map[byte]string{
		0x40: "READY",
		0x60: "PAUSE",
		0x42: "BACKING LABEL",
		0x43: "CUTTING",
		0x45: "PRINTER ERROR",
		0x46: "FORM FEED",
		0x4B: "WAITING FOR PRINT KEY",
		0x4C: "WAITING FOR LABEL",
		0x50: "PRINTING",
		0x57: "IMAGING",
	}

	warning := map[byte]string{
		0x40: "OK",
		0x41: "PAPER LOW",
		0x42: "RIBBON LOW",
		0x48: "RECEIVE BUFFER FULL",
	}

	error3 := map[byte]string{
		0x40: "OK",
		0x41: "PRINT HEAD OVERHEAT",
		0x42: "STEPPING MOTOR OVERHEAT",
		0x44: "PRINT HEAD ERROR",
		0x48: "CUTTER JAM",
		0x50: "INSUFFICIENT MEMORY",
	}

	error4 := map[byte]string{
		0x40: "OK",
		0x41: "PAPER EMPTY",
		0x42: "PAPER JAM",
		0x44: "RIBBON EMPTY",
		0x48: "RIBBON JAM",
		0x60: "PRINT HEAD OPEN",
	}

	return fmt.Sprintf(
		"STATUS: %s | WARNING: %s | ERROR: %s | ERROR2: %s",
		getStatus(message, response[1]),
		getStatus(warning, response[2]),
		getStatus(error3, response[3]),
		getStatus(error4, response[4]),
	)

}

func decodePrinterStatusHex(value byte) string {
	statuses := map[byte]string{
		0x00: "NORMAL",
		0x01: "HEAD OPENED",
		0x02: "PAPER JAM",
		0x03: "PAPER JAM + HEAD OPENED",
		0x04: "OUT OF PAPER",
		0x05: "OUT OF PAPER + HEAD OPENED",
		0x08: "OUT OF RIBBON",
		0x09: "OUT OF RIBBON + HEAD OPENED",
		0x0A: "OUT OF RIBBON + PAPER JAM",
		0x0B: "OUT OF RIBBON + PAPER JAM + HEAD OPENED",
		0x0C: "OUT OF RIBBON + OUT OF PAPER",
		0x0D: "OUT OF RIBBON + OUT OF PAPER + HEAD OPENED",
		0x10: "PAUSE",
		0x20: "PRINTING",
		0x80: "OTHER ERROR",
	}
	if status, ok := statuses[value]; ok {
		return status
	}

	return fmt.Sprintf("UNKNOWN STATUS (0x%02X)", value)

}

func getStatus(statusMap map[byte]string, value byte) string {
	if text, ok := statusMap[value]; ok {
		return text
	}
	return fmt.Sprintf("UNKNOWN (0x%02X)", value)
}

func printerStatus(address string) (string, error) {
	conn, err := net.DialTimeout("tcp", address, 1*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(1 * time.Second))

	// TSPL - zapytanie o status
	_, err = conn.Write([]byte{0x1B, 0x21, 0x53, 0x0D, 0x0A})
	if err != nil {
		return "", err
	}

	buffer := make([]byte, 256)

	n, err := conn.Read(buffer)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("% X", buffer[:n]), nil
}
func printerStatusBeforePrint(address string) (int, error) {
	conn, err := net.DialTimeout("tcp", address, 1*time.Second)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(1 * time.Second))

	_, err = conn.Write([]byte{0x1B, 0x21, 0x3F})
	if err != nil {
		return 0, err
	}

	buffer := make([]byte, 256)

	n, err := conn.Read(buffer)
	if err != nil {
		return 0, err
	}

	if n < 1 {
		return 0, fmt.Errorf("pusta odpowiedź drukarki")
	}

	res := int(buffer[0])

	fmt.Printf("HEX: % X | STATUS: %s\n", buffer[:n], decodePrinterStatusHex(byte(res)))

	return res, nil

}

func main() {
	address := "192.168.20.158:9100"

	data, err := os.ReadFile(`d:\golang\EmulatorDrukarkEtykiet\Przydatne.tspl`)
	if err != nil {
		fmt.Println("Błąd odczytu pliku:", err)
		return
	}
	res, err := printerStatusBeforePrint(address)
	if res != 0 {

		return
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup

	// Monitorowanie drukarki
	wg.Add(1)

	go func() {
		defer wg.Done()

		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		fmt.Println("Uruchomiono monitorowanie drukarki")

		for {
			select {
			case <-stop:
				fmt.Println("Zakończono monitorowanie")
				return

			case <-ticker.C:
				status, err := printerStatus(address)

				if err != nil {
					fmt.Println("Błąd statusu:", err)
					continue
				}

				//fmt.Printf("[%s] Status: %s\n",	time.Now().Format("15:04:05.000"),	status)
				fmt.Printf("[%s] %s\n", time.Now().Format("15:04:05.000"), decodePrinterStatus([]byte(status)))
			}
		}
	}()

	// Wysyłanie wydruku
	start := time.Now()

	fmt.Println("Wysyłanie danych do drukarki...")

	response, err := socketSend(address, data)

	fmt.Printf("Czas wysyłki: %v\n", time.Since(start))

	if err != nil {
		fmt.Println("Błąd wydruku:", err)
	}
	if response != nil {
		fmt.Println("Odpowiedź:", response)
	}
	// Zatrzymanie monitorowania
	close(stop)
	wg.Wait()

	fmt.Println("Koniec programu")
}
