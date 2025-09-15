package infrastructure

import (
    "asta-karya-application/domain/models"
    "asta-karya-application/domain/repositories"
    "context"
    "database/sql"
    "fmt"
    "strings"
    "time"
)

type sqlVisaRepo struct{ DB *sql.DB }

func NewSQLVisaRepo(db *sql.DB) repositories.VisaApplicationRepository { return &sqlVisaRepo{DB: db} }

func (r *sqlVisaRepo) GetByID(ctx context.Context, id int) (*models.VisaApplication, error) {
    q := `SELECT id, ISNULL(photo_url,''), first_name, last_name, birth_date, ISNULL(birth_place,''), ISNULL(gender,''),
        ISNULL(marital_status,''), citizenship, ISNULL(nik,''), ISNULL(passport_type,''), passport_number,
        ISNULL(passport_issue_place,''), ISNULL(passport_issue_office,''), passport_issue_date, passport_expiry_date,
        ISNULL(purpose_to_japan,''), ISNULL(stay_duration,''), arrival_date, ISNULL(destination_airport,''), ISNULL(airline_name,''),
        ISNULL(stay_address_japan,''), ISNULL(kumiai_name,''), ISNULL(kumiai_phone,''), ISNULL(kumiai_address,''),
        ISNULL(ktp_address,''), ISNULL(phone,''), ISNULL(email,''), ISNULL(lpk_name,''), ISNULL(lpk_phone,''), ISNULL(lpk_address,''), created_at
        FROM visa_applications WHERE id=@id`
    row := r.DB.QueryRowContext(ctx, q, sql.Named("id", id))
    var va models.VisaApplication
    var bd, pid, ped, arr sql.NullTime
    if err := row.Scan(
        &va.ID, &va.PhotoURL, &va.FirstName, &va.LastName, &bd, &va.BirthPlace, &va.Gender,
        &va.MaritalStatus, &va.Citizenship, &va.NIK, &va.PassportType, &va.PassportNumber,
        &va.PassportIssuePlace, &va.PassportIssueOffice, &pid, &ped,
        &va.PurposeToJapan, &va.StayDuration, &arr, &va.DestinationAirport, &va.AirlineName,
        &va.StayAddressJapan, &va.KumiaiName, &va.KumiaiPhone, &va.KumiaiAddress,
        &va.KTPAddress, &va.Phone, &va.Email, &va.LPKName, &va.LPKPhone, &va.LPKAddress, &va.CreatedAt,
    ); err != nil { return nil, err }
    if bd.Valid { va.BirthDate = bd.Time.Format("2006-01-02") }
    if pid.Valid { va.PassportIssueDate = pid.Time.Format("2006-01-02") }
    if ped.Valid { va.PassportExpiryDate = ped.Time.Format("2006-01-02") }
    if arr.Valid { va.ArrivalDate = arr.Time.Format("2006-01-02") }
    return &va, nil
}

func (r *sqlVisaRepo) List(ctx context.Context, search, orderBy, orderDir string, page, perPage int) ([]*models.VisaApplication, int, error) {
    allowed := map[string]string{"created_at": "created_at", "last_name": "last_name"}
    col := allowed[orderBy]
    if col == "" { col = "created_at" }
    dir := strings.ToUpper(orderDir); if dir != "ASC" && dir != "DESC" { dir = "DESC" }
    where := ""
    var args []any
    if s := strings.TrimSpace(search); s != "" {
        where = "WHERE passport_number LIKE @kw OR first_name LIKE @kw OR last_name LIKE @kw"
        args = append(args, sql.Named("kw", "%"+s+"%"))
    }
    var total int
    cq := fmt.Sprintf("SELECT COUNT(1) FROM visa_applications %s", where)
    if where == "" { if err := r.DB.QueryRowContext(ctx, cq).Scan(&total); err != nil { return nil, 0, err } } else {
        if err := r.DB.QueryRowContext(ctx, cq, args...).Scan(&total); err != nil { return nil, 0, err }
    }
    offset := (page-1)*perPage
    lq := fmt.Sprintf(`SELECT id, first_name, last_name, ISNULL(gender,''), passport_number, created_at FROM visa_applications %s ORDER BY %s %s OFFSET @o ROWS FETCH NEXT @l ROWS ONLY`, where, col, dir)
    qargs := append([]any{}, args...); qargs = append(qargs, sql.Named("o", offset), sql.Named("l", perPage))
    rows, err := r.DB.QueryContext(ctx, lq, qargs...); if err != nil { return nil, 0, err }
    defer rows.Close()
    var res []*models.VisaApplication
    for rows.Next() {
        var va models.VisaApplication
        if err := rows.Scan(&va.ID, &va.FirstName, &va.LastName, &va.Gender, &va.PassportNumber, &va.CreatedAt); err != nil { return nil, 0, err }
        res = append(res, &va)
    }
    return res, total, nil
}

