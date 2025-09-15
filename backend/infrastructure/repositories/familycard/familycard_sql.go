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

type sqlFamilyCardRepo struct {
    DB *sql.DB
}

func NewSQLFamilyCardRepo(db *sql.DB) repositories.FamilyCardRepository {
    return &sqlFamilyCardRepo{DB: db}
}

func (r *sqlFamilyCardRepo) GetByID(ctx context.Context, id int) (*models.FamilyCard, error) {
    cardQuery := `SELECT id, creation_date, ISNULL(kk_admin_head_name,''), ISNULL(kk_admin_head_nip,''), kk_number,
        family_head_name, ISNULL(address,''), ISNULL(rt_rw,''), ISNULL(village,''), ISNULL(district,''), ISNULL(city,''), ISNULL(province,''), ISNULL(postal_code,''), created_at
        FROM family_cards WHERE id = @id`

    row := r.DB.QueryRowContext(ctx, cardQuery, sql.Named("id", id))

    var fc models.FamilyCard
    var creationDate time.Time
    if err := row.Scan(
        &fc.ID, &creationDate, &fc.NamaKepalaBagianPengurusKK, &fc.NipKepalaBagianPengurusKK, &fc.NomorKK,
        &fc.NamaKepalaKeluarga, &fc.AlamatRumah, &fc.RTRW, &fc.DesaKelurahan, &fc.Kecamatan, &fc.KabupatenKota, &fc.Provinsi, &fc.KodePos, &fc.CreatedAt,
    ); err != nil {
        return nil, err
    }
    fc.TanggalPembuatanKK = creationDate.Format("2006-01-02")

    memQuery := `SELECT id, family_card_id, full_name, ISNULL(nik,''), ISNULL(gender,''), ISNULL(birth_place,''), birth_date,
        ISNULL(religion,''), ISNULL(education,''), ISNULL(occupation,''), ISNULL(blood_type,''), ISNULL(marital_status,''), ISNULL(household_role,''),
        ISNULL(citizenship,''), ISNULL(passport_number,''), ISNULL(kitas_kitap_number,''), ISNULL(father_name,''), ISNULL(mother_name,''), created_at
        FROM family_members WHERE family_card_id = @cardId ORDER BY id ASC`
    rows, err := r.DB.QueryContext(ctx, memQuery, sql.Named("cardId", id))
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var members []models.FamilyMember
    for rows.Next() {
        var m models.FamilyMember
        var bd sql.NullTime
        if err := rows.Scan(
            &m.ID, &m.FamilyCardID, &m.NamaLengkap, &m.NIK, &m.JenisKelamin, &m.TempatLahir, &bd,
            &m.Agama, &m.Pendidikan, &m.Pekerjaan, &m.GolonganDarah, &m.StatusPerkawinan, &m.StatusDalamRumahTangga,
            &m.Kewarganegaraan, &m.NomorPaspor, &m.NomorKitasKitap, &m.NamaAyah, &m.NamaIbu, &m.CreatedAt,
        ); err != nil {
            return nil, err
        }
        if bd.Valid {
            m.TanggalLahir = bd.Time.Format("2006-01-02")
        }
        members = append(members, m)
    }
    fc.Anggota = members
    fc.JumlahAnggota = len(members)
    return &fc, nil
}

