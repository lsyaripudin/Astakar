-- Add gender column to store 'Male' or 'Female' instead of Kanji
IF COL_LENGTH('family_members', 'gender') IS NULL
BEGIN
    ALTER TABLE family_members ADD gender NVARCHAR(10) NULL;
END

