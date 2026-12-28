BEGIN;

-- Indeks untuk pemeriksaan riwayat penjualan per produk dan daftar mutasi stok terbaru.
CREATE INDEX IF NOT EXISTS sale_items_product_idx
    ON pos.sale_items (product_id);

CREATE INDEX IF NOT EXISTS stock_events_occurred_idx
    ON pos.stock_events (occurred_at DESC, id DESC);

-- Kunci search_path fungsi trigger agar aman dan lolos Supabase Security Advisor.
ALTER FUNCTION pos.require_operation_result() SET search_path = pos, pg_temp;
ALTER FUNCTION pos.remember_replaced_product() SET search_path = pos, pg_temp;

-- Tutup akses skema pos dari PUBLIC serta role anon/authenticated (jika berjalan di Supabase).
REVOKE ALL ON SCHEMA pos FROM PUBLIC;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'anon') THEN
        EXECUTE 'REVOKE ALL ON SCHEMA pos FROM anon';
    END IF;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'authenticated') THEN
        EXECUTE 'REVOKE ALL ON SCHEMA pos FROM authenticated';
    END IF;
END
$$;

COMMIT;