func (r *sqlVisaRepo) Create(ctx context.Context, va *models.VisaApplication) (*models.VisaApplication, error) {
    q := `INSERT INTO visa_applications (
        photo_url, first_name, last_name, birth_date, birth_place, gender, marital_status, citizenship,
        nik, passport_type, passport_number, passport_issue_place, passport_issue_office, passport_issue_date, passport_expiry_date,
        purpose_to_japan, stay_duration, arrival_date, destination_airport, airline_name, stay_address_japan,
        kumiai_name, kumiai_phone, kumiai_address, ktp_address, phone, email, lpk_name, lpk_phone, lpk_address, created_at
    ) OUTPUT INSERTED.id VALUES (
        @photo_url, @first_name, @last_name, @birth_date, @birth_place, @gender, @marital_status, @citizenship,
        @nik, @passport_type, @passport_number, @passport_issue_place, @passport_issue_office, @passport_issue_date, @passport_expiry_date,
        @purpose_to_japan, @stay_duration, @arrival_date, @destination_airport, @airline_name, @stay_address_japan,
        @kumiai_name, @kumiai_phone, @kumiai_address, @ktp_address, @phone, @email, @lpk_name, @lpk_phone, @lpk_address, GETDATE()
    )`
    // parse dates
    parse := func(s string) sql.NullTime { if strings.TrimSpace(s)=="" { return sql.NullTime{} }; t, e := time.Parse("2006-01-02", s); if e!=nil { return sql.NullTime{} }; return sql.NullTime{Time:t,Valid:true} }
    if err := r.DB.QueryRowContext(ctx, q,
        sql.Named("photo_url", va.PhotoURL), sql.Named("first_name", va.FirstName), sql.Named("last_name", va.LastName), sql.Named("birth_date", parse(va.BirthDate)), sql.Named("birth_place", va.BirthPlace), sql.Named("gender", va.Gender), sql.Named("marital_status", va.MaritalStatus), sql.Named("citizenship", va.Citizenship),
        sql.Named("nik", va.NIK), sql.Named("passport_type", va.PassportType), sql.Named("passport_number", va.PassportNumber), sql.Named("passport_issue_place", va.PassportIssuePlace), sql.Named("passport_issue_office", va.PassportIssueOffice), sql.Named("passport_issue_date", parse(va.PassportIssueDate)), sql.Named("passport_expiry_date", parse(va.PassportExpiryDate)),
        sql.Named("purpose_to_japan", va.PurposeToJapan), sql.Named("stay_duration", va.StayDuration), sql.Named("arrival_date", parse(va.ArrivalDate)), sql.Named("destination_airport", va.DestinationAirport), sql.Named("airline_name", va.AirlineName), sql.Named("stay_address_japan", va.StayAddressJapan),
        sql.Named("kumiai_name", va.KumiaiName), sql.Named("kumiai_phone", va.KumiaiPhone), sql.Named("kumiai_address", va.KumiaiAddress), sql.Named("ktp_address", va.KTPAddress), sql.Named("phone", va.Phone), sql.Named("email", va.Email), sql.Named("lpk_name", va.LPKName), sql.Named("lpk_phone", va.LPKPhone), sql.Named("lpk_address", va.LPKAddress),
    ).Scan(&va.ID); err != nil { return nil, err }
    return va, nil
}

