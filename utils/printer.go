package utils

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Load library Windows untuk akses printer
var (
	winspool = windows.NewLazySystemDLL("winspool.drv")
	
	// Fungsi Windows API untuk mengambil daftar printer
	enumPrintersW = winspool.NewProc("EnumPrintersW")
)

// Konstanta untuk jenis printer yang akan diambil
const (
	PrinterEnumLocal     = 0x00000002  // Printer lokal
	PrinterEnumConnections = 0x00000004  // Printer yang sudah dikoneksi
	PrinterEnumName      = 0x00000008  // Printer berdasarkan nama
	PrinterEnumShared    = 0x00000020  // Printer yang di-share
	PrinterEnumNetwork   = 0x00000040  // Printer di jaringan
	
	PrinterInfo2 = 2  // Level informasi printer yang diambil
	
	// Konstanta status printer
	PrinterStatusPaused            = 0x00000001  // Printer di-pause
	PrinterStatusError             = 0x00000002  // Ada error
	PrinterStatusPendingDeletion  = 0x00000004  // Sedang dihapus
	PrinterStatusPaperJam         = 0x00000008  // Kertas macet
	PrinterStatusPaperOut         = 0x00000010  // Kertas habis
	PrinterStatusManualFeed       = 0x00000020  // Manual feed
	PrinterStatusPaperProblem    = 0x00000040  // Masalah kertas
	PrinterStatusOffline          = 0x00000080  // Printer offline
	PrinterStatusIOActive        = 0x00000100  // Sedang aktif I/O
	PrinterStatusBusy             = 0x00000200  // Sedang sibuk
	PrinterStatusPrinting         = 0x00000400  // Sedang print
	PrinterStatusOutputBinFull  = 0x00000800  // Output bin penuh
	PrinterStatusNotAvailable    = 0x00001000  // Tidak tersedia
	PrinterStatusWaiting          = 0x00002000  // Menunggu
	PrinterStatusProcessing       = 0x00004000  // Sedang proses
	PrinterStatusInitializing     = 0x00008000  // Sedang inisialisasi
	PrinterStatusWarmingUp       = 0x00010000  // Sedang pemanasan
	PrinterStatusTonerLow        = 0x00020000  // Toner hampir habis
	PrinterStatusNoToner         = 0x00040000  // Toner habis
	PrinterStatusPagePunt        = 0x00080000  // Page punt
	PrinterStatusUserIntervention = 0x00100000  // Perlu intervensi user
	PrinterStatusOutOfMemory    = 0x00200000  // Kehabisan memory
	PrinterStatusDoorOpen        = 0x00400000  // Pintu terbuka
	PrinterStatusServerUnknown   = 0x00800000  // Server tidak dikenal
	PrinterStatusPowerSave       = 0x01000000  // Mode hemat daya
)

// Struktur data informasi printer dari Windows API
type PrinterInfo2 struct {
	PServerName    *uint16  // Nama server
	PPrinterName   *uint16  // Nama printer
	PShareName     *uint16  // Nama share
	PPortName      *uint16  // Nama port
	PDriverName    *uint16  // Nama driver
	PComment       *uint16  // Komentar
	PLocation      *uint16  // Lokasi
	PDevMode       uintptr  // Device mode
	PSepFile       *uint16  // Separator file
	PPrintProcessor *uint16  // Print processor
	PDatatype      *uint16  // Tipe data
	PParameters    *uint16  // Parameter
	PSecurityDescriptor uintptr  // Security descriptor
	Attributes     uint32  // Atribut printer
	Priority       uint32  // Prioritas
	DefaultPriority uint32  // Prioritas default
	StartTime      uint32  // Waktu mulai
	UntilTime      uint32  // Waktu sampai
	Status         uint32  // Status printer
	CJobs          uint32  // Jumlah job dalam antrian
	AveragePPM     uint32  // Rata-rata halaman per menit
}

// Cari akhir string di dalam buffer
// String di Windows menggunakan UTF-16 (2 byte per karakter)
func FindStringEnd(buffer []byte, offset uintptr) uintptr {
	// Loop setiap 2 byte (karena UTF-16)
	for i := offset; i < uintptr(len(buffer))-1; i += 2 {
		// Jika menemukan null terminator (00 00), berarti akhir string
		if buffer[i] == 0 && buffer[i+1] == 0 {
			return i + 2
		}
	}
	return uintptr(len(buffer))
}