func (r *sqlFamilyCardRepo) List(ctx context.Context, search, orderBy, orderDir string, page, perPage int) ([]*models.FamilyCard, int, error) {
    allowedOrderBy := map[string]string{
        "tanggal_pembuatan_kk": "creation_date",
        "nama_kepala_keluarga": "family_head_name",
    }
    col, ok := allowedOrderBy[orderBy]
    if !ok || col == "" {
        col = "creation_date"
    }
    dir := strings.ToUpper(orderDir)
    if dir != "ASC" && dir != "DESC" {
        dir = "DESC"
    }

    where := ""
    var args []any
    if s := strings.TrimSpace(search); s != "" {
        where = "WHERE kk_number LIKE @kw OR family_head_name LIKE @kw"
        args = append(args, sql.Named("kw", "%"+s+"%"))
    }

    countQuery := fmt.Sprintf("SELECT COUNT(1) FROM family_cards %s", where)
    var total int
    if where == "" {
        if err := r.DB.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
            return nil, 0, err
        }
    } else {
        if err := r.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
            return nil, 0, err
        }
    }

    offset := (page - 1) * perPage
    listQuery := fmt.Sprintf(`
        SELECT 
            fc.id, fc.creation_date, ISNULL(fc.kk_admin_head_name,''), ISNULL(fc.kk_admin_head_nip,''), fc.kk_number,
            fc.family_head_name, ISNULL(fc.address,''), ISNULL(fc.rt_rw,''), ISNULL(fc.village,''), ISNULL(fc.district,''), ISNULL(fc.city,''), ISNULL(fc.province,''), ISNULL(fc.postal_code,''), fc.created_at,
            (SELECT COUNT(1) FROM family_members fm WHERE fm.family_card_id = fc.id) AS member_count
        FROM family_cards fc
        %s
        ORDER BY %s %s
        OFFSET @offset ROWS FETCH NEXT @limit ROWS ONLY
    `, where, col, dir)

    qargs := append([]any{}, args...)
    qargs = append(qargs, sql.Named("offset", offset), sql.Named("limit", perPage))

    rows, err := r.DB.QueryContext(ctx, listQuery, qargs...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()

    var res []*models.FamilyCard
    for rows.Next() {
        var fc models.FamilyCard
        var creation time.Time
        if err := rows.Scan(
            &fc.ID, &creation, &fc.NamaKepalaBagianPengurusKK, &fc.NipKepalaBagianPengurusKK, &fc.NomorKK,
            &fc.NamaKepalaKeluarga, &fc.AlamatRumah, &fc.RTRW, &fc.DesaKelurahan, &fc.Kecamatan, &fc.KabupatenKota, &fc.Provinsi, &fc.KodePos, &fc.CreatedAt,
            &fc.JumlahAnggota,
        ); err != nil {
            return nil, 0, err
        }
        fc.TanggalPembuatanKK = creation.Format("2006-01-02")
        res = append(res, &fc)
    }
    return res, total, nil
}

func (r *sqlFamilyCardRepo) Create(ctx context.Context, fc *models.FamilyCard) (*models.FamilyCard, error) {
    q := `
        INSERT INTO family_cards (
            creation_date, kk_admin_head_name, kk_admin_head_nip, kk_number,
            family_head_name, address, rt_rw, village, district, city, province, postal_code, created_at
        ) OUTPUT INSERTED.id VALUES (
            @creation_date, @kk_admin_head_name, @kk_admin_head_nip, @kk_number,
            @family_head_name, @address, @rt_rw, @village, @district, @city, @province, @postal_code, GETDATE()
        )
    `
    cd, err := time.Parse("2006-01-02", fc.TanggalPembuatanKK)
    if err != nil {
        return nil, err
    }
    if err := r.DB.QueryRowContext(ctx, q,
        sql.Named("creation_date", cd),
        sql.Named("kk_admin_head_name", fc.NamaKepalaBagianPengurusKK),
        sql.Named("kk_admin_head_nip", fc.NipKepalaBagianPengurusKK),
        sql.Named("kk_number", fc.NomorKK),
        sql.Named("family_head_name", fc.NamaKepalaKeluarga),
        sql.Named("address", fc.AlamatRumah),
        sql.Named("rt_rw", fc.RTRW),
        sql.Named("village", fc.DesaKelurahan),
        sql.Named("district", fc.Kecamatan),
        sql.Named("city", fc.KabupatenKota),
        sql.Named("province", fc.Provinsi),
        sql.Named("postal_code", fc.KodePos),
    ).Scan(&fc.ID); err != nil {
        return nil, err
    }

    if len(fc.Anggota) > 0 {
        if err := r.replaceMembers(ctx, fc.ID, fc.Anggota); err != nil {
            return nil, err
        }
    }
    return fc, nil
}

