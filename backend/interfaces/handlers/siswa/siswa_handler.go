package interfaces

import (
	"asta-karya-application/domain/models"
	handlers "asta-karya-application/interfaces/handlers"
	siswaUseCase "asta-karya-application/usecases/siswa"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
	docx "github.com/lukasjarosch/go-docx"
)

type SiswaHandler struct {
	SiswaUseCase siswaUseCase.SiswaUseCase
}

func NewSiswaHandler(uc siswaUseCase.SiswaUseCase) *SiswaHandler {
	return &SiswaHandler{
		SiswaUseCase: uc,
	}
}

func (h *SiswaHandler) GetSiswa(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
		return
	}

	idParam := r.URL.Query().Get("id")

	if idParam != "" {
		// Jika ID diberikan, panggil GetSiswaById
		id, err := strconv.Atoi(idParam)
		if err != nil {
			handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Invalid ID format", nil)
			return
		}

		siswa, err := h.SiswaUseCase.GetSiswaById(r.Context(), id)
		if err != nil {
			handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
			return
		}
		if siswa == nil {
			handlers.GeneralResponse(w, http.StatusNotFound, handlers.DataNotFound, "Siswa not found", nil)
			return
		}

		handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Siswa found", siswa)
		return
	}

	// Jika tidak ada ID, ambil semua
	siswas, err := h.SiswaUseCase.GetAllSiswa(r.Context())
	if err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
		return
	}

	handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "All siswa retrieved", siswas)
}

func (h *SiswaHandler) CreateSiswa(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
		return
	}

	var requestData models.Siswa

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, err.Error(), nil)
		return
	}

	createdTx, err := h.SiswaUseCase.CreateSiswa(r.Context(), &requestData)
	if err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
		return
	}

	handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Siswa created successfully", createdTx)
}

func (h *SiswaHandler) UpdateSiswa(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
		return
	}

	idParam := r.URL.Query().Get("id")
	if idParam == "" {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Missing siswa ID", nil)
		return
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Invalid siswa ID format", nil)
		return
	}

	// Ambil siswa dari database untuk memastikan dia ada
	existingSiswa, err := h.SiswaUseCase.GetSiswaById(r.Context(), id)
	if err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.SystemError, err.Error(), nil)
		return
	}

	if existingSiswa == nil {
		handlers.GeneralResponse(w, http.StatusNotFound, handlers.DataFound, fmt.Sprintf("Siswa with ID %d not found", id), nil)
		return
	}

	// Decode request body untuk data update
	var requestData models.Siswa
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Invalid JSON body: "+err.Error(), nil)
		return
	}

	// Set ID agar tidak berubah
	requestData.ID = id

	// Lakukan update via use case
	updatedSiswa, err := h.SiswaUseCase.UpdateSiswa(r.Context(), &requestData)
	if err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.SystemError, err.Error(), nil)
		return
	}

	handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Siswa updated successfully", updatedSiswa)
}

func (h *SiswaHandler) DeleteSiswa(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
		return
	}

	idParam := r.URL.Query().Get("id")
	if idParam == "" {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Missing siswa ID", nil)
		return
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Invalid siswa ID format", nil)
		return
	}

	err = h.SiswaUseCase.DeleteSiswa(r.Context(), id)
	if err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
		return
	}

	handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Siswa deleted successfully", nil)
}

