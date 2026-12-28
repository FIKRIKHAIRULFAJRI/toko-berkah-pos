-- Jalankan sebagai pemilik setelah migrasi 001–014. Role login pos_runtime
-- harus sudah tersedia. Runtime bukan pemilik skema dan tidak membutuhkan DDL.
BEGIN;
GRANT USAGE ON SCHEMA pos TO pos_runtime;
GRANT SELECT, INSERT, UPDATE ON pos.product_photos TO pos_runtime;
GRANT SELECT, INSERT, UPDATE ON pos.app_users, pos.user_sessions TO pos_runtime;
GRANT SELECT, INSERT, DELETE ON pos.anonymous_sessions TO pos_runtime;
GRANT INSERT ON pos.account_events TO pos_runtime;

GRANT SELECT, INSERT ON pos.products, pos.product_sale_units, pos.stock_items,
    pos.stock_balances, pos.stock_events, pos.stock_movements, pos.idempotency_records TO pos_runtime;
GRANT UPDATE(name,is_active,archived_at,updated_at) ON pos.products TO pos_runtime;
GRANT UPDATE(label,price,stock_factor,is_active,updated_at) ON pos.product_sale_units TO pos_runtime;
GRANT UPDATE(base_unit,color_name,is_active,updated_at) ON pos.stock_items TO pos_runtime;
GRANT UPDATE(quantity,revision,opening_set_at,opening_set_by,updated_at) ON pos.stock_balances TO pos_runtime;
GRANT UPDATE(response_status,response_body,stock_event_id) ON pos.idempotency_records TO pos_runtime;
GRANT SELECT, INSERT ON pos.sales, pos.sale_items, pos.sale_item_stock_lines TO pos_runtime;
GRANT USAGE ON SEQUENCE pos.sales_id_seq TO pos_runtime;
GRANT UPDATE(sale_id) ON pos.idempotency_records TO pos_runtime;
GRANT SELECT, INSERT ON pos.sale_cancellations TO pos_runtime;
GRANT UPDATE(status,revision,total_idr,updated_at,confirmed_at,confirmed_by,confirmer_name,sender_name,bank_reference,bank_name,account_or_phone) ON pos.sales TO pos_runtime;
-- Koreksi mengganti baris hanya setelah layanan mengunci penjualan menunggu.
GRANT DELETE ON pos.sale_items,pos.sale_item_stock_lines TO pos_runtime;
GRANT SELECT, INSERT ON pos.replaced_sale_products TO pos_runtime;
GRANT DELETE ON pos.products,pos.product_sale_units,pos.stock_items,pos.stock_balances TO pos_runtime;
COMMIT;