func (r *sqlVisaRepo) Update(ctx context.Context, va *models.VisaApplication) (*models.VisaApplication, error) {
    q := `UPDATE visa_applications SET
        photo_url=@photo_url, first_name=@first_name, last_name=@last_name, birth_date=@birth_date, birth_place=@birth_place, gender=@gender, marital_status=@marital_status, citizenship=@citizenship,
        nik=@nik, passport_type=@passport_type, passport_number=@passport_number, passport_issue_place=@passport_issue_place, passport_issue_office=@passport_issue_office, passport_issue_date=@passport_issue_date, passport_expiry_date=@passport_expiry_date,
        purpose_to_japan=@purpose_to_japan, stay_duration=@stay_duration, arrival_date=@arrival_date, destination_airport=@destination_airport, airline_name=@airline_name, stay_address_japan=@stay_address_japan,
        kumiai_name=@kumiai_name, kumiai_phone=@kumiai_phone, kumiai_address=@kumiai_address, ktp_address=@ktp_address, phone=@phone, email=@email, lpk_name=@lpk_name, lpk_phone=@lpk_phone, lpk_address=@lpk_address
        WHERE id=@id`
    parse := func(s string) sql.NullTime { if strings.TrimSpace(s)=="" { return sql.NullTime{} }; t, e := time.Parse("2006-01-02", s); if e!=nil { return sql.NullTime{} }; return sql.NullTime{Time:t,Valid:true} }
    if _, err := r.DB.ExecContext(ctx, q,
        sql.Named("photo_url", va.PhotoURL), sql.Named("first_name", va.FirstName), sql.Named("last_name", va.LastName), sql.Named("birth_date", parse(va.BirthDate)), sql.Named("birth_place", va.BirthPlace), sql.Named("gender", va.Gender), sql.Named("marital_status", va.MaritalStatus), sql.Named("citizenship", va.Citizenship),
        sql.Named("nik", va.NIK), sql.Named("passport_type", va.PassportType), sql.Named("passport_number", va.PassportNumber), sql.Named("passport_issue_place", va.PassportIssuePlace), sql.Named("passport_issue_office", va.PassportIssueOffice), sql.Named("passport_issue_date", parse(va.PassportIssueDate)), sql.Named("passport_expiry_date", parse(va.PassportExpiryDate)),
        sql.Named("purpose_to_japan", va.PurposeToJapan), sql.Named("stay_duration", va.StayDuration), sql.Named("arrival_date", parse(va.ArrivalDate)), sql.Named("destination_airport", va.DestinationAirport), sql.Named("airline_name", va.AirlineName), sql.Named("stay_address_japan", va.StayAddressJapan),
        sql.Named("kumiai_name", va.KumiaiName), sql.Named("kumiai_phone", va.KumiaiPhone), sql.Named("kumiai_address", va.KumiaiAddress), sql.Named("ktp_address", va.KTPAddress), sql.Named("phone", va.Phone), sql.Named("email", va.Email), sql.Named("lpk_name", va.LPKName), sql.Named("lpk_phone", va.LPKPhone), sql.Named("lpk_address", va.LPKAddress),
        sql.Named("id", va.ID),
    ); err != nil { return nil, err }
    return va, nil
}

func (r *sqlVisaRepo) Delete(ctx context.Context, id int) error {
    _, err := r.DB.ExecContext(ctx, `DELETE FROM visa_applications WHERE id=@id`, sql.Named("id", id))
    return err
}

func (r *sqlVisaRepo) ExistsByPassport(ctx context.Context, passport string, excludeID int) (bool, error) {
    var c int
    if err := r.DB.QueryRowContext(ctx, `SELECT COUNT(1) FROM visa_applications WHERE passport_number=@no AND (@ex=0 OR id<>@ex)`, sql.Named("no", passport), sql.Named("ex", excludeID)).Scan(&c); err != nil {
        return false, err
    }
    return c>0, nil
}

