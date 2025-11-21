package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"tugas-session-7/dto"
	"tugas-session-7/handler"
	"tugas-session-7/service"
)

func main() {
	// init service
	svc, err := service.NewTicketService()
	if err != nil {
		fmt.Println("gagal inisialisasi service:", err)
		return
	}

	h := handler.NewTicketHandler(svc)
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Sistem Cek Harga Tiket PT. GoBus ===")
	fmt.Print("Masukkan nama penumpang: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Masukkan tujuan (contoh: Jakarta, Bandung, Surabaya): ")
	dest, _ := reader.ReadString('\n')
	dest = strings.TrimSpace(dest)

	// create request DTO
	req := dto.NewRequest(name, dest)

	// process
	resp := h.ProcessRequest(req)

	// output
	fmt.Println(handler.FormatTicket(resp))
}