func (h *SiswaHandler) DownloadListPdf(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
		return
	}

	siswas, err := h.SiswaUseCase.GetAllSiswa(r.Context())
	if err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
		return
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	leftMargin := 15.0
	pdf.SetMargins(leftMargin, 20, 15)
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 10, "Daftar Siswa", "0", 1, "C", false, 0, "")
	pdf.Ln(4)

	colWidths := []float64{40, 45, 70, 25}
	lineHeight := 6.0
	padding := 2.0

	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetFillColor(241, 243, 244)
	writeRow := func(texts []string, fill bool) {
		x := leftMargin
		y := pdf.GetY()
		maxLines := 1
		for i, txt := range texts {
			lines := pdf.SplitText(txt, colWidths[i]-2*padding)
			if len(lines) > maxLines {
				maxLines = len(lines)
			}
		}
		rowHeight := float64(maxLines) * lineHeight
		for i, txt := range texts {
			width := colWidths[i]
			if fill {
				pdf.SetFillColor(241, 243, 244)
				pdf.Rect(x, y, width, rowHeight, "FD")
			} else {
				pdf.Rect(x, y, width, rowHeight, "D")
			}
			lines := pdf.SplitText(txt, width-2*padding)
			textY := y + padding
			for _, line := range lines {
				pdf.SetXY(x+padding, textY)
				pdf.CellFormat(width-2*padding, lineHeight, line, "", 0, "L", false, 0, "")
				textY += lineHeight
			}
			x += width
		}
		pdf.SetXY(leftMargin, y+rowHeight)
	}

	headers := []string{"Nama", "Tempat/Tanggal Lahir", "Alamat", "No. KTP"}
	writeRow(headers, true)

	pdf.SetFont("Helvetica", "", 10)
	if len(siswas) == 0 {
		writeRow([]string{"Tidak ada data siswa", "-", "-", "-"}, false)
	} else {
		for _, siswa := range siswas {
			row := []string{
				fallbackValue(siswa.Nama),
				formatBirthInfo(siswa.TempatLahir, siswa.TanggalLahir),
				fallbackValue(siswa.AlamatKTP),
				fallbackValue(siswa.NomorNIK),
			}
			writeRow(row, false)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, "Failed to generate PDF", nil)
		return
	}

	filename := fmt.Sprintf("siswa_list_%s.pdf", time.Now().Format("20060102150405"))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("failed to write PDF response: %v", err)
	}
}

