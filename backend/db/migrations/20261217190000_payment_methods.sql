-- +goose Up
-- BR-PAY-01: the product supports cash and QR only. Historical rows may carry
-- the legacy card/online/other codes; normalize them to QR. Amounts,
-- references and timestamps are unchanged.
UPDATE payments SET method = 'qr' WHERE method IN ('card', 'online', 'other');

ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_method_check;
ALTER TABLE payments
  ADD CONSTRAINT payments_method_check CHECK (method IN ('cash', 'qr'));

-- +goose Down
-- The original method codes cannot be reconstructed; only the constraint is
-- widened again, keeping 'qr' so rows written under the new schema can roll back.
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_method_check;
ALTER TABLE payments
  ADD CONSTRAINT payments_method_check
  CHECK (method IN ('cash', 'qr', 'card', 'online', 'other'));