// Cari posisi struktur printer berikutnya di dalam buffer
// Struktur printer punya panjang variabel karena string disimpan inline
func FindNextStruct(buffer []byte, currentPtr uintptr, bufferBase uintptr) uintptr {
	info := (*PrinterInfo2)(unsafe.Pointer(currentPtr))
	maxEnd := currentPtr + unsafe.Sizeof(PrinterInfo2{})
	
	// Cek semua pointer string untuk cari yang paling jauh
	stringPointers := []*uint16{
		info.PServerName,
		info.PPrinterName,
		info.PShareName,
		info.PPortName,
		info.PDriverName,
		info.PComment,
		info.PLocation,
		info.PSepFile,
		info.PPrintProcessor,
		info.PDatatype,
		info.PParameters,
	}
	
	// Cari akhir string yang paling jauh
	for _, strPtr := range stringPointers {
		if strPtr != nil {
			offset := uintptr(unsafe.Pointer(strPtr)) - bufferBase
			if offset < uintptr(len(buffer)) {
				end := FindStringEnd(buffer, offset)
				if end > maxEnd {
					maxEnd = end
				}
			}
		}
	}
	
	// Align ke batas 8-byte (standar Windows)
	maxEnd = (maxEnd + 7) &^ 7
	return maxEnd
}

// Ambil daftar semua printer yang tersedia
func EnumPrinters(flags uint32) ([]PrinterInfo2, error) {
	var needed, returned uint32
	
	// Panggil pertama kali untuk cari tahu ukuran buffer yang dibutuhkan
	ret, _, _ := enumPrintersW.Call(
		uintptr(flags),
		0,
		uintptr(PrinterInfo2),
		0,
		0,
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)
	
	if ret == 0 && needed == 0 {
		return nil, fmt.Errorf("failed to enumerate printers")
	}
	
	// Buat buffer dengan ukuran yang tepat
	buffer := make([]byte, needed)
	
	// Panggil kedua kali untuk ambil data printer sebenarnya
	ret, _, _ = enumPrintersW.Call(
		uintptr(flags),
		0,
		uintptr(PrinterInfo2),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(needed),
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)
	
	if ret == 0 {
		return nil, fmt.Errorf("failed to enumerate printers: error code %d", windows.GetLastError())
	}
	
	// Parse hasil dari buffer
	printers := make([]PrinterInfo2, returned)
	bufferBase := uintptr(unsafe.Pointer(&buffer[0]))
	ptr := bufferBase
	
	// Loop setiap printer di buffer
	for i := uint32(0); i < returned; i++ {
		if ptr >= bufferBase+uintptr(needed) {
			break
		}
		
		info := (*PrinterInfo2)(unsafe.Pointer(ptr))
		printers[i] = *info
		
		// Cari struktur printer berikutnya
		ptr = FindNextStruct(buffer, ptr, bufferBase)
	}
	
	return printers, nil
}

