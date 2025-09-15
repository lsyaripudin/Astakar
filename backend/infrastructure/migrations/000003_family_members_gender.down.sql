IF COL_LENGTH('family_members', 'gender') IS NOT NULL
BEGIN
    ALTER TABLE family_members DROP COLUMN gender;
END

