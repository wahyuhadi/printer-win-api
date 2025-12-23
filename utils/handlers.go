package utils

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/sys/windows"
)

// Handler untuk endpoint GET /api/printers
// Mengembalikan daftar semua printer yang tersedia
func GetPrintersHandler(c *gin.Context) {
	// Ambil semua jenis printer (lokal, koneksi, network, shared)
	flags := PrinterEnumLocal | PrinterEnumConnections | PrinterEnumNetwork | PrinterEnumShared
	
	// Ambil daftar printer
	printers, err := EnumPrinters(flags)
	if err != nil {
		// Kalau error, kirim response error
		c.JSON(http.StatusInternalServerError, PrintersResponse{
			Success: false,
			Count:   0,
			Error:   err.Error(),
		})
		return
	}
	
	// Ubah setiap printer ke format response
	responses := make([]PrinterResponse, len(printers))
	for i, printer := range printers {
		responses[i] = ConvertPrinterToResponse(printer)
	}
	
	// Kirim response sukses dengan daftar printer
	c.JSON(http.StatusOK, PrintersResponse{
		Success:  true,
		Count:    len(responses),
		Printers: responses,
	})
}

// Handler untuk endpoint GET /api/printers/:name
// Mengembalikan informasi printer berdasarkan nama
func GetPrinterByNameHandler(c *gin.Context) {
	// Ambil nama printer dari parameter URL
	printerName := c.Param("name")
	
	// Ambil semua jenis printer
	flags := PrinterEnumLocal | PrinterEnumConnections | PrinterEnumNetwork | PrinterEnumShared
	
	// Ambil daftar printer
	printers, err := EnumPrinters(flags)
	if err != nil {
		// Kalau error, kirim response error
		c.JSON(http.StatusInternalServerError, PrintersResponse{
			Success: false,
			Count:   0,
			Error:   err.Error(),
		})
		return
	}
	
	// Cari printer yang namanya cocok
	for _, printer := range printers {
		var name string
		if printer.PPrinterName != nil {
			name = windows.UTF16PtrToString(printer.PPrinterName)
		}
		
		// Kalau ketemu, kirim response
		if name == printerName {
			response := ConvertPrinterToResponse(printer)
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"printer": response,
			})
			return
		}
	}
	
	// Kalau tidak ketemu, kirim response not found
	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   fmt.Sprintf("Printer '%s' not found", printerName),
	})
}

// Handler untuk endpoint GET /health
// Cek apakah API masih berjalan dengan baik
func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "printer-status-api",
	})
}