// Ubah status printer (angka) jadi string yang mudah dibaca
func GetPrinterStatusString(status uint32) string {
	var statuses []string
	
	// Jika status 0, berarti printer siap
	if status == 0 {
		return "READY"
	}
	
	if status&PrinterStatusPaused != 0 {
		statuses = append(statuses, "PAUSED")
	}
	if status&PrinterStatusError != 0 {
		statuses = append(statuses, "ERROR")
	}
	if status&PrinterStatusPendingDeletion != 0 {
		statuses = append(statuses, "PENDING_DELETION")
	}
	if status&PrinterStatusPaperJam != 0 {
		statuses = append(statuses, "PAPER_JAM")
	}
	if status&PrinterStatusPaperOut != 0 {
		statuses = append(statuses, "PAPER_OUT")
	}
	if status&PrinterStatusManualFeed != 0 {
		statuses = append(statuses, "MANUAL_FEED")
	}
	if status&PrinterStatusPaperProblem != 0 {
		statuses = append(statuses, "PAPER_PROBLEM")
	}
	if status&PrinterStatusOffline != 0 {
		statuses = append(statuses, "OFFLINE")
	}
	if status&PrinterStatusIOActive != 0 {
		statuses = append(statuses, "IO_ACTIVE")
	}
	if status&PrinterStatusBusy != 0 {
		statuses = append(statuses, "BUSY")
	}
	if status&PrinterStatusPrinting != 0 {
		statuses = append(statuses, "PRINTING")
	}
	if status&PrinterStatusOutputBinFull != 0 {
		statuses = append(statuses, "OUTPUT_BIN_FULL")
	}
	if status&PrinterStatusNotAvailable != 0 {
		statuses = append(statuses, "NOT_AVAILABLE")
	}
	if status&PrinterStatusWaiting != 0 {
		statuses = append(statuses, "WAITING")
	}
	if status&PrinterStatusProcessing != 0 {
		statuses = append(statuses, "PROCESSING")
	}
	if status&PrinterStatusInitializing != 0 {
		statuses = append(statuses, "INITIALIZING")
	}
	if status&PrinterStatusWarmingUp != 0 {
		statuses = append(statuses, "WARMING_UP")
	}
	if status&PrinterStatusTonerLow != 0 {
		statuses = append(statuses, "TONER_LOW")
	}
	if status&PrinterStatusNoToner != 0 {
		statuses = append(statuses, "NO_TONER")
	}
	if status&PrinterStatusPagePunt != 0 {
		statuses = append(statuses, "PAGE_PUNT")
	}
	if status&PrinterStatusUserIntervention != 0 {
		statuses = append(statuses, "USER_INTERVENTION")
	}
	if status&PrinterStatusOutOfMemory != 0 {
		statuses = append(statuses, "OUT_OF_MEMORY")
	}
	if status&PrinterStatusDoorOpen != 0 {
		statuses = append(statuses, "DOOR_OPEN")
	}
	if status&PrinterStatusServerUnknown != 0 {
		statuses = append(statuses, "SERVER_UNKNOWN")
	}
	if status&PrinterStatusPowerSave != 0 {
		statuses = append(statuses, "POWER_SAVE")
	}
	
	// Jika tidak ada status yang cocok, tampilkan unknown
	if len(statuses) == 0 {
		return fmt.Sprintf("UNKNOWN (0x%08X)", status)
	}
	
	// Gabungkan semua status dengan koma
	result := ""
	for i, s := range statuses {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}

// Ambil semua flag status printer dalam bentuk array string
func GetStatusFlags(status uint32) []string {
	var flags []string
	
	// Jika status 0, berarti siap
	if status == 0 {
		return []string{"READY"}
	}
	
	if status&PrinterStatusPaused != 0 {
		flags = append(flags, "PAUSED")
	}
	if status&PrinterStatusError != 0 {
		flags = append(flags, "ERROR")
	}
	if status&PrinterStatusPendingDeletion != 0 {
		flags = append(flags, "PENDING_DELETION")
	}
	if status&PrinterStatusPaperJam != 0 {
		flags = append(flags, "PAPER_JAM")
	}
	if status&PrinterStatusPaperOut != 0 {
		flags = append(flags, "PAPER_OUT")
	}
	if status&PrinterStatusManualFeed != 0 {
		flags = append(flags, "MANUAL_FEED")
	}
	if status&PrinterStatusPaperProblem != 0 {
		flags = append(flags, "PAPER_PROBLEM")
	}
	if status&PrinterStatusOffline != 0 {
		flags = append(flags, "OFFLINE")
	}
	if status&PrinterStatusIOActive != 0 {
		flags = append(flags, "IO_ACTIVE")
	}
	if status&PrinterStatusBusy != 0 {
		flags = append(flags, "BUSY")
	}
	if status&PrinterStatusPrinting != 0 {
		flags = append(flags, "PRINTING")
	}
	if status&PrinterStatusOutputBinFull != 0 {
		flags = append(flags, "OUTPUT_BIN_FULL")
	}
	if status&PrinterStatusNotAvailable != 0 {
		flags = append(flags, "NOT_AVAILABLE")
	}
	if status&PrinterStatusWaiting != 0 {
		flags = append(flags, "WAITING")
	}
	if status&PrinterStatusProcessing != 0 {
		flags = append(flags, "PROCESSING")
	}
	if status&PrinterStatusInitializing != 0 {
		flags = append(flags, "INITIALIZING")
	}
	if status&PrinterStatusWarmingUp != 0 {
		flags = append(flags, "WARMING_UP")
	}
	if status&PrinterStatusTonerLow != 0 {
		flags = append(flags, "TONER_LOW")
	}
	if status&PrinterStatusNoToner != 0 {
		flags = append(flags, "NO_TONER")
	}
	if status&PrinterStatusPagePunt != 0 {
		flags = append(flags, "PAGE_PUNT")
	}
	if status&PrinterStatusUserIntervention != 0 {
		flags = append(flags, "USER_INTERVENTION")
	}
	if status&PrinterStatusOutOfMemory != 0 {
		flags = append(flags, "OUT_OF_MEMORY")
	}
	if status&PrinterStatusDoorOpen != 0 {
		flags = append(flags, "DOOR_OPEN")
	}
	if status&PrinterStatusServerUnknown != 0 {
		flags = append(flags, "SERVER_UNKNOWN")
	}
	if status&PrinterStatusPowerSave != 0 {
		flags = append(flags, "POWER_SAVE")
	}
	
	if len(flags) == 0 {
		flags = append(flags, fmt.Sprintf("UNKNOWN (0x%08X)", status))
	}
	
	return flags
}

