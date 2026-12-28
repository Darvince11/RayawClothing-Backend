ALTER TABLE orders
ADD CONSTRAINT fk_user_id_orders
FOREIGN KEY (user_id)
REFERENCES public.users(id)
ON DELETE CASCADE;