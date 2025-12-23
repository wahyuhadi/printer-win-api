package utils

import (
	"golang.org/x/sys/windows"
)

// Struktur data untuk response JSON satu printer
type PrinterResponse struct {
	Name           string   `json:"name"`            // Nama printer
	ServerName     string   `json:"server_name,omitempty"`  // Nama server (opsional)
	ShareName      string   `json:"share_name,omitempty"`   // Nama share (opsional)
	Port           string   `json:"port,omitempty"`        // Port printer (opsional)
	Driver         string   `json:"driver,omitempty"`       // Nama driver (opsional)
	Location       string   `json:"location,omitempty"`    // Lokasi printer (opsional)
	Comment        string   `json:"comment,omitempty"`      // Komentar (opsional)
	Status         string   `json:"status"`                 // Status dalam bentuk string
	StatusCode     uint32   `json:"status_code"`            // Status dalam bentuk angka
	StatusFlags    []string `json:"status_flags"`          // Array flag status
	JobsInQueue    uint32   `json:"jobs_in_queue"`         // Jumlah job dalam antrian
	AveragePPM     uint32   `json:"average_ppm"`           // Rata-rata halaman per menit
	Attributes     uint32   `json:"attributes"`             // Atribut printer
	Priority       uint32   `json:"priority"`               // Prioritas
	DefaultPriority uint32  `json:"default_priority"`      // Prioritas default
}

// Struktur data untuk response JSON daftar printer
type PrintersResponse struct {
	Success  bool              `json:"success"`   // Apakah request berhasil
	Count    int               `json:"count"`      // Jumlah printer
	Printers []PrinterResponse `json:"printers,omitempty"`  // Daftar printer (opsional)
	Error    string            `json:"error,omitempty"`      // Pesan error (opsional)
}

// Ubah data printer dari Windows API ke format response JSON
func ConvertPrinterToResponse(printer PrinterInfo2) PrinterResponse {
	var printerName string
	// Ambil nama printer, kalau null pakai "Unknown"
	if printer.PPrinterName != nil {
		printerName = windows.UTF16PtrToString(printer.PPrinterName)
	} else {
		printerName = "Unknown"
	}
	
	// Buat response dengan data dasar
	response := PrinterResponse{
		Name:            printerName,
		Status:          GetPrinterStatusString(printer.Status),  // Ubah status jadi string
		StatusCode:      printer.Status,                          // Status dalam angka
		StatusFlags:     GetStatusFlags(printer.Status),          // Array flag status
		JobsInQueue:     printer.CJobs,                          // Jumlah job
		AveragePPM:      printer.AveragePPM,                      // Rata-rata PPM
		Attributes:      printer.Attributes,                      // Atribut
		Priority:        printer.Priority,                        // Prioritas
		DefaultPriority: printer.DefaultPriority,                 // Prioritas default
	}
	
	// Isi data opsional kalau ada
	if printer.PServerName != nil {
		response.ServerName = windows.UTF16PtrToString(printer.PServerName)
	}
	if printer.PShareName != nil {
		response.ShareName = windows.UTF16PtrToString(printer.PShareName)
	}
	if printer.PPortName != nil {
		response.Port = windows.UTF16PtrToString(printer.PPortName)
	}
	if printer.PDriverName != nil {
		response.Driver = windows.UTF16PtrToString(printer.PDriverName)
	}
	if printer.PLocation != nil {
		response.Location = windows.UTF16PtrToString(printer.PLocation)
	}
	if printer.PComment != nil {
		response.Comment = windows.UTF16PtrToString(printer.PComment)
	}
	
	return response
}

