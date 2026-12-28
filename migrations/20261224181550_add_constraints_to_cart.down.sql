ALTER TABLE cart
DROP CONSTRAINT cart_user_fk
DROP CONSTRAINT fk_product_id_cart
;

ALTER TABLE cart
ADD CONSTRAINT cart_user_fk
FOREIGN KEY (user_id)
REFERENCES public.users(id)
ON DELETE CASCADE;
