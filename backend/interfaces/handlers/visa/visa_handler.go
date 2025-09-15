package interfaces

import (
    "asta-karya-application/domain/models"
    handlers "asta-karya-application/interfaces/handlers"
    visaUC "asta-karya-application/usecases/visa"
    "encoding/json"
    "net/http"
    "path"
    "strconv"
    "strings"
    "time"
)

type VisaHandler struct{ UseCase visaUC.VisaApplicationUseCase }

func NewVisaHandler(uc visaUC.VisaApplicationUseCase) *VisaHandler { return &VisaHandler{UseCase: uc} }

func validateVisa(v *models.VisaApplication) (errs []string) {
    if strings.TrimSpace(v.FirstName) == "" { errs = append(errs, "first_name is required") }
    if strings.TrimSpace(v.LastName) == "" { errs = append(errs, "last_name is required") }
    if strings.TrimSpace(v.BirthDate) == "" { errs = append(errs, "birth_date is required") } else if _, e := time.Parse("2006-01-02", v.BirthDate); e != nil { errs = append(errs, "birth_date must be YYYY-MM-DD") }
    if g := strings.ToLower(strings.TrimSpace(v.Gender)); g != "male" && g != "female" { errs = append(errs, "gender must be 'Male' or 'Female'") }
    if strings.TrimSpace(v.Citizenship) == "" { errs = append(errs, "citizenship is required") }
    if strings.TrimSpace(v.PassportNumber) == "" { errs = append(errs, "passport_number is required") }
    // optional date validations
    ds := []struct{ name, val string }{
        {"passport_issue_date", v.PassportIssueDate}, {"passport_expiry_date", v.PassportExpiryDate}, {"arrival_date", v.ArrivalDate},
    }
    for _, d := range ds { if strings.TrimSpace(d.val) != "" { if _, e := time.Parse("2006-01-02", d.val); e != nil { errs = append(errs, d.name+" must be YYYY-MM-DD") } } }
    return
}

func (h *VisaHandler) VisaCollection(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        page, _ := strconv.Atoi(r.URL.Query().Get("page"))
        perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
        search := r.URL.Query().Get("search")
        orderBy := r.URL.Query().Get("order_by")
        orderDir := r.URL.Query().Get("order_dir")
        rows, total, err := h.UseCase.List(r.Context(), search, orderBy, orderDir, page, perPage)
        if err != nil { handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil); return }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Visa applications retrieved", map[string]any{"data": rows, "total": total})
    case http.MethodPost:
        var req models.VisaApplication
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil { handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, err.Error(), nil); return }
        if verrs := validateVisa(&req); len(verrs) > 0 { handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Validation error", map[string]any{"errors": verrs}); return }
        if exists, err := h.UseCase.ExistsByPassport(r.Context(), req.PassportNumber, 0); err != nil { handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil); return } else if exists {
            handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "passport_number already exists", nil); return }
        created, err := h.UseCase.Create(r.Context(), &req)
        if err != nil { handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil); return }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Visa application created", created)
    default:
        handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
    }
}

func (h *VisaHandler) VisaResource(w http.ResponseWriter, r *http.Request) {
    idStr := path.Base(r.URL.Path)
    id, err := strconv.Atoi(idStr)
    if err != nil || id <= 0 { handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Invalid ID", nil); return }
    switch r.Method {
    case http.MethodGet:
        item, err := h.UseCase.GetByID(r.Context(), id)
        if err != nil { handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil); return }
        if item == nil { handlers.GeneralResponse(w, http.StatusNotFound, handlers.DataNotFound, "Not found", nil); return }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Visa application found", item)
    case http.MethodPut:
        var req models.VisaApplication
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil { handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, err.Error(), nil); return }
        req.ID = id
        if verrs := validateVisa(&req); len(verrs) > 0 { handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "Validation error", map[string]any{"errors": verrs}); return }
        if exists, err := h.UseCase.ExistsByPassport(r.Context(), req.PassportNumber, id); err != nil { handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil); return } else if exists {
            handlers.GeneralResponse(w, http.StatusBadRequest, handlers.BadRequest, "passport_number already exists", nil); return }
        updated, err := h.UseCase.Update(r.Context(), &req)
        if err != nil { handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil); return }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Visa application updated", updated)
    case http.MethodDelete:
        if err := h.UseCase.Delete(r.Context(), id); err != nil { handlers.GeneralResponse(w, http.StatusInternalServerError, handlers.ServerError, err.Error(), nil); return }
        handlers.GeneralResponse(w, http.StatusOK, handlers.Success, "Visa application deleted", nil)
    default:
        handlers.GeneralResponse(w, http.StatusMethodNotAllowed, handlers.BadRequest, "Invalid method", nil)
    }
}