func (h *SiswaHandler) DownloadPdf(w http.ResponseWriter, r *http.Request) {
	idParam := r.URL.Query().Get("id")
	if idParam == "" {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Missing user ID", nil)
		return
	}

	documentIdParam := r.URL.Query().Get("documentId")
	if documentIdParam == "" {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Missing document ID", nil)
		return
	}

	templatedoc := ""
	if documentIdParam == "1" {
		templatedoc = "./static/template1-3.docx"
	} else if documentIdParam == "2" {
		templatedoc = "./static/template1-3[SBR].docx"
	} else if documentIdParam == "3" {
		templatedoc = "./static/template1-20.docx"
	} else if documentIdParam == "4" {
		templatedoc = "./static/template1-20[SBR].docx"
	} else if documentIdParam == "5" {
		templatedoc = "./static/template1-21.docx"
	} else if documentIdParam == "6" {
		templatedoc = "./static/template1-21[SBR].docx"
	} else if documentIdParam == "7" {
		templatedoc = "./static/template1-39.docx"
	} else {
		handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Invalid document ID", nil)
		return
	}

	id, err := strconv.Atoi(idParam)
	if err != nil {
		handlers.GeneralResponse(w, http.StatusBadRequest, "BadRequest", "Invalid user ID format", nil)
		return
	}

	tx, err := h.SiswaUseCase.GetSiswaById(r.Context(), id)
	if err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
		return
	}

	if tx == nil {
		handlers.GeneralResponse(w, http.StatusNotFound, handlers.DataNotFound, fmt.Sprintf("User with ID %d not found", id), nil)
		return
	}

	var tahun, bulan, tanggal string
	if tx.TanggalPembuatanDokumen != "" {
		t, err := time.Parse(time.RFC3339, tx.TanggalPembuatanDokumen)
		if err != nil {
			log.Println("error parsing tanggal:", err)
		} else {
			tahun = t.Format("2006") // "2025"
			bulan = t.Format("01")   // "08"
			tanggal = t.Format("02") // "03"
		}
	}

	var tahunlahir, bulanlahir, tanggallahir string
	if tx.TanggalLahir != "" {
		t, err := time.Parse(time.RFC3339, tx.TanggalLahir)
		if err != nil {
			log.Println("error parsing tanggal:", err)
		} else {
			tahunlahir = t.Format("2006") // "2025"
			bulanlahir = t.Format("01")   // "08"
			tanggallahir = t.Format("02") // "03"
		}
	}

	replaceMap := docx.PlaceholderMap{
		"name":                          tx.Nama,
		"Nama":                          tx.Nama,
		"name_katakana":                 tx.NamaKanji,
		"tanggal_pembuatan_dokumen":     tanggal,
		"bulan_pembuatan_dokumen":       bulan,
		"tahun_pembuatan_dokumen":       tahun,
		"tgl_lengkap_pembuatan_dokumen": fmt.Sprintf("%s-%s-%s", tanggal, bulan, tahun), // 03-08-2025
		"jenis_kerjaan_kanji":           tx.JenisKerjaKanji,
		"jenis_kerjaan":                 tx.JenisKerja,
		"nama_perusahaan_kanji":         tx.NamaPerusahaanKanji,
		"nama_perusahaan":               tx.NamaPerusahaan,
		"nama_asosiasi_kanji":           tx.NamaAsosiasiPenerimaKanji,
		"nama_asosiasi":                 tx.NamaAsosiasiPenerima,
		"tanggal_lahir":                 tanggallahir,
		"bulan_lahir":                   bulanlahir,
		"tahun_lahir":                   tahunlahir,
		"alamat":                        tx.AlamatKTP,
		"SD":                            tx.PendidikanSD,
		"SMP":                           tx.PendidikanSMP,
		"SMA":                           tx.PendidikanSMA,
		"Kuliah":                        tx.PendidikanKuliah,
		"MulaiSD":                       tx.TanggalMulaiSD,
		"MulaiSMP":                      tx.TanggalMulaiSMP,
		"MulaiSMA":                      tx.TanggalMulaiSMA,
		"MulaiKuliah":                   tx.TanggalMulaiKuliah,
		"LulusSD":                       tx.TanggalAkhirSD,
		"LulusSMP":                      tx.TanggalAkhirSMP,
		"LulusSMA":                      tx.TanggalAkhirSMA,
		"LulusKuliah":                   tx.TanggalAkhirKuliah,
		"TanggalMulaiKerja1":            tx.TanggalMulaiKerja1,
		"TanggalMulaiKerja2":            tx.TanggalMulaiKerja2,
		"TanggalMulaiKerja3":            tx.TanggalMulaiKerja3,
		"TanggalMulaiKerja4":            tx.TanggalMulaiKerja4,
		"TanggalAkhirKerja1":            tx.TanggalAkhirKerja1,
		"TanggalAkhirKerja2":            tx.TanggalAkhirKerja2,
		"TanggalAkhirKerja3":            tx.TanggalAkhirKerja3,
		"TanggalAkhirKerja4":            tx.TanggalAkhirKerja4,
		"NamaPerusahaan1":               tx.NamaPerusahaan1,
		"NamaPerusahaan2":               tx.NamaPerusahaan2,
		"NamaPerusahaan3":               tx.NamaPerusahaan3,
		"NamaPerusahaan4":               tx.NamaPerusahaan4,
		"JenisPekerjaan1":               tx.JenisPekerjaan1,
		"JenisPekerjaan2":               tx.JenisPekerjaan2,
		"JenisPekerjaan3":               tx.JenisPekerjaan3,
		"JenisPekerjaan4":               tx.JenisPekerjaan4,
		"usia":                          tx.Usia,
	}

	// read and parse the template docx
	doc, err := docx.Open(templatedoc)
	if err != nil {
		panic(err)
	}

	// replace the keys with values from replaceMap
	err = doc.ReplaceAll(replaceMap)
	if err != nil {
		panic(err)
	}

	// Write the modified docx to an in-memory buffer instead of a file
	var docxBuf bytes.Buffer
	if err := doc.Write(&docxBuf); err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, "Failed to write DOCX to buffer", nil)
		return
	}

	t := time.Now()
	filename := strings.ReplaceAll(tx.Nama, " ", "_") + "_" + documentIdParam + "_" + t.Format("20060102150405")

	// write out a new file
	err = doc.WriteToFile("./static/result/" + filename + ".docx")
	if err != nil {
		panic(err)
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename="+filename+".pdf")

	// Convert the docx file to PDF using an external tool like LibreOffice (must be installed on the server)
	cmd := exec.Command("soffice", "--headless", "--convert-to", "pdf", "--outdir", "./static/result", "./static/result/"+filename+".docx")
	if err := cmd.Run(); err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, "Failed to convert DOCX to PDF", nil)
		return
	}

	pdfFile, err := os.Open("./static/result/" + filename + ".pdf")
	if err != nil {
		handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, "Failed to open PDF file", nil)
		return
	}
	defer pdfFile.Close()

	http.ServeContent(w, r, filename+".pdf", time.Now(), pdfFile)
}

func fallbackValue(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "-"
	}
	return trimmed
}

func formatBirthInfo(place, date string) string {
	formattedDate := formatDateString(date)
	trimmedPlace := strings.TrimSpace(place)
	switch {
	case trimmedPlace == "" && formattedDate == "":
		return "-"
	case trimmedPlace == "":
		return formattedDate
	case formattedDate == "":
		return trimmedPlace
	default:
		return fmt.Sprintf("%s / %s", trimmedPlace, formattedDate)
	}
}

func formatDateString(input string) string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return ""
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return parsed.Format("02-01-2006")
		}
	}
	return trimmed
}
