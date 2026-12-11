CREATE OR REPLACE FUNCTION SYSTEM_COMBINE_BLOB(temp_id INT)
RETURNS BYTEA AS $$
DECLARE
    combined_blob BYTEA := ''; -- Initialize as an empty BYTEA
    blob_part BYTEA;
BEGIN
    FOR blob_part IN
        SELECT BDATA
        FROM SYSTEM_LOB_STREAM
        WHERE id = temp_id
        ORDER BY PART
    LOOP
        combined_blob := combined_blob || blob_part; -- Concatenate
    END LOOP;

    -- Return the combined BLOB
    RETURN combined_blob;
END;
$$ LANGUAGE plpgsql;