func (r *sqlFamilyCardRepo) Update(ctx context.Context, fc *models.FamilyCard) (*models.FamilyCard, error) {
    q := `
        UPDATE family_cards SET
            creation_date=@creation_date, kk_admin_head_name=@kk_admin_head_name, kk_admin_head_nip=@kk_admin_head_nip,
            kk_number=@kk_number, family_head_name=@family_head_name, address=@address, rt_rw=@rt_rw, village=@village,
            district=@district, city=@city, province=@province, postal_code=@postal_code
        WHERE id=@id
    `
    cd, err := time.Parse("2006-01-02", fc.TanggalPembuatanKK)
    if err != nil {
        return nil, err
    }
    if _, err := r.DB.ExecContext(ctx, q,
        sql.Named("creation_date", cd),
        sql.Named("kk_admin_head_name", fc.NamaKepalaBagianPengurusKK),
        sql.Named("kk_admin_head_nip", fc.NipKepalaBagianPengurusKK),
        sql.Named("kk_number", fc.NomorKK),
        sql.Named("family_head_name", fc.NamaKepalaKeluarga),
        sql.Named("address", fc.AlamatRumah),
        sql.Named("rt_rw", fc.RTRW),
        sql.Named("village", fc.DesaKelurahan),
        sql.Named("district", fc.Kecamatan),
        sql.Named("city", fc.KabupatenKota),
        sql.Named("province", fc.Provinsi),
        sql.Named("postal_code", fc.KodePos),
        sql.Named("id", fc.ID),
    ); err != nil {
        return nil, err
    }
    if err := r.replaceMembers(ctx, fc.ID, fc.Anggota); err != nil {
        return nil, err
    }
    return fc, nil
}

func (r *sqlFamilyCardRepo) Delete(ctx context.Context, id int) error {
    // members will cascade delete
    _, err := r.DB.ExecContext(ctx, `DELETE FROM family_cards WHERE id=@id`, sql.Named("id", id))
    return err
}

func (r *sqlFamilyCardRepo) replaceMembers(ctx context.Context, cardID int, members []models.FamilyMember) error {
    if _, err := r.DB.ExecContext(ctx, `DELETE FROM family_members WHERE family_card_id=@id`, sql.Named("id", cardID)); err != nil {
        return err
    }
    if len(members) == 0 {
        return nil
    }
    ins := `INSERT INTO family_members (
        family_card_id, full_name, nik, gender, birth_place, birth_date,
        religion, education, occupation, blood_type, marital_status, household_role,
        citizenship, passport_number, kitas_kitap_number, father_name, mother_name, created_at
    ) VALUES (
        @family_card_id, @full_name, @nik, @gender, @birth_place, @birth_date,
        @religion, @education, @occupation, @blood_type, @marital_status, @household_role,
        @citizenship, @passport_number, @kitas_kitap_number, @father_name, @mother_name, GETDATE()
    )`
    for _, m := range members {
        var bd sql.NullTime
        if strings.TrimSpace(m.TanggalLahir) != "" {
            if t, err := time.Parse("2006-01-02", m.TanggalLahir); err == nil {
                bd = sql.NullTime{Time: t, Valid: true}
            }
        }
        if _, err := r.DB.ExecContext(ctx, ins,
            sql.Named("family_card_id", cardID),
            sql.Named("full_name", m.NamaLengkap),
            sql.Named("nik", m.NIK),
            sql.Named("gender", m.JenisKelamin),
            sql.Named("birth_place", m.TempatLahir),
            sql.Named("birth_date", bd),
            sql.Named("religion", m.Agama),
            sql.Named("education", m.Pendidikan),
            sql.Named("occupation", m.Pekerjaan),
            sql.Named("blood_type", m.GolonganDarah),
            sql.Named("marital_status", m.StatusPerkawinan),
            sql.Named("household_role", m.StatusDalamRumahTangga),
            sql.Named("citizenship", m.Kewarganegaraan),
            sql.Named("passport_number", m.NomorPaspor),
            sql.Named("kitas_kitap_number", m.NomorKitasKitap),
            sql.Named("father_name", m.NamaAyah),
            sql.Named("mother_name", m.NamaIbu),
        ); err != nil {
            return err
        }
    }
    return nil
}

func (r *sqlFamilyCardRepo) ExistsByKKNumber(ctx context.Context, kk string, excludeID int) (bool, error) {
    q := `SELECT COUNT(1) FROM family_cards WHERE kk_number=@kk AND (@exclude=0 OR id<>@exclude)`
    var c int
    if err := r.DB.QueryRowContext(ctx, q, sql.Named("kk", kk), sql.Named("exclude", excludeID)).Scan(&c); err != nil {
        return false, err
    }
    return c > 0, nil
}
