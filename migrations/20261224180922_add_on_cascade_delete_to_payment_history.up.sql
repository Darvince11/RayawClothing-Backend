ALTER TABLE payments_history
DROP CONSTRAINT fk_user_id_payments_history;

ALTER TABLE payments_history
ADD CONSTRAINT fk_user_id_payments_history
FOREIGN KEY (user_id)
REFERENCES public.users(id)
ON DELETE CASCADE;