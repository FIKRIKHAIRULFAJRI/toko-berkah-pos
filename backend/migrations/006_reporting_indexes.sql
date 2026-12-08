BEGIN;
CREATE INDEX sales_success_confirmed_idx ON pos.sales(confirmed_at,id) WHERE status='SUCCESS';
CREATE INDEX sales_success_method_confirmed_idx ON pos.sales(method,confirmed_at,id) WHERE status='SUCCESS';
CREATE INDEX cancellations_success_time_idx ON pos.sale_cancellations(cancelled_at,sale_id) WHERE previous_status='SUCCESS';
COMMIT;
