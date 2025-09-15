package interfaces

import (
    "asta-karya-application/domain/models"
    handlers "asta-karya-application/interfaces/handlers"
    fcUseCase "asta-karya-application/usecases/familycard"
    "encoding/json"
    "net/http"
    "path"
    "strconv"
    "strings"
    "time"
)

type FamilyCardHandler struct {
    UseCase fcUseCase.FamilyCardUseCase
}

func NewFamilyCardHandler(uc fcUseCase.FamilyCardUseCase) *FamilyCardHandler {
    return &FamilyCardHandler{UseCase: uc}
}

func validateFamilyCardPayload(fc *models.FamilyCard) (errs []string) {
    // Required: creation date (YYYY-MM-DD), kk_number, family_head_name
    if strings.TrimSpace(fc.TanggalPembuatanKK) == "" {
        errs = append(errs, "creation_date is required")
    } else {
        if _, err := time.Parse("2006-01-02", fc.TanggalPembuatanKK); err != nil {
            errs = append(errs, "creation_date must be YYYY-MM-DD")
        }
    }
    if strings.TrimSpace(fc.NomorKK) == "" {
        errs = append(errs, "kk_number is required")
    }
    if strings.TrimSpace(fc.NamaKepalaKeluarga) == "" {
        errs = append(errs, "family_head_name is required")
    }
    // Optional: address etc. no strict validations
    // Members validation (minimal: full_name if provided row)
    for i := range fc.Anggota {
        m := fc.Anggota[i]
        if strings.TrimSpace(m.NamaLengkap) == "" {
            errs = append(errs, "member["+strconv.Itoa(i)+"].full_name is required")
        }
        if m.TanggalLahir != "" {
            if _, err := time.Parse("2006-01-02", m.TanggalLahir); err != nil {
                errs = append(errs, "member["+strconv.Itoa(i)+"].birth_date must be YYYY-MM-DD")
            }
        }
        if strings.TrimSpace(m.JenisKelamin) != "" {
            g := strings.ToLower(strings.TrimSpace(m.JenisKelamin))
            if g != "male" && g != "female" {
                errs = append(errs, "member["+strconv.Itoa(i)+"].gender must be 'Male' or 'Female'")
            }
        }
    }
    return
}

// Handle list (GET) and create (POST) on /api/family-card
func (h *FamilyCardHandler) FamilyCardCollection(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        page, _ := strconv.Atoi(r.URL.Query().Get("page"))
        perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
        search := r.URL.Query().Get("search")
        orderBy := r.URL.Query().Get("order_by")
        orderDir := r.URL.Query().Get("order_dir")

        rows, total, err := h.UseCase.List(r.Context(), search, orderBy, orderDir, page, perPage)
        if err != nil {
            handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
            return
        }
        // Wrap as expected by frontend: { data: [...], total: N }
        resp := map[string]interface{}{
            "data":  rows,
            "total": total,
        }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Family cards retrieved", resp)
        return

    case http.MethodPost:
        var req models.FamilyCard
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, err.Error(), nil)
            return
        }
        if verrs := validateFamilyCardPayload(&req); len(verrs) > 0 {
            handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Validation error", map[string]any{"errors": verrs})
            return
        }
        if exists, err := h.UseCase.ExistsByKKNumber(r.Context(), req.NomorKK, 0); err != nil {
            handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
            return
        } else if exists {
            handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "kk_number already exists", nil)
            return
        }
        created, err := h.UseCase.Create(r.Context(), &req)
        if err != nil {
            handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
            return
        }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Family card created", created)
        return
    default:
        handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
        return
    }
}

// Handle get/update/delete by id on /api/family-card/{id}
func (h *FamilyCardHandler) FamilyCardResource(w http.ResponseWriter, r *http.Request) {
    // Extract id from path suffix
    idStr := path.Base(r.URL.Path)
    id, err := strconv.Atoi(idStr)
    if err != nil || id <= 0 {
        handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Invalid ID", nil)
        return
    }

    switch r.Method {
    case http.MethodGet:
        item, err := h.UseCase.GetByID(r.Context(), id)
        if err != nil {
            handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
            return
        }
        if item == nil {
            handlers.GeneralResponse(w, http.StatusNotFound, handlers.DataNotFound, "Not found", nil)
            return
        }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Family card found", item)
        return
    case http.MethodPut:
        var req models.FamilyCard
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, err.Error(), nil)
            return
        }
        req.ID = id
        if verrs := validateFamilyCardPayload(&req); len(verrs) > 0 {
            handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Validation error", map[string]any{"errors": verrs})
            return
        }
        if exists, err := h.UseCase.ExistsByKKNumber(r.Context(), req.NomorKK, id); err != nil {
            handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
            return
        } else if exists {
            handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "kk_number already exists", nil)
            return
        }
        updated, err := h.UseCase.Update(r.Context(), &req)
        if err != nil {
            handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
            return
        }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Family card updated", updated)
        return
    case http.MethodDelete:
        if err := h.UseCase.Delete(r.Context(), id); err != nil {
            handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil)
            return
        }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Family card deleted", nil)
        return
    default:
        handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
        return
    }
}